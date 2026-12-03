#!/usr/bin/env python3
"""Generate formatted Chinese/English GitHub Release notes from CHANGELOG.md and git history."""

import argparse
import os
import re
import subprocess
from typing import List, Optional, Tuple


CONVENTIONAL_RE = re.compile(
    r"^(?P<type>[a-zA-Z]+)(?:\((?P<scope>[^)]+)\))?(?P<breaking>!)?: (?P<desc>.+)$"
)


def run_git(args: List[str]) -> str:
    res = subprocess.run(["git", *args], capture_output=True, text=True, check=False)
    if res.returncode != 0:
        return ""
    return res.stdout.strip()


def find_previous_tag(tag: str) -> Optional[str]:
    # Check if tag itself exists in git refs.
    tag_exists = run_git(["rev-parse", "-q", "--verify", f"refs/tags/{tag}"]) != ""
    if tag_exists:
        prev = run_git(["describe", "--tags", "--abbrev=0", f"{tag}^"])
        return prev or None
    latest = run_git(["describe", "--tags", "--abbrev=0"])
    if latest and latest != tag:
        return latest
    return None


def extract_changelog_section(changelog_path: str, tag: str, has_prev_tag: bool) -> str:
    if not os.path.exists(changelog_path):
        return ""
    with open(changelog_path, "r", encoding="utf-8") as f:
        content = f.read()

    ver = tag.lstrip("vV")
    patterns = [rf"^## \[{re.escape(ver)}\][^\n]*\n"]
    if not has_prev_tag:
        patterns.append(r"^## \[Unreleased\][^\n]*\n")

    for pat in patterns:
        m = re.search(pat, content, flags=re.MULTILINE)
        if not m:
            continue
        rest = content[m.end() :]
        next_heading = re.search(r"^## \[", rest, flags=re.MULTILINE)
        section = rest[: next_heading.start()] if next_heading else rest
        cleaned = section.strip()
        if cleaned:
            return cleaned
    return ""


def collect_commits(prev_tag: Optional[str], tag: str) -> List[Tuple[str, str, str]]:
    tag_exists = run_git(["rev-parse", "-q", "--verify", f"refs/tags/{tag}"]) != ""
    target_ref = tag if tag_exists else "HEAD"
    rev_range = f"{prev_tag}..{target_ref}" if prev_tag else target_ref

    raw = run_git(["log", "--no-merges", "--format=%h%x1f%s%x1f%an", rev_range])
    if not raw:
        return []
    commits: List[Tuple[str, str, str]] = []
    for line in raw.splitlines():
        parts = line.split("\x1f")
        if len(parts) == 3:
            commits.append((parts[0], parts[1].strip(), parts[2].strip()))
    return commits


def format_commit_groups(commits: List[Tuple[str, str, str]]) -> str:
    buckets = {
        "feat": [],
        "fix": [],
        "perf": [],
        "docs": [],
        "other": [],
    }

    for short_hash, subject, author in commits:
        m = CONVENTIONAL_RE.match(subject)
        if not m:
            buckets["other"].append(f"- {subject} (`{short_hash}`, @{author})")
            continue
        ctype = m.group("type").lower()
        scope = m.group("scope")
        breaking = " **[BREAKING]**" if m.group("breaking") else ""
        desc = m.group("desc")
        prefix = f"**{scope}**: " if scope else ""
        entry = f"- {prefix}{desc}{breaking} (`{short_hash}`)"

        if ctype == "feat":
            buckets["feat"].append(entry)
        elif ctype == "fix":
            buckets["fix"].append(entry)
        elif ctype in ("perf", "refactor", "style"):
            buckets["perf"].append(entry)
        elif ctype in ("docs", "ci", "chore", "build", "test"):
            buckets["docs"].append(entry)
        else:
            buckets["other"].append(entry)

    sections = [
        ("### ✨ 新功能 (Features)", buckets["feat"]),
        ("### 🐛 问题修复 (Bug Fixes)", buckets["fix"]),
        ("### ⚡ 体验与优化 (Improvements)", buckets["perf"]),
        ("### 📚 文档与工程 (Docs, Tests & CI)", buckets["docs"]),
        ("### 📦 其他变更 (Other Changes)", buckets["other"]),
    ]

    rendered = []
    for title, items in sections:
        if items:
            rendered.append(title + "\n\n" + "\n".join(items))
    return "\n\n".join(rendered)


def build_release_notes(tag: str, repo: str) -> str:
    prev_tag = find_previous_tag(tag)
    changelog_body = extract_changelog_section("CHANGELOG.md", tag, prev_tag is not None)
    commits = collect_commits(prev_tag, tag)
    commit_groups = format_commit_groups(commits)

    parts: List[str] = [f"## BuildBook {tag} 发布说明\n"]

    if changelog_body:
        parts.append("### 📋 更新摘要 (Changelog)\n\n" + changelog_body)

    if commit_groups:
        parts.append(commit_groups)

    downloads = f"""### 📦 三端安装包下载说明

| 平台 | 推荐安装包 | 便携版 / 压缩包 | 系统要求 |
| :--- | :--- | :--- | :--- |
| **macOS** (Apple Silicon & Intel 通用) | `BuildBook-{tag}-macOS-universal.dmg` | `BuildBook-{tag}-macOS-universal.zip` | macOS 10.13+ |
| **Windows** (64位) | `BuildBook-{tag}-windows-amd64-setup.exe` | `BuildBook-{tag}-windows-amd64-portable.zip` | Windows 10/11 (WebView2) |
| **Linux** (64位) | `BuildBook-{tag}-linux-amd64.deb` | `BuildBook-{tag}-linux-amd64.tar.gz` | GTK3 + WebKitGTK 4.1 |

> 校验文件：`SHA256SUMS.txt`

#### macOS 首次打开提示「已损坏」或「无法验证开发者」？
由于开源个人项目暂未购买 Apple 开发者签名证书，安装后可在终端执行以下命令解除隔离属性即可正常打开：
```bash
xattr -cr /Applications/BuildBook.app
```"""
    parts.append(downloads)

    if prev_tag and repo:
        parts.append(f"**完整代码对比**: https://github.com/{repo}/compare/{prev_tag}...{tag}")
    elif repo:
        parts.append(f"**版本源码**: https://github.com/{repo}/releases/tag/{tag}")

    return "\n\n---\n\n".join(parts) + "\n"


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--tag", required=True, help="Release tag (e.g. v1.1.0)")
    parser.add_argument("--repo", default="ion-lgb/buildbook", help="owner/repo slug")
    parser.add_argument("--output", required=True, help="Output markdown path")
    args = parser.parse_args()

    notes = build_release_notes(args.tag, args.repo)
    with open(args.output, "w", encoding="utf-8") as f:
        f.write(notes)


if __name__ == "__main__":
    main()
