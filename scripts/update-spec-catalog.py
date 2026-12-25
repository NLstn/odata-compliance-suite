#!/usr/bin/env python3
"""Refresh the pinned OASIS heading inventory (not normative requirement text).

Run manually when changing editions. CI consumes the checked-in JSON offline.
"""
import json
import re
import urllib.request
from html.parser import HTMLParser
from pathlib import Path

BASE = "https://docs.oasis-open.org/odata/"
DOCUMENTS = []
for part in ("part1-protocol", "part2-url-conventions", "part3-csdl"):
    DOCUMENTS.append(("4.0", part, BASE + f"odata/v4.0/errata03/os/complete/{part}/odata-v4.0-errata03-os-{part}-complete.html"))
DOCUMENTS.append(("4.0", "odata-json-format", BASE + "odata-json-format/v4.0/errata03/os/odata-json-format-v4.0-errata03-os-complete.html"))
for version, edition in (("4.01", "os"), ("4.02", "cs01")):
    for part in ("part1-protocol", "part2-url-conventions"):
        DOCUMENTS.append((version, part, BASE + f"odata/v{version}/{edition}/{part}/odata-v{version}-{edition}-{part}.html"))
    for name in ("odata-json-format", "odata-csdl-xml", "odata-csdl-json"):
        DOCUMENTS.append((version, name, BASE + f"{name}/v{version}/{edition}/{name}-v{version}-{edition}.html"))


class Headings(HTMLParser):
    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.heading = None
        self.sections = []

    def handle_starttag(self, tag, attrs):
        if re.fullmatch(r"h[1-6]", tag):
            self.heading = {"tag": tag, "anchors": [], "text": []}
        if self.heading is not None:
            for name, value in attrs:
                if name in ("id", "name") and value:
                    self.heading["anchors"].append(value)

    def handle_data(self, data):
        if self.heading is not None:
            self.heading["text"].append(data)

    def handle_endtag(self, tag):
        if self.heading is None or tag != self.heading["tag"]:
            return
        heading = self.heading
        self.heading = None
        title = " ".join("".join(heading["text"]).split())
        match = re.fullmatch(r"(\d+(?:\.\d+)*)\.?\s+(.+)", title)
        if not match or (not self.sections and match[1] != "1"):
            return
        anchors = list(dict.fromkeys(heading["anchors"]))
        if not anchors:
            raise ValueError(f"No anchor for numbered heading: {title}")
        # Prefer semantic IDs, otherwise the edition's first generated TOC ID.
        # Word exports can attach stale bookmark IDs to a neighboring
        # heading. Keep TOC IDs and semantic IDs whose label actually matches.
        # Modern HTML uses a numbered heading ID plus a human-readable ID.
        def norm(value):
            return "".join(c.lower() for c in value if c.isalnum())
        wanted = norm(match[2])
        toc = [a for a in anchors if a.startswith("_Toc")]
        semantic = [a for a in anchors if norm(a.removeprefix("sec_")) == wanted]
        if toc:
            anchors = list(dict.fromkeys(semantic + toc))
        else:
            anchors = list(dict.fromkeys(semantic + anchors))
        self.sections.append({"number": match[1], "title": match[2], "anchors": anchors})


def parse_document(version, name, url, data):
    parser = Headings()
    encoding = "windows-1252" if b"charset=windows-1252" in data[:4096].lower() else "utf-8"
    parser.feed(data.decode(encoding))
    if not parser.sections or len({s["number"] for s in parser.sections}) != len(parser.sections):
        raise ValueError(f"Missing or duplicate section numbers: {url}")
    aliases = []
    # Official latest-edition redirect aliases for 4.01 and 4.0 JSON.
    if version == "4.01":
        folder = "odata" if name.startswith("part") else name
        aliases.append(BASE + f"{folder}/v4.01/" + (f"odata-v4.01-{name}.html" if name.startswith("part") else f"{name}-v4.01.html"))
    elif version == "4.0" and name == "odata-json-format":
        aliases.append(BASE + "odata-json-format/v4.0/odata-json-format-v4.0.html")
    return {"version": version, "name": name, "url": url, "aliases": aliases, "sections": parser.sections}


def serialize(documents):
    # One row per section makes catalog changes reviewable.
    lines = ["["]
    for i, doc in enumerate(documents):
        lines.append("  {")
        for key in ("version", "name", "url", "aliases"):
            lines.append(f'    {json.dumps(key)}: {json.dumps(doc[key], ensure_ascii=False)},')
        lines.append('    "sections": [')
        for j, section in enumerate(doc["sections"]):
            lines.append("      " + json.dumps(section, ensure_ascii=False) + ("," if j < len(doc["sections"]) - 1 else ""))
        lines.append("    ]")
        lines.append("  }" + ("," if i < len(documents) - 1 else ""))
    lines.append("]")
    return "\n".join(lines) + "\n"


def main():
    result = []
    for version, name, url in DOCUMENTS:
        with urllib.request.urlopen(url, timeout=60) as response:
            result.append(parse_document(version, name, url, response.read()))
    target = Path(__file__).resolve().parents[1] / "coverage" / "spec-sections.json"
    target.write_text(serialize(result), encoding="utf-8")


if __name__ == "__main__":
    main()
