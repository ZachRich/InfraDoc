package parser

import (
    "encoding/json"
    "fmt"
    "os/exec"
    "path/filepath"
)

type AnsibleParser struct {
    pythonPath string
}

func NewAnsibleParser() *AnsibleParser {
    return &AnsibleParser{
        pythonPath: "python3",
    }
}

func (p *AnsibleParser) ParseDirectory(path string) ([]AnsiblePlaybook, error) {
    scriptPath := filepath.Join("python", "ansible_parser.py")
    cmd := exec.Command(p.pythonPath, scriptPath, path)
    
    output, err := cmd.Output()
    if err != nil {
        return nil, fmt.Errorf("failed to execute Python parser: %w", err)
    }
    
    var playbooks []AnsiblePlaybook
    if err := json.Unmarshal(output, &playbooks); err != nil {
        return nil, fmt.Errorf("failed to parse Python output: %w", err)
    }
    
    return playbooks, nil
}
