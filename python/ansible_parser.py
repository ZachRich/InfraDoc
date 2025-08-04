#!/usr/bin/env python3
import json
import os
import sys
import yaml
from pathlib import Path

class AnsibleParser:
    def __init__(self):
        self.playbooks = []
        
    def parse_directory(self, path):
        path_obj = Path(path)
        yaml_files = list(path_obj.rglob("*.yml")) + list(path_obj.rglob("*.yaml"))
        
        for yaml_file in yaml_files:
            if any(skip in str(yaml_file) for skip in ['.github', 'molecule', 'tests']):
                continue
                
            try:
                playbook_data = self.parse_file(str(yaml_file))
                if playbook_data:
                    self.playbooks.extend(playbook_data)
            except Exception as e:
                print(f"Error parsing {yaml_file}: {e}", file=sys.stderr)
                
        return self.playbooks
    
    def parse_file(self, filepath):
        with open(filepath, 'r') as f:
            try:
                content = yaml.safe_load(f)
            except yaml.YAMLError:
                return []
        
        if not content:
            return []
            
        if isinstance(content, list):
            return self.parse_playbook(content, filepath)
        
        return []
    
    def parse_playbook(self, plays, filepath):
        playbooks = []
        
        for play in plays:
            if not isinstance(play, dict):
                continue
                
            playbook = {
                'name': play.get('name', 'Unnamed Play'),
                'hosts': play.get('hosts', 'all'),
                'tasks': [],
                'vars': play.get('vars', {}),
                'roles': [],
                'file': filepath
            }
            
            if 'tasks' in play:
                for task in play['tasks']:
                    parsed_task = self.parse_task(task)
                    if parsed_task:
                        playbook['tasks'].append(parsed_task)
            
            if 'roles' in play:
                for role in play['roles']:
                    if isinstance(role, str):
                        playbook['roles'].append(role)
                    elif isinstance(role, dict) and 'role' in role:
                        playbook['roles'].append(role['role'])
            
            playbooks.append(playbook)
            
        return playbooks
    
    def parse_task(self, task):
        if not isinstance(task, dict):
            return None
            
        parsed_task = {
            'name': task.get('name', 'Unnamed Task'),
            'module': None,
            'args': {},
            'when': task.get('when', ''),
            'tags': task.get('tags', [])
        }
        
        modules = [
            'apt', 'yum', 'dnf', 'package',
            'file', 'copy', 'template', 'lineinfile',
            'service', 'systemd', 'docker_container',
            'shell', 'command', 'script',
            'git', 'get_url', 'uri',
            'user', 'group', 'authorized_key',
            'debug', 'set_fact', 'include_tasks'
        ]
        
        for key in task.keys():
            if key in modules or '.' in key:
                parsed_task['module'] = key
                parsed_task['args'] = task[key] if isinstance(task[key], dict) else {'_raw': task[key]}
                break
        
        if 'block' in task:
            parsed_task['module'] = 'block'
            parsed_task['args'] = {'tasks': len(task.get('block', []))}
        
        return parsed_task if parsed_task['module'] else None

def main():
    if len(sys.argv) < 2:
        print(json.dumps([]))
        sys.exit(0)
    
    path = sys.argv[1]
    parser = AnsibleParser()
    playbooks = parser.parse_directory(path)
    
    print(json.dumps(playbooks))

if __name__ == "__main__":
    main()
