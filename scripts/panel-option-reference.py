#!/usr/bin/env python3
"""Generate the panel option reference from the shipped templates and locale files."""

import argparse
import re
import tomllib
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
PANELS = ROOT / "web/html"
LABEL = re.compile(r'\bi18n\s+"([\w.-]+)"')
FIELD = re.compile(r'\bv-model(?:\.[\w.-]+)?\s*=\s*"([^"]+)"')


def lookup(locale, key):
    value = locale
    for part in key.split("."):
        if not isinstance(value, dict) or part not in value:
            return None
        value = value[part]
    if isinstance(value, dict):
        value = value.get("other")
    return value if isinstance(value, str) else None


def cell(value):
    return " ".join(value.split()).replace("|", "&#124;").replace("<", "&lt;").replace(">", "&gt;")


def render():
    translations = ROOT / "web/translation"
    with (translations / "translate.en_US.toml").open("rb") as source:
        english = tomllib.load(source)
    with (translations / "translate.fa_IR.toml").open("rb") as source:
        persian = tomllib.load(source)
    lines = [
        "# Panel option reference / مرجع گزینه‌های پنل",
        "",
        "Start with the [panel guide](PANEL-GUIDE.md), [راهنمای فارسی](PANEL-GUIDE.fa.md)",
        "or the [documentation index](INDEX.md).",
        "",
        "This reference lists the translated labels and form bindings in the shipped",
        "panel templates, including shared dialogs, protocol-specific and legacy forms.",
        "Availability depends on permissions, protocol, location and configuration.",
        "A form binding identifies a control in source and is not an API parameter.",
        "Run `python3 scripts/panel-option-reference.py` to refresh this page.",
        "",
        "این مرجع برچسب‌ها و فیلدهای فرم را بر اساس قالب‌های همین نسخه فهرست می‌کند.",
        "دسترسی به گزینه‌ها به نقش، پروتکل، محل اجرا و تنظیمات بستگی دارد.",
        "",
        "## Template index",
        "",
    ]
    blocks = []
    for index, template in enumerate(sorted(PANELS.rglob("*.html")), 1):
        path = template.relative_to(PANELS).as_posix()
        source = template.read_text(encoding="utf-8")
        keys = sorted(set(LABEL.findall(source)))
        controls = sorted(set(FIELD.findall(source)))
        if not keys and not controls:
            continue
        lines.append(f"- [{path}](#template-{index})")
        block = [
            "",
            f'<a id="template-{index}"></a>',
            f"## {path}",
            "",
            f"[Source template](../web/html/{path})",
            "",
        ]
        if keys:
            block += ["| English | فارسی | Translation key |", "| --- | --- | --- |"]
            for key in keys:
                en = lookup(english, key)
                fa = lookup(persian, key)
                if en is None or fa is None:
                    raise ValueError(f"{path}: missing label {key}")
                block.append(f"| {cell(en)} | {cell(fa)} | `{key}` |")
            block.append("")
        if controls:
            block += ["<details>", "<summary>Form bindings / فیلدهای فرم</summary>", ""]
            block.extend(f"- `{control}`" for control in controls)
            block += ["", "</details>"]
        blocks.extend(block)
    return "\n".join(lines + blocks).rstrip() + "\n"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", action="store_true", help="Check the committed reference")
    args = parser.parse_args()
    output = ROOT / "docs/PANEL-OPTIONS.md"
    content = render()
    if args.check:
        if not output.exists() or output.read_text(encoding="utf-8") != content:
            parser.exit(1, "Panel option reference is out of date. Regenerate it first.\n")
    else:
        output.write_text(content, encoding="utf-8")


if __name__ == "__main__":
    main()
