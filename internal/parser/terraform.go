package parser

import (
    "fmt"
    "io/fs"
    "os"
    "path/filepath"
    "strings"
    "github.com/hashicorp/hcl/v2"
    "github.com/hashicorp/hcl/v2/hclparse"
    "github.com/hashicorp/hcl/v2/hclsyntax"
    "github.com/sirupsen/logrus"
)

type TerraformParser struct {
    parser *hclparse.Parser
}

func NewTerraformParser() *TerraformParser {
    return &TerraformParser{
        parser: hclparse.NewParser(),
    }
}

func (p *TerraformParser) ParseDirectory(path string) (*TerraformConfig, error) {
    config := &TerraformConfig{
        Resources:   []Resource{},
        Modules:     []Module{},
        Variables:   []Variable{},
        Outputs:     []Output{},
        DataSources: []Resource{},
    }

    err := filepath.WalkDir(path, func(filePath string, d fs.DirEntry, err error) error {
        if err != nil {
            return err
        }

        if d.IsDir() || !strings.HasSuffix(filePath, ".tf") {
            return nil
        }

        logrus.Debugf("Parsing Terraform file: %s", filePath)
        
        fileConfig, err := p.ParseFile(filePath)
        if err != nil {
            logrus.Warnf("Error parsing %s: %v", filePath, err)
            return nil
        }

        config.Resources = append(config.Resources, fileConfig.Resources...)
        config.Modules = append(config.Modules, fileConfig.Modules...)
        config.Variables = append(config.Variables, fileConfig.Variables...)
        config.Outputs = append(config.Outputs, fileConfig.Outputs...)
        config.DataSources = append(config.DataSources, fileConfig.DataSources...)

        return nil
    })

    return config, err
}

func (p *TerraformParser) ParseFile(filename string) (*TerraformConfig, error) {
    src, err := os.ReadFile(filename)
    if err != nil {
        return nil, fmt.Errorf("failed to read file: %w", err)
    }

    file, diags := p.parser.ParseHCL(src, filename)
    if diags.HasErrors() {
        return nil, fmt.Errorf("HCL parsing failed: %s", diags.Error())
    }

    config := &TerraformConfig{
        Resources:   []Resource{},
        Modules:     []Module{},
        Variables:   []Variable{},
        Outputs:     []Output{},
        DataSources: []Resource{},
    }

    body, ok := file.Body.(*hclsyntax.Body)
    if !ok {
        return config, nil
    }

    for _, block := range body.Blocks {
        switch block.Type {
        case "resource":
            if len(block.Labels) >= 2 {
                resource := p.parseResourceBlock(block, filename)
                config.Resources = append(config.Resources, resource)
            }
        case "data":
            if len(block.Labels) >= 2 {
                dataSource := p.parseResourceBlock(block, filename)
                config.DataSources = append(config.DataSources, dataSource)
            }
        case "module":
            if len(block.Labels) >= 1 {
                module := p.parseModuleBlock(block, filename)
                config.Modules = append(config.Modules, module)
            }
        case "variable":
            if len(block.Labels) >= 1 {
                variable := p.parseVariableBlock(block, filename)
                config.Variables = append(config.Variables, variable)
            }
        case "output":
            if len(block.Labels) >= 1 {
                output := p.parseOutputBlock(block, filename)
                config.Outputs = append(config.Outputs, output)
            }
        }
    }

    return config, nil
}

func (p *TerraformParser) parseResourceBlock(block *hclsyntax.Block, filename string) Resource {
    resource := Resource{
        Type:       block.Labels[0],
        Name:       block.Labels[1],
        ID:         fmt.Sprintf("%s.%s", block.Labels[0], block.Labels[1]),
        File:       filename,
        Line:       block.TypeRange.Start.Line,
        Attributes: make(map[string]interface{}),
    }

    parts := strings.Split(resource.Type, "_")
    if len(parts) > 0 {
        resource.Provider = parts[0]
    }

    attrs, _ := block.Body.JustAttributes()
    for name, attr := range attrs {
        val, _ := attr.Expr.Value(&hcl.EvalContext{})
        if val.Type().IsPrimitiveType() {
            resource.Attributes[name] = val.AsString()
        }
    }

    resource.Dependencies = p.extractDependencies(block.Body)
    return resource
}

func (p *TerraformParser) parseModuleBlock(block *hclsyntax.Block, filename string) Module {
    module := Module{
        Name:      block.Labels[0],
        File:      filename,
        Variables: make(map[string]interface{}),
    }

    attrs, _ := block.Body.JustAttributes()
    for name, attr := range attrs {
        val, _ := attr.Expr.Value(&hcl.EvalContext{})
        
        switch name {
        case "source":
            module.Source = val.AsString()
        case "version":
            module.Version = val.AsString()
        default:
            module.Variables[name] = val.AsString()
        }
    }

    return module
}

func (p *TerraformParser) parseVariableBlock(block *hclsyntax.Block, filename string) Variable {
    variable := Variable{
        Name: block.Labels[0],
        File: filename,
    }

    attrs, _ := block.Body.JustAttributes()
    for name, attr := range attrs {
        val, _ := attr.Expr.Value(&hcl.EvalContext{})
        
        switch name {
        case "type":
            variable.Type = val.AsString()
        case "default":
            variable.Default = val.AsString()
        case "description":
            variable.Description = val.AsString()
        case "sensitive":
            variable.Sensitive = val.True()
        }
    }

    return variable
}

func (p *TerraformParser) parseOutputBlock(block *hclsyntax.Block, filename string) Output {
    output := Output{
        Name: block.Labels[0],
    }

    attrs, _ := block.Body.JustAttributes()
    for name, attr := range attrs {
        val, _ := attr.Expr.Value(&hcl.EvalContext{})
        
        switch name {
        case "value":
            output.Value = val.AsString()
        case "description":
            output.Description = val.AsString()
        case "sensitive":
            output.Sensitive = val.True()
        }
    }

    return output
}

func (p *TerraformParser) extractDependencies(body *hclsyntax.Body) []string {
    deps := []string{}
    
    for _, attr := range body.Attributes {
        if traversal, ok := attr.Expr.(*hclsyntax.ScopeTraversalExpr); ok {
            if len(traversal.Traversal) >= 2 {
                root := traversal.Traversal.RootName()
                if root == "var" || root == "local" || root == "module" || root == "data" {
                    deps = append(deps, traversal.Traversal.RootName())
                }
            }
        }
    }
    
    return deps
}
