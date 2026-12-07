
#!/usr/bin/env python3
"""
Go dependency audit.

Run from a Go module root:

    python3 dep_audit.py
    python3 dep_audit.py --tests
    python3 dep_audit.py --out dependency-report

Outputs:
    package-dependencies.dot
    directory-dependencies.dot
    dependencies.json

Render graphs with Graphviz:

    dot -Tsvg dependency-report/package-dependencies.dot \
        -o dependency-report/package-dependencies.svg

    dot -Tsvg dependency-report/directory-dependencies.dot \
        -o dependency-report/directory-dependencies.svg
"""

from __future__ import annotations

import argparse
import json
import subprocess
import sys
from collections import defaultdict
from pathlib import Path


def run_command(args: list[str], cwd: Path) -> str:
    result = subprocess.run(
        args,
        cwd=cwd,
        stdout=subprocess.PIPE,
        stderr=subprocess.PIPE,
        text=True,
        encoding="utf-8",
        errors="replace",
    )

    if result.returncode != 0 and not result.stdout:
        raise RuntimeError(
            f"Command failed: {' '.join(args)}\n{result.stderr}"
        )

    return result.stdout


def decode_json_stream(content: str) -> list[dict]:
    """Decode concatenated JSON objects emitted by go list -json."""
    decoder = json.JSONDecoder()
    result = []
    pos = 0

    while pos < len(content):
        while pos < len(content) and content[pos].isspace():
            pos += 1

        if pos >= len(content):
            break

        try:
            obj, pos = decoder.raw_decode(content, pos)
            result.append(obj)
        except json.JSONDecodeError as exc:
            raise RuntimeError(
                f"Cannot decode go list output at offset {pos}: {exc}"
            ) from exc

    return result


def get_module_path(root: Path) -> str:
    output = run_command(
        ["go", "list", "-m", "-f", "{{.Path}}"],
        root,
    ).strip()

    if not output:
        raise RuntimeError("Cannot determine Go module path.")

    return output


def get_packages(root: Path, include_tests: bool) -> list[dict]:
    args = ["go", "list", "-e", "-json"]

    if include_tests:
        args.append("-test")

    args.append("./...")

    output = run_command(args, root)
    return decode_json_stream(output)


def is_internal_package(import_path: str, module_path: str) -> bool:
    return (
        import_path == module_path
        or import_path.startswith(module_path + "/")
    )


def relative_dir(package: dict, root: Path) -> str:
    directory = Path(package.get("Dir", "")).resolve()

    try:
        relative = directory.relative_to(root.resolve())
        value = relative.as_posix()
        return value if value != "." else "."
    except ValueError:
        return package.get("ImportPath", "")


def collect_graph(
    packages: list[dict],
    root: Path,
    module_path: str,
) -> dict:
    internal = {}

    for package in packages:
        import_path = package.get("ImportPath", "")

        if not import_path:
            continue

        if not is_internal_package(import_path, module_path):
            continue

        # Ignore synthetic test main packages.
        if package.get("ForTest"):
            continue

        internal[import_path] = {
            "import_path": import_path,
            "directory": relative_dir(package, root),
            "name": package.get("Name", ""),
            "go_files": package.get("GoFiles", []),
            "test_files": package.get("TestGoFiles", []),
            "errors": package.get("DepsErrors", []),
        }

    edges = set()
    external = defaultdict(set)

    for package in packages:
        source = package.get("ImportPath", "")

        if source not in internal:
            continue

        for target in package.get("Imports", []):
            if target in internal:
                if source != target:
                    edges.add((source, target))
            else:
                external[source].add(target)

    return {
        "module": module_path,
        "packages": internal,
        "edges": sorted(edges),
        "external": {
            key: sorted(value)
            for key, value in sorted(external.items())
        },
    }


def build_directory_graph(graph: dict) -> dict:
    directories = set()
    edges = set()
    package_edges = defaultdict(list)

    packages = graph["packages"]

    for package in packages.values():
        directories.add(package["directory"])

    for source, target in graph["edges"]:
        source_dir = packages[source]["directory"]
        target_dir = packages[target]["directory"]

        if source_dir == target_dir:
            continue

        edges.add((source_dir, target_dir))
        package_edges[(source_dir, target_dir)].append(
            [source, target]
        )

    return {
        "nodes": sorted(directories),
        "edges": [
            {
                "from": source,
                "to": target,
                "packages": package_edges[(source, target)],
            }
            for source, target in sorted(edges)
        ],
    }


def dot_escape(value: str) -> str:
    return (
        value.replace("\\", "\\\\")
        .replace('"', '\\"')
        .replace("\n", "\\n")
    )


def write_package_dot(graph: dict, output: Path) -> None:
    lines = [
        "digraph PackageDependencies {",
        '  graph [rankdir="LR", overlap=false, splines=true];',
        '  node [shape=box, style="rounded,filled", fillcolor="#EAF2F8"];',
        '  edge [color="#64748b", arrowsize=0.7];',
    ]

    for import_path in sorted(graph["packages"]):
        package = graph["packages"][import_path]
        label = import_path

        lines.append(
            f'  "{dot_escape(import_path)}" '
            f'[label="{dot_escape(label)}"];'
        )

    for source, target in graph["edges"]:
        lines.append(
            f'  "{dot_escape(source)}" -> "{dot_escape(target)}";'
        )

    lines.append("}")

    output.write_text("\n".join(lines) + "\n", encoding="utf-8")


def write_directory_dot(graph: dict, output: Path) -> None:
    directory_graph = build_directory_graph(graph)

    lines = [
        "digraph DirectoryDependencies {",
        '  graph [rankdir="LR", overlap=false, splines=true];',
        '  node [shape=box, style="rounded,filled", fillcolor="#DDEFE5"];',
        '  edge [color="#64748b", arrowsize=0.7];',
    ]

    for directory in directory_graph["nodes"]:
        lines.append(
            f'  "{dot_escape(directory)}";'
        )

    for edge in directory_graph["edges"]:
        source = edge["from"]
        target = edge["to"]
        count = len(edge["packages"])

        lines.append(
            f'  "{dot_escape(source)}" -> "{dot_escape(target)}" '
            f'[label="{count}"];'
        )

    lines.append("}")

    output.write_text("\n".join(lines) + "\n", encoding="utf-8")


def write_json(graph: dict, output: Path) -> None:
    directory_graph = build_directory_graph(graph)

    result = {
        "module": graph["module"],
        "summary": {
            "package_count": len(graph["packages"]),
            "package_edge_count": len(graph["edges"]),
            "directory_count": len(directory_graph["nodes"]),
            "directory_edge_count": len(directory_graph["edges"]),
        },
        "packages": graph["packages"],
        "package_edges": [
            {"from": source, "to": target}
            for source, target in graph["edges"]
        ],
        "directory_graph": directory_graph,
        "external_dependencies": graph["external"],
    }

    output.write_text(
        json.dumps(result, indent=2, ensure_ascii=False) + "\n",
        encoding="utf-8",
    )


def print_summary(graph: dict) -> None:
    directory_graph = build_directory_graph(graph)

    print()
    print("=" * 60)
    print("Go Dependency Audit")
    print("=" * 60)
    print(f"Module:             {graph['module']}")
    print(f"Packages:           {len(graph['packages'])}")
    print(f"Package edges:      {len(graph['edges'])}")
    print(f"Directories:        {len(directory_graph['nodes'])}")
    print(f"Directory edges:    {len(directory_graph['edges'])}")
    print()

    incoming = defaultdict(int)
    outgoing = defaultdict(int)

    for source, target in graph["edges"]:
        outgoing[source] += 1
        incoming[target] += 1

    print("Most imported internal packages:")

    ranked = sorted(
        graph["packages"],
        key=lambda item: incoming[item],
        reverse=True,
    )

    for package in ranked[:20]:
        count = incoming[package]
        if count:
            print(f"  {count:4d}  {package}")

    print()
    print("Cross-directory dependencies:")

    for edge in directory_graph["edges"]:
        print(
            f"  {edge['from']} -> {edge['to']} "
            f"({len(edge['packages'])} package references)"
        )

    print()


def main() -> int:
    parser = argparse.ArgumentParser(
        description="Audit internal Go package dependencies."
    )

    parser.add_argument(
        "--root",
        type=Path,
        default=Path.cwd(),
        help="Go module root (default: current directory)",
    )

    parser.add_argument(
        "--out",
        type=Path,
        default=Path("dependency-report"),
        help="Output directory",
    )

    parser.add_argument(
        "--tests",
        action="store_true",
        help="Include test package dependencies",
    )

    args = parser.parse_args()

    root = args.root.resolve()
    output = args.out.resolve()

    if not (root / "go.mod").exists():
        print(f"ERROR: go.mod not found in {root}", file=sys.stderr)
        return 1

    try:
        module_path = get_module_path(root)
        packages = get_packages(root, args.tests)

        graph = collect_graph(
            packages,
            root,
            module_path,
        )

        output.mkdir(parents=True, exist_ok=True)

        write_package_dot(
            graph,
            output / "package-dependencies.dot",
        )

        write_directory_dot(
            graph,
            output / "directory-dependencies.dot",
        )

        write_json(
            graph,
            output / "dependencies.json",
        )

        print_summary(graph)

        print(f"Reports written to: {output}")

    except (RuntimeError, OSError) as exc:
        print(f"ERROR: {exc}", file=sys.stderr)
        return 1

    return 0


if __name__ == "__main__":
    sys.exit(main())
