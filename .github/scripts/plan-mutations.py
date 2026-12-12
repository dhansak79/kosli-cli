import json
import os
import re
import subprocess
from pathlib import Path


CLI = "./cmd/kosli"
DOCKER_PACKAGES = {"./internal/digest", "./internal/docker"}
FULL_SCAN_FILES = {
    ".github/scripts/plan-mutations.py",
    ".github/workflows/pr-mutation-tests.yml",
    "cmd/kosli/mutation-ci-skip.txt",
    "cmd/kosli/mutation_ci_test.go",
    "go.mod",
    "go.sum",
}


def command(*args):
    return subprocess.check_output(args, text=True)


def discover_packages():
    return {
        "./" + Path(directory).relative_to(Path.cwd()).as_posix()
        for directory in command("go", "list", "-f", "{{.Dir}}", "./...").splitlines()
    }


def select_packages(packages, base):
    if not base:
        return packages, ""
    changed = set(
        command("git", "diff", "--name-only", "-z", "--diff-filter=ACMRT", base, "HEAD").split("\0")
    )
    if changed.intersection(FULL_SCAN_FILES):
        return packages, ""
    touched = {
        "./" + Path(name).parent.as_posix()
        for name in changed
        if name.endswith(".go") and not name.endswith("_test.go")
    }
    return packages & touched, f"--diff={base}"


def internal_jobs(packages, diff):
    internal = sorted(
        package
        for package in packages - DOCKER_PACKAGES - {CLI}
        if not any(package.startswith(parent + "/") for parent in packages)
    )
    jobs = []
    for offset in range(0, len(internal), 6):
        batch = internal[offset : offset + 6]
        selection = "" if "./internal/kube" in batch else "--test-selection"
        jobs.append({
            "name": f"packages-{offset // 6 + 1}",
            "packages": " ".join(batch),
            "options": " ".join((diff, selection)).strip(),
            "cli": False,
        })
    return jobs


def docker_job(packages, diff):
    selected = sorted(packages & DOCKER_PACKAGES)
    return {"name": "docker", "packages": " ".join(selected), "options": diff, "docker": True}


def cli_jobs(diff):
    if diff:
        return [{"name": "cli", "packages": CLI, "options": f"{diff} --test-selection", "cli": True}]

    # Each job compiles the same CLI suite and mutates a disjoint set of files.
    files = sorted(command("go", "list", "-f", "{{range .GoFiles}}{{println .}}{{end}}", CLI).split())
    shards = min(8, len(files))
    return [cli_shard(files, shard, shards) for shard in range(shards)]


def cli_shard(files, shard, shards):
    excluded = [re.escape(name) for i, name in enumerate(files) if i % shards != shard]
    pattern = "|".join(excluded).replace(r"\.", "[.]")
    return {
        "name": f"cli-{shard + 1}",
        "packages": CLI,
        "options": f'--test-selection --exclude-files="(^|/)({pattern})$"',
        "cli": True,
    }


def plan(base):
    packages, diff = select_packages(discover_packages(), base)
    jobs = internal_jobs(packages, diff)
    if packages.intersection(DOCKER_PACKAGES):
        jobs.append(docker_job(packages, diff))
    if CLI in packages:
        jobs.extend(cli_jobs(diff))
    return jobs


jobs = plan(os.environ.get("PR_BASE_SHA", ""))
with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as output:
    print(f"has_work={str(bool(jobs)).lower()}", file=output)
    print(f"matrix={json.dumps({'include': jobs}, separators=(',', ':'))}", file=output)
