#!/usr/bin/env python3
import json
import sys
import os
from pathlib import Path

def generate_diagram(diagram_type):
    output_path = Path("./diagrams")
    output_path.mkdir(exist_ok=True)
    
    from PIL import Image, ImageDraw, ImageFont
    
    img = Image.new('RGB', (800, 600), color='white')
    d = ImageDraw.Draw(img)
    
    d.rectangle([50, 50, 750, 550], outline='black', width=2)
    d.text((400, 300), f"{diagram_type.upper()} DIAGRAM", fill='black')
    
    colors = ['#FF9900', '#0078D4', '#4285F4', '#10B981']
    for i in range(4):
        x = 100 + i * 160
        y = 200
        d.rectangle([x, y, x+120, y+80], fill=colors[i], outline='black', width=1)
        d.text((x+60, y+40), f"Resource {i+1}", fill='white')
    
    for i in range(3):
        x1 = 220 + i * 160
        x2 = 260 + i * 160
        d.line([(x1, 240), (x2, 240)], fill='black', width=2)
    
    diagram_file = output_path / f"{diagram_type}_diagram.png"
    img.save(str(diagram_file))
    return str(diagram_file)

if __name__ == "__main__":
    diagram_type = sys.argv[1] if len(sys.argv) > 1 else "infrastructure"
    data = json.load(sys.stdin) if not sys.stdin.isatty() else {}
    result = generate_diagram(diagram_type)
    print(result)
