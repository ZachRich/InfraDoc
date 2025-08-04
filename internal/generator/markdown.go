package generator

import (
    "fmt"
    "os"
    "path/filepath"
    "strings"
    "time"
    "github.com/yourorg/infradoc/internal/parser"
)

type MarkdownGenerator struct {
    outputPath string
}

func NewMarkdownGenerator(outputPath string) *MarkdownGenerator {
    return &MarkdownGenerator{
        outputPath: outputPath,
    }
}

func (g *MarkdownGenerator) Generate(scanID string, terraform *parser.TerraformConfig, ansible []parser.AnsiblePlaybook) error {
    if err := os.MkdirAll(g.outputPath, 0755); err != nil {
        return err
    }

    mainDoc := g.generateMainDoc(scanID, terraform, ansible)
    mainPath := filepath.Join(g.outputPath, "README.md")
    if err := os.WriteFile(mainPath, []byte(mainDoc), 0644); err != nil {
        return err
    }

    if terraform != nil && len(terraform.Resources) > 0 {
        tfDoc := g.generateTerraformDoc(terraform)
        tfPath := filepath.Join(g.outputPath, "terraform.md")
        if err := os.WriteFile(tfPath, []byte(tfDoc), 0644); err != nil {
            return err
        }
    }

    if len(ansible) > 0 {
        ansibleDoc := g.generateAnsibleDoc(ansible)
        ansiblePath := filepath.Join(g.outputPath, "ansible.md")
        if err := os.WriteFile(ansiblePath, []byte(ansibleDoc), 0644); err != nil {
            return err
        }
    }

    return nil
}

func (g *MarkdownGenerator) generateMainDoc(scanID string, terraform *parser.TerraformConfig, ansible []parser.AnsiblePlaybook) string {
    var doc strings.Builder

    doc.WriteString("# Infrastructure Documentation\n\n")
    doc.WriteString(fmt.Sprintf("Generated: %s\n", time.Now().Format("2006-01-02 15:04:05")))
    doc.WriteString(fmt.Sprintf("Scan ID: %s\n\n", scanID))

    doc.WriteString("## Overview\n\n")
    doc.WriteString("### Infrastructure Statistics\n\n")
    
    if terraform != nil {
        doc.WriteString("#### Terraform\n")
        doc.WriteString(fmt.Sprintf("- Resources: %d\n", len(terraform.Resources)))
        doc.WriteString(fmt.Sprintf("- Modules: %d\n", len(terraform.Modules)))
        doc.WriteString(fmt.Sprintf("- Variables: %d\n", len(terraform.Variables)))
        doc.WriteString(fmt.Sprintf("- Outputs: %d\n", len(terraform.Outputs)))
        doc.WriteString(fmt.Sprintf("- Data Sources: %d\n\n", len(terraform.DataSources)))
    }

    if len(ansible) > 0 {
        totalTasks := 0
        for _, p := range ansible {
            totalTasks += len(p.Tasks)
        }
        
        doc.WriteString("#### Ansible\n")
        doc.WriteString(fmt.Sprintf("- Playbooks: %d\n", len(ansible)))
        doc.WriteString(fmt.Sprintf("- Total Tasks: %d\n\n", totalTasks))
    }

    doc.WriteString("## Table of Contents\n\n")
    if terraform != nil && len(terraform.Resources) > 0 {
        doc.WriteString("- [Terraform Resources](terraform.md)\n")
    }
    if len(ansible) > 0 {
        doc.WriteString("- [Ansible Playbooks](ansible.md)\n")
    }
    doc.WriteString("\n")

    return doc.String()
}

func (g *MarkdownGenerator) generateTerraformDoc(config *parser.TerraformConfig) string {
    var doc strings.Builder

    doc.WriteString("# Terraform Infrastructure\n\n")

    providerMap := make(map[string][]parser.Resource)
    for _, resource := range config.Resources {
        providerMap[resource.Provider] = append(providerMap[resource.Provider], resource)
    }

    doc.WriteString("## Resources by Provider\n\n")
    for provider, resources := range providerMap {
        doc.WriteString(fmt.Sprintf("### %s (%d resources)\n\n", provider, len(resources)))
        
        doc.WriteString("| Resource Type | Name | Dependencies | File |\n")
        doc.WriteString("|--------------|------|--------------|------|\n")
        
        for _, resource := range resources {
            deps := strings.Join(resource.Dependencies, ", ")
            if deps == "" {
                deps = "none"
            }
            doc.WriteString(fmt.Sprintf("| %s | %s | %s | %s |\n", 
                resource.Type, resource.Name, deps, filepath.Base(resource.File)))
        }
        doc.WriteString("\n")
    }

    if len(config.Modules) > 0 {
        doc.WriteString("## Modules\n\n")
        doc.WriteString("| Name | Source | Version | File |\n")
        doc.WriteString("|------|--------|---------|------|\n")
        
        for _, module := range config.Modules {
            version := module.Version
            if version == "" {
                version = "latest"
            }
            doc.WriteString(fmt.Sprintf("| %s | %s | %s | %s |\n",
                module.Name, module.Source, version, filepath.Base(module.File)))
        }
        doc.WriteString("\n")
    }

    return doc.String()
}

func (g *MarkdownGenerator) generateAnsibleDoc(playbooks []parser.AnsiblePlaybook) string {
    var doc strings.Builder

    doc.WriteString("# Ansible Playbooks\n\n")

    for i, playbook := range playbooks {
        doc.WriteString(fmt.Sprintf("## %d. %s\n\n", i+1, playbook.Name))
        doc.WriteString(fmt.Sprintf("**File:** %s\n", playbook.File))
        doc.WriteString(fmt.Sprintf("**Hosts:** %s\n\n", playbook.Hosts))

        if len(playbook.Roles) > 0 {
            doc.WriteString("### Roles\n\n")
            for _, role := range playbook.Roles {
                doc.WriteString(fmt.Sprintf("- %s\n", role))
            }
            doc.WriteString("\n")
        }

        if len(playbook.Tasks) > 0 {
            doc.WriteString("### Tasks\n\n")
            doc.WriteString("| Task Name | Module | When Condition | Tags |\n")
            doc.WriteString("|-----------|--------|----------------|------|\n")
            
            for _, task := range playbook.Tasks {
                when := task.When
                if when == "" {
                    when = "always"
                }
                tags := strings.Join(task.Tags, ", ")
                if tags == "" {
                    tags = "none"
                }
                doc.WriteString(fmt.Sprintf("| %s | %s | %s | %s |\n",
                    task.Name, task.Module, when, tags))
            }
            doc.WriteString("\n")
        }
    }

    return doc.String()
}
