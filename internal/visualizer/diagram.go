package visualizer

import (
    "encoding/json"
    "fmt"
    "os/exec"
    "path/filepath"
    "strings"
    
    "github.com/yourorg/infradoc/internal/parser"
    "github.com/sirupsen/logrus"
)

type DiagramGenerator struct {
    outputPath string
    pythonPath string
}

func NewDiagramGenerator(outputPath string) *DiagramGenerator {
    return &DiagramGenerator{
        outputPath: outputPath,
        pythonPath: "python3",
    }
}

func (d *DiagramGenerator) GenerateInfrastructureDiagram(terraform *parser.TerraformConfig) (string, error) {
    data := map[string]interface{}{
        "resources": terraform.Resources,
        "modules":   terraform.Modules,
        "output_path": d.outputPath,
    }
    
    jsonData, err := json.Marshal(data)
    if err != nil {
        return "", err
    }
    
    scriptPath := filepath.Join("python", "diagram_generator.py")
    cmd := exec.Command(d.pythonPath, scriptPath, "infrastructure")
    cmd.Stdin = strings.NewReader(string(jsonData))
    
    output, err := cmd.CombinedOutput()
    if err != nil {
        logrus.Errorf("Diagram generation failed: %s", output)
        return "", fmt.Errorf("failed to generate diagram: %w", err)
    }
    
    diagramPath := filepath.Join(d.outputPath, "infrastructure_diagram.png")
    return diagramPath, nil
}
