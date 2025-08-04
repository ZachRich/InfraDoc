package parser

import "time"

type Resource struct {
    ID           string                 `json:"id"`
    Type         string                 `json:"type"`
    Name         string                 `json:"name"`
    Provider     string                 `json:"provider"`
    Attributes   map[string]interface{} `json:"attributes"`
    Dependencies []string               `json:"dependencies"`
    File         string                 `json:"file"`
    Line         int                    `json:"line"`
}

type Module struct {
    Name      string                 `json:"name"`
    Source    string                 `json:"source"`
    Version   string                 `json:"version"`
    Variables map[string]interface{} `json:"variables"`
    File      string                 `json:"file"`
}

type Variable struct {
    Name        string      `json:"name"`
    Type        string      `json:"type"`
    Default     interface{} `json:"default"`
    Description string      `json:"description"`
    Sensitive   bool        `json:"sensitive"`
    File        string      `json:"file"`
}

type TerraformConfig struct {
    Resources   []Resource  `json:"resources"`
    Modules     []Module    `json:"modules"`
    Variables   []Variable  `json:"variables"`
    Outputs     []Output    `json:"outputs"`
    DataSources []Resource  `json:"data_sources"`
}

type Output struct {
    Name        string      `json:"name"`
    Value       interface{} `json:"value"`
    Description string      `json:"description"`
    Sensitive   bool        `json:"sensitive"`
}

type AnsiblePlaybook struct {
    Name     string                 `json:"name"`
    Hosts    string                 `json:"hosts"`
    Tasks    []AnsibleTask          `json:"tasks"`
    Vars     map[string]interface{} `json:"vars"`
    Roles    []string               `json:"roles"`
    File     string                 `json:"file"`
}

type AnsibleTask struct {
    Name   string                 `json:"name"`
    Module string                 `json:"module"`
    Args   map[string]interface{} `json:"args"`
    When   string                 `json:"when,omitempty"`
    Tags   []string               `json:"tags,omitempty"`
}

type InfrastructureAnalysis struct {
    ScanID        string            `json:"scan_id"`
    Path          string            `json:"path"`
    Timestamp     time.Time         `json:"timestamp"`
    Terraform     *TerraformConfig  `json:"terraform,omitempty"`
    Ansible       []AnsiblePlaybook `json:"ansible,omitempty"`
    Statistics    Statistics        `json:"statistics"`
}

type Statistics struct {
    TotalResources   int            `json:"total_resources"`
    TotalModules     int            `json:"total_modules"`
    TotalPlaybooks   int            `json:"total_playbooks"`
    TotalTasks       int            `json:"total_tasks"`
    ResourcesByType  map[string]int `json:"resources_by_type"`
    ProviderCount    map[string]int `json:"provider_count"`
}
