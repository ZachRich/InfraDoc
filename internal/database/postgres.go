package database

import (
    "context"
    "encoding/json"
    "fmt"
    "time"
    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/yourorg/infradoc/internal/parser"
    "github.com/google/uuid"
)

type Database struct {
    pool *pgxpool.Pool
}

func NewConnection(dbURL string) (*Database, error) {
    config, err := pgxpool.ParseConfig(dbURL)
    if err != nil {
        return nil, err
    }

    pool, err := pgxpool.NewWithConfig(context.Background(), config)
    if err != nil {
        return nil, err
    }

    return &Database{pool: pool}, nil
}

func (db *Database) Close() {
    db.pool.Close()
}

func (db *Database) Migrate() error {
    ctx := context.Background()
    
    migrations := []string{
        `CREATE TABLE IF NOT EXISTS scans (
            id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
            path TEXT NOT NULL,
            timestamp TIMESTAMP NOT NULL DEFAULT NOW(),
            status TEXT NOT NULL DEFAULT 'completed',
            metadata JSONB
        )`,
        
        `CREATE TABLE IF NOT EXISTS resources (
            id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
            scan_id UUID REFERENCES scans(id) ON DELETE CASCADE,
            resource_type TEXT NOT NULL,
            resource_id TEXT NOT NULL,
            name TEXT NOT NULL,
            provider TEXT,
            attributes JSONB,
            dependencies TEXT[],
            file_path TEXT,
            line_number INT,
            created_at TIMESTAMP DEFAULT NOW()
        )`,
        
        `CREATE TABLE IF NOT EXISTS modules (
            id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
            scan_id UUID REFERENCES scans(id) ON DELETE CASCADE,
            name TEXT NOT NULL,
            source TEXT,
            version TEXT,
            variables JSONB,
            file_path TEXT,
            created_at TIMESTAMP DEFAULT NOW()
        )`,
        
        `CREATE TABLE IF NOT EXISTS playbooks (
            id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
            scan_id UUID REFERENCES scans(id) ON DELETE CASCADE,
            name TEXT NOT NULL,
            hosts TEXT,
            tasks JSONB,
            vars JSONB,
            roles TEXT[],
            file_path TEXT,
            created_at TIMESTAMP DEFAULT NOW()
        )`,
        
        `CREATE INDEX IF NOT EXISTS idx_resources_scan_id ON resources(scan_id)`,
        `CREATE INDEX IF NOT EXISTS idx_modules_scan_id ON modules(scan_id)`,
        `CREATE INDEX IF NOT EXISTS idx_playbooks_scan_id ON playbooks(scan_id)`,
    }

    for _, migration := range migrations {
        if _, err := db.pool.Exec(ctx, migration); err != nil {
            return fmt.Errorf("migration failed: %w", err)
        }
    }

    return nil
}

func (db *Database) StoreScan(path string, terraform *parser.TerraformConfig, ansible []parser.AnsiblePlaybook) (string, error) {
    ctx := context.Background()
    scanID := uuid.New().String()

    tx, err := db.pool.Begin(ctx)
    if err != nil {
        return "", err
    }
    defer tx.Rollback(ctx)

    metadata := map[string]interface{}{
        "terraform_resources": len(terraform.Resources),
        "terraform_modules":   len(terraform.Modules),
        "ansible_playbooks":   len(ansible),
    }
    
    metadataJSON, _ := json.Marshal(metadata)
    
    _, err = tx.Exec(ctx,
        `INSERT INTO scans (id, path, timestamp, metadata) VALUES ($1, $2, $3, $4)`,
        scanID, path, time.Now(), metadataJSON,
    )
    if err != nil {
        return "", err
    }

    for _, resource := range terraform.Resources {
        attrsJSON, _ := json.Marshal(resource.Attributes)
        _, err = tx.Exec(ctx,
            `INSERT INTO resources (scan_id, resource_type, resource_id, name, provider, attributes, dependencies, file_path, line_number) 
             VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
            scanID, resource.Type, resource.ID, resource.Name, resource.Provider,
            attrsJSON, resource.Dependencies, resource.File, resource.Line,
        )
        if err != nil {
            return "", err
        }
    }

    for _, module := range terraform.Modules {
        varsJSON, _ := json.Marshal(module.Variables)
        _, err = tx.Exec(ctx,
            `INSERT INTO modules (scan_id, name, source, version, variables, file_path) 
             VALUES ($1, $2, $3, $4, $5, $6)`,
            scanID, module.Name, module.Source, module.Version, varsJSON, module.File,
        )
        if err != nil {
            return "", err
        }
    }

    for _, playbook := range ansible {
        tasksJSON, _ := json.Marshal(playbook.Tasks)
        varsJSON, _ := json.Marshal(playbook.Vars)
        
        _, err = tx.Exec(ctx,
            `INSERT INTO playbooks (scan_id, name, hosts, tasks, vars, roles, file_path) 
             VALUES ($1, $2, $3, $4, $5, $6, $7)`,
            scanID, playbook.Name, playbook.Hosts, tasksJSON, varsJSON, playbook.Roles, playbook.File,
        )
        if err != nil {
            return "", err
        }
    }

    if err = tx.Commit(ctx); err != nil {
        return "", err
    }

    return scanID, nil
}

func (db *Database) GetScan(scanID string) (*parser.InfrastructureAnalysis, error) {
    ctx := context.Background()
    
    var analysis parser.InfrastructureAnalysis
    
    row := db.pool.QueryRow(ctx,
        `SELECT id, path, timestamp FROM scans WHERE id = $1`,
        scanID,
    )
    
    err := row.Scan(&analysis.ScanID, &analysis.Path, &analysis.Timestamp)
    if err != nil {
        return nil, err
    }

    rows, err := db.pool.Query(ctx,
        `SELECT resource_type, resource_id, name, provider, attributes, dependencies, file_path, line_number 
         FROM resources WHERE scan_id = $1`,
        scanID,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    terraform := &parser.TerraformConfig{
        Resources: []parser.Resource{},
    }

    for rows.Next() {
        var resource parser.Resource
        var attrsJSON []byte
        
        err := rows.Scan(
            &resource.Type, &resource.ID, &resource.Name, &resource.Provider,
            &attrsJSON, &resource.Dependencies, &resource.File, &resource.Line,
        )
        if err != nil {
            continue
        }
        
        json.Unmarshal(attrsJSON, &resource.Attributes)
        terraform.Resources = append(terraform.Resources, resource)
    }

    analysis.Terraform = terraform

    return &analysis, nil
}

func (db *Database) GetRecentScans(limit int) ([]map[string]interface{}, error) {
    ctx := context.Background()
    
    rows, err := db.pool.Query(ctx,
        `SELECT id, path, timestamp, metadata FROM scans ORDER BY timestamp DESC LIMIT $1`,
        limit,
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    scans := []map[string]interface{}{}
    
    for rows.Next() {
        scan := make(map[string]interface{})
        var metadataJSON []byte
        
        err := rows.Scan(&scan["id"], &scan["path"], &scan["timestamp"], &metadataJSON)
        if err != nil {
            continue
        }
        
        json.Unmarshal(metadataJSON, &scan["metadata"])
        scans = append(scans, scan)
    }

    return scans, nil
}

func (db *Database) GetResource(scanID, resourceID string) (map[string]interface{}, error) {
    ctx := context.Background()
    
    row := db.pool.QueryRow(ctx,
        `SELECT resource_type, resource_id, name, provider, attributes, dependencies, file_path 
         FROM resources WHERE scan_id = $1 AND resource_id = $2`,
        scanID, resourceID,
    )
    
    resource := make(map[string]interface{})
    var attrsJSON []byte
    var deps []string
    
    err := row.Scan(
        &resource["type"], &resource["id"], &resource["name"], &resource["provider"],
        &attrsJSON, &deps, &resource["file"],
    )
    if err != nil {
        return nil, err
    }
    
    json.Unmarshal(attrsJSON, &resource["attributes"])
    resource["dependencies"] = deps
    
    return resource, nil
}

func (db *Database) SearchResources(query, resourceType, provider string) ([]map[string]interface{}, error) {
    ctx := context.Background()
    
    sql := `SELECT resource_id, name, resource_type, provider FROM resources WHERE 1=1`
    args := []interface{}{}
    argCount := 0
    
    if query != "" {
        argCount++
        sql += fmt.Sprintf(" AND (name ILIKE $%d OR resource_id ILIKE $%d)", argCount, argCount)
        args = append(args, "%"+query+"%")
    }
    
    if resourceType != "" {
        argCount++
        sql += fmt.Sprintf(" AND resource_type = $%d", argCount)
        args = append(args, resourceType)
    }
    
    if provider != "" {
        argCount++
        sql += fmt.Sprintf(" AND provider = $%d", argCount)
        args = append(args, provider)
    }
    
    rows, err := db.pool.Query(ctx, sql, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    resources := []map[string]interface{}{}
    
    for rows.Next() {
        resource := make(map[string]interface{})
        err := rows.Scan(&resource["id"], &resource["name"], &resource["type"], &resource["provider"])
        if err != nil {
            continue
        }
        resources = append(resources, resource)
    }
    
    return resources, nil
}

func (db *Database) GetStatistics() (map[string]interface{}, error) {
    ctx := context.Background()
    
    stats := map[string]interface{}{
        "totalScans": 0,
        "totalResources": 0,
        "totalModules": 0,
        "totalPlaybooks": 0,
        "resourcesByProvider": make(map[string]int),
    }
    
    row := db.pool.QueryRow(ctx, `SELECT COUNT(*) FROM scans`)
    row.Scan(&stats["totalScans"])
    
    row = db.pool.QueryRow(ctx, `SELECT COUNT(*) FROM resources`)
    row.Scan(&stats["totalResources"])
    
    row = db.pool.QueryRow(ctx, `SELECT COUNT(*) FROM modules`)
    row.Scan(&stats["totalModules"])
    
    row = db.pool.QueryRow(ctx, `SELECT COUNT(*) FROM playbooks`)
    row.Scan(&stats["totalPlaybooks"])
    
    rows, err := db.pool.Query(ctx, `SELECT provider, COUNT(*) FROM resources GROUP BY provider`)
    if err == nil {
        defer rows.Close()
        providers := make(map[string]int)
        for rows.Next() {
            var provider string
            var count int
            if err := rows.Scan(&provider, &count); err == nil {
                providers[provider] = count
            }
        }
        stats["resourcesByProvider"] = providers
    }
    
    recentScans, _ := db.GetRecentScans(5)
    stats["recentScans"] = recentScans
    
    return stats, nil
}
