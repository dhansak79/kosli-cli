import json
import os
import re
import subprocess
from pathlib import Path


CLI = "./cmd/kosli"
INTEGRATION_PACKAGES = {"./internal/digest", "./internal/docker", "./internal/kube"}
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


def plan(base):
    packages = {
        "./" + Path(directory).relative_to(Path.cwd()).as_posix()
        for directory in command("go", "list", "-f", "{{.Dir}}", "./...").splitlines()
    }
    diff = ""
    if base:
        changed = set(
            command("git", "diff", "--name-only", "-z", "--diff-filter=ACMRT", base, "HEAD").split("\0")
        )
        if not changed.intersection(FULL_SCAN_FILES):
            diff = f"--diff={base}"
            packages.intersection_update(
                "./" + Path(name).parent.as_posix()
                for name in changed
                if name.endswith(".go") and not name.endswith("_test.go")
            )

    jobs = []
    internal = sorted(
        package
        for package in packages - {CLI}
        if not any(package.startswith(parent + "/") for parent in packages)
    )
    for offset in range(0, len(internal), 6):
        batch = internal[offset : offset + 6]
        selection = "" if INTEGRATION_PACKAGES.intersection(batch) else "--test-selection"
        jobs.append({
            "name": f"packages-{offset // 6 + 1}",
            "packages": " ".join(batch),
            "options": " ".join((diff, selection)).strip(),
            "cli": False,
        })

    if CLI in packages:
        if diff:
            jobs.append({"name": "cli", "packages": CLI, "options": f"{diff} --test-selection", "cli": True})
        else:
            # Each job compiles the same CLI suite and mutates a disjoint set of files.
            files = sorted(command("go", "list", "-f", "{{range .GoFiles}}{{println .}}{{end}}", CLI).split())
            shards = min(8, len(files))
            for shard in range(shards):
                excluded = [re.escape(name) for i, name in enumerate(files) if i % shards != shard]
                pattern = "|".join(excluded).replace(r"\.", "[.]")
                jobs.append({
                    "name": f"cli-{shard + 1}",
                    "packages": CLI,
                    "options": f'--test-selection --exclude-files="(^|/)({pattern})$"',
                    "cli": True,
                })

    return jobs


jobs = plan(os.environ.get("PR_BASE_SHA", ""))
with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as output:
    print(f"has_work={str(bool(jobs)).lower()}", file=output)
    print(f"matrix={json.dumps({'include': jobs}, separators=(',', ':'))}", file=output)
