# Taking the Kosli CLI toward Code Health 10.0

*Working draft by Daniel Webb, 10 December 2026*

I wanted to find out what happens when you give a coding agent a measurable maintainability target and then have a separate reviewer inspect the result. The subject was the Kosli CLI, an actively maintained, open-source Go CLI used in enterprise delivery workflows. I ran the experiment on my fork so we could show the Kosli team the changes, the evidence behind them, and the issues worth discussing upstream.

Markus Borg and I had already worked on the *Street Fighter III: 3rd Strike* refactoring case study. That project reached Code Health 10.0 and used replay traces to compare behaviour frame by frame. The Kosli CLI posed a different verification problem. Its behaviour shows up in command output, exit codes, request payloads, generated evidence, and integrations with services a contributor may be unable to run locally. It also needed to keep taking upstream changes while the refactoring was in flight. [Street Fighter III case study](https://codescene.com/blog/case-study-refactoring-at-scale-with-agents) · [Kosli CLI upstream](https://github.com/kosli-dev/cli)

The goal is **10.0 for every scorable file in the study scope**. At this checkpoint, **505 files score 10.0 and 191 remain below it**. The fork has 39 merged PRs in this series, including upstream syncs, test improvements, and CI. The work also surfaced a security vulnerability that Kosli fixed upstream and several behaviour or coverage issues that we could track independently of the refactors. [Fork pull requests](https://github.com/dhansak79/kosli-cli/pulls?q=is%3Apr+is%3Amerged) · [CodeScene fork project](https://codescene.io/projects/88875)

## What changed in the fork

I compared fork commit `042022c9`, after PR #68, with its exact upstream merge base, `9d816474`. The local inventory covers tracked Go and Python files, including tests. A file contributes to the counts when CodeScene CLI 1.0.41 gives it a numeric score. The upstream tree has about 105,000 physical lines of Go, including comments, blank lines, and tests. [Pinned upstream tree](https://github.com/kosli-dev/cli/tree/9d81647445fa2aed2d9da1be5581ea023952e575) · [Pinned fork tree](https://github.com/dhansak79/kosli-cli/tree/042022c90cfa1543c8f9f35e62e0b841f3a0ace0)

| Local file-level measure | Upstream at `9d816474` | Fork at `042022c9` |
| --- | ---: | ---: |
| Scored Go and Python files | 507 | 696 |
| Below 9.0 | 79 | 49 |
| 9.0 to below 10.0 | 152 | 142 |
| Exactly 10.0 | 276 | 505 |
| Share at 10.0 | 54% | 73% |

File splits change the denominator. Among the **503 paths that have a score in both trees**, 38 improved, 465 held their score, and zero declined. The count below 9.0 in that same-path group fell from 75 to 49. Thirty-six of the matched paths reached 10.0. These are local file counts. The hosted project badges report CodeScene's separate average and hotspot measures. [Fork badges and their scope](https://github.com/dhansak79/kosli-cli/pull/9) · [CodeScene hotspot guide](https://codescene.io/docs/guides/technical/hotspots.html)

To reproduce the inventory, enumerate the tracked `.go` and `.py` paths at each pinned revision, run `cs review --output-format json "<revision>:./<path>"` under the same rules, and count the numeric scores. I reused scores from the earlier scan only for identical paths and Git blobs. Five upstream files and six fork files in this scope had no numeric score. [CodeScene CLI documentation](https://codescene.io/docs/cli/index.html)

### Hosted CodeScene comparison

I set up a hosted baseline project on a pinned upstream branch to compare with the fork. In the 10 December 2026 snapshots, **Hotspot Code Health rose from 6.8 to 10.0** and **System Code Health rose from 8.75 to 9.52**. The dashboard identified seven priority files to refactor on the baseline and zero on the fork. [Hosted upstream baseline](https://codescene.io/projects/88941) · [Hosted fork project](https://codescene.io/projects/88875)

**Hotspot Code Health measures maintainability where contributors make most of their changes.** CodeScene uses activity in Git to identify frequently changed files and averages their Code Health scores, weighting by lines of code. Hard-to-follow code in a hotspot costs time whenever someone has to trace its branches, understand its fixtures, or check its assumptions. The original Kubernetes test file, for example, scored 6.27 and had 12 non-merge revisions in the previous year. After the split, a contributor working on namespace filtering or pod collection can go straight to the tests for that behaviour. [CodeScene hotspot guide](https://codescene.io/docs/guides/technical/hotspots.html#what-is-a-hotspot) · [Code Health metric definitions](https://codescene.io/docs/guides/technical/code-health.html#the-code-health-profile-and-main-kpis) · [Kubernetes test refactor](https://github.com/dhansak79/kosli-cli/pull/47)

The reported **10.0** captures the health of the fork's hotspots at that checkpoint. As development moves to other files, the hotspot list can change, which makes this a useful measure to keep tracking alongside new upstream work. The file-by-file inventory covers the broader goal and still has 191 fork files below 10.0.

| Hosted CodeScene measure | Upstream baseline | Refactored fork |
| --- | ---: | ---: |
| Analysis time on 10 December 2026 (GMT) | 03:40 | 04:32 |
| Hotspot Code Health | 6.8 | 10.0 |
| Average Code Health on the dashboard | 8.7 | 9.5 |
| Code Health in the System map | 8.75 | 9.52 |
| Priority files to refactor | 7 | 0 |
| Files shown in the System map | 516 | 706 |
| Lines of code reported by CodeScene | 89,507 | 92,800 |

The hosted dashboards show Go, Python, and JavaScript. Their decline alerts reflect historical trends within each project, including **59 alerts on the upstream baseline and 39 on the fork**. The local result of zero declines applies to the 503 Go and Python paths scored at both pinned revisions. [CodeScene on decline alerts](https://codescene.io/docs/guides/technical/code-health.html#alerts-codescene-auto-detects-files-that-decline-in-code-health)

Select a screenshot to see it at full size.

| CodeScene view | Upstream baseline | Refactored fork |
| --- | --- | --- |
| Project dashboard | [![Upstream dashboard showing Hotspot Code Health 6.8 and seven priority files](kosli-code-health-assets/2026-12-10-upstream-dashboard.png)](kosli-code-health-assets/2026-12-10-upstream-dashboard.png) | [![Fork dashboard showing Hotspot Code Health 10.0 and zero priority files](kosli-code-health-assets/2026-12-10-fork-dashboard.png)](kosli-code-health-assets/2026-12-10-fork-dashboard.png) |
| System map | [![Upstream System map showing Code Health 8.75 across 516 displayed files](kosli-code-health-assets/2026-12-10-upstream-system-map.png)](kosli-code-health-assets/2026-12-10-upstream-system-map.png) | [![Fork System map showing Code Health 9.52 across 706 displayed files](kosli-code-health-assets/2026-12-10-fork-system-map.png)](kosli-code-health-assets/2026-12-10-fork-system-map.png) |

## How the work ran

I used Codex with **GPT-6.2 Sol, High reasoning** to make and verify changes, CodeScene MCP to decide where to work and score each result, and CodeRabbit to review committed changes. I set the priorities, kept behaviour changes visible, and decided what belonged in the fork, what warranted an upstream conversation, and what needed a private channel.

I always use **CodeScene and CodeRabbit together** for this kind of work. CodeScene gives me a repeatable measure of maintainability and shows me which parts of the code are driving the score. CodeRabbit reads the diff in context and flags things worth checking, such as a missed edge case or a test that fails to verify what it claims. Both can surface maintainability concerns. I use CodeScene's findings to guide the refactor, then use CodeRabbit's review and the test results to check the change from a different angle. [CodeScene MCP documentation](https://codescene.io/docs/developer-tools/mcp/codescene-mcp-server.html) · [CodeRabbit CLI documentation](https://docs.coderabbit.ai/cli#review-local-changes)

1. **Pick a hotspot with a reason to change.** Start with CodeScene's hotspots and review findings. Check Git history and the callers. When the project hotspot endpoint returned an empty result, we scored local files and combined those results with recent change counts. The first-pass priority was code that scored poorly and changed frequently.
2. **Establish the behaviour before editing.** Run the smallest relevant suite on the base revision and record its scope. Where an external service blocked verification, add a focused test around the existing behaviour or compare the parts that run with local fixtures. Keep the shared types, error contract, rationale comments, and command entry points visible.
3. **Refactor within a branch.** Extract responsibilities with names a maintainer would look for. For example, the AWS work separated ECS, Lambda, and S3 in three PRs, each with its own verification. Small, related changes could travel together when the same tests covered them. [ECS](https://github.com/dhansak79/kosli-cli/pull/10) · [Lambda](https://github.com/dhansak79/kosli-cli/pull/11) · [S3](https://github.com/dhansak79/kosli-cli/pull/12) · [Small grouped changes](https://github.com/dhansak79/kosli-cli/pull/56)
4. **Check the score and the behaviour independently.** Use `code_health_review` for individual files, `pre_commit_code_health_safeguard` for staged changes, and `analyze_change_set` for the full branch delta. If the safeguard reports a drop in Code Health, Codex can revise the edit and rerun the check before committing. Rerun the relevant tests. For some branches the comparison included every covered source block. For the CLI entry point, we also compared stdout, stderr, and exit codes directly. [CodeScene MCP tools](https://github.com/codescene-oss/codehealth-mcp/blob/main/docs/tools.md) · [CLI execution PR](https://github.com/dhansak79/kosli-cli/pull/62)
5. **Review the committed diff and verify each finding.** Run `coderabbit review --agent --fresh --committed --base-commit <base-sha>`. Check each observation against the original code and its callers. A confirmed regression is a reason to fix the branch. A pre-existing behaviour change can become a tracked issue. When the quota blocked a review, the PR recorded the manual review and the available test evidence. We used `coderabbit usage` to check when an included review became available. [CodeRabbit CLI](https://docs.coderabbit.ai/cli)
6. **Merge with an evidence trail.** The PR and commit bodies record the business case, the reason for each split, and the tests that ran. Hosted CodeScene checks and the fork's CI verify the submitted branch. Upstream syncs use merges that retain the upstream commits in the fork's history. [Fork CI](https://github.com/dhansak79/kosli-cli/pull/54) · [Example upstream sync](https://github.com/dhansak79/kosli-cli/pull/50)

The first startup refactor made the importance of the human review clear. The maintainer asked why this was worth doing now, why the boundaries made sense, which tests ran without a local Kosli server, and what CodeScene actually detected. That changed what I wrote in the commit bodies. It also led to restoring comments about past failures, giving the token round-trip an independent test, and making a configuration side effect explicit in the code. [Startup refactor and verification](https://github.com/dhansak79/kosli-cli/pull/1)

The Kubernetes test split shows how the checks complement each other. CodeScene scored the original file **6.27** and flagged low cohesion and complex test methods. We split the suite by responsibility, and all nine resulting files scored **10.0**. The same 33 cases passed in the short suite before and after the split, with statement coverage holding at 52.8%. CodeRabbit then spotted a missing assertion in the existing empty-namespace case. A separate PR added the assertion and exercised the collection path with a local HTTP fixture, bringing short-suite coverage to 92.2%. [Kubernetes test split #47](https://github.com/dhansak79/kosli-cli/pull/47) · [Coverage follow-up #49](https://github.com/dhansak79/kosli-cli/pull/49)

### Complex conditionals in the upstream sync

CodeScene calls a branch expression with several logical operators a **Complex Conditional**. When one expression combines several decisions, the reader has to work out how they interact and which checks can be skipped through short-circuiting. That matters the next time someone adds an exception or changes one rule. In the 465-PR study discussed below, Complex Conditional was associated with higher token use when agents applied review fixes across all three models tested, even after accounting for diff size. [CodeScene's guide to Code Health smells](https://community.codescene.com/en/help/articles/9204152-how-is-code-health-calculated) · [Study results on smells and fix cost](https://arxiv.org/html/2610.21914v1#S4.SS4)

The upstream login sync after the measured checkpoint introduced two examples. In `storedLoginRejected`, one `if` checked which credential was used, what kind of error came back, and what status it carried. We separated those decisions so the code shows which errors pass through and when the CLI reports an expired login. In `printableName`, we listed the reasons to reject a name as separate cases in one `switch`. In both cases the checks kept their original order and outcome. [Initial CodeScene findings](https://codescene.io/projects/88875/delta/results/8828179) · [Sync PR #71](https://github.com/dhansak79/kosli-cli/pull/71)

| File | Fork before sync (`1a4dcaf4`) | Incoming upstream (`85b55e34`) | Fork after sync (`a67be6a6`) |
| --- | ---: | ---: | ---: |
| `cmd/kosli/storedLogin.go` | 10.0 | 9.68 | 10.0 |
| `internal/login/device.go` | 9.09 | 8.81 | 9.09 |

The race-enabled login and CLI tests passed, CodeScene passed the updated change set, and CodeRabbit reported zero findings on the two cleanup edits. [CodeScene recheck](https://codescene.io/projects/88875/delta/results/8828245) · [PR verification](https://github.com/dhansak79/kosli-cli/pull/71)

Complex Conditional is one of the smells I see most often in agent edits. My hypothesis is that an agent asked to handle one more case can make a small, apparently safe patch by appending `&&` or `||` to the branch it has already found. If repeated, that approach could produce a branch that answers several different questions. In the upstream sync, the conditions arrived already combined. Testing my hypothesis would require tracking how conditions evolve across successive agent edits.

### Keeping the request client healthy through an upstream sync

The next sync tested whether the request-client split would still help when upstream added new behaviour. Kosli added per-request login token refresh and a retry after a stored credential is rejected. The changes conflicted in `requests.go`, which has different responsibilities in the two trees. We put token sourcing and renewal in `token_source.go`, kept response decoding in `response.go`, and wired the new behaviour through the existing client entry point. CodeScene scored upstream's `requests.go` at **7.49** and the fork's `requests.go`, `token_source.go`, and `response.go` at **10.0** each. The scores reflect the file boundaries of each implementation. [Original client split](https://github.com/dhansak79/kosli-cli/pull/32) · [Incoming commits](https://github.com/kosli-dev/cli/compare/85b55e34...897b3057)

The file-by-file check caught two declines in test infrastructure. Reusing the setup for long-running CLI tests brought `storedLogin_test.go` from **9.38 back to 10.0**. Separating the test server's response rendering from its routing brought `logintest/server.go` from **9.68 back to 10.0**. The new token-source tests also rose from 9.38 to 10.0 after we shared their setup and grouped two retry cases. Across the 14 changed or added Go files, every existing file retained its pre-sync score and all five new files scored 10.0. [Fork baseline](https://github.com/dhansak79/kosli-cli/tree/384a756a20c7af63144f1ab4d44737b3a4dc6aa7) · [Sync checkpoint](https://github.com/dhansak79/kosli-cli/tree/99aaafee4345c5b4f89bd797160c25866454a6da)

The change-set review also showed why I read the findings alongside the score. `internal/login/token.go` held at **9.68**. CodeScene cleared the Complex Method finding from `Token` and flagged the same cyclomatic complexity in the new `currentLogin` helper. The score held steady because the complex control flow moved with the responsibility.

CodeRabbit found a separate bug in the incoming token source. When renewal ended a login, the stored copy was removed and its in-memory copy was still available. We extended the offline test to check the next lookup. It failed before the cache fix and passed after it. We checked the other review questions against the request guards, header construction, and the shared token source used by the CLI. [Upstream sync PR #73](https://github.com/dhansak79/kosli-cli/pull/73)

### Edit footprint and parallel work

The fork's request-client split had already merged when upstream opened the two token refresh PRs. I compared the production Go changes in `internal/requests` from the previous upstream tip `85b55e34` to `897b3057`, and from the fork baseline `384a756a` to the conflict-resolution merge `a5000fcf`. This captures the edits that integrated the two features before the later test cleanup and CodeRabbit fix. [Original request-client split](https://github.com/dhansak79/kosli-cli/pull/32) · [Upstream changes](https://github.com/kosli-dev/cli/compare/85b55e34...897b3057) · [Fork integration merge](https://github.com/dhansak79/kosli-cli/commit/a5000fcfed09065070365a0239f7477a180fe6d9)

| Request-client measure | Upstream | Fork integration |
| --- | ---: | ---: |
| Production files changed or added | 1 | 3 |
| Lines added or removed in `requests.go` | 96 | 23 |
| Lines added or removed across production files in the package | 96 | 122 |
| Physical lines in the largest touched production file after the change | 762 | 120 |

On the fork, a reviewer can find token selection in its own file and look up the send and response paths separately. Following a request across those boundaries still requires reading several files, and the integration changed more lines across the package. Comparing implementation time would take the same feature brief, tests, and review criteria on both starting trees. I would record active editing time, the files inspected, and the review corrections for each implementation.

Upstream PRs #1490 and #1491 were open together for **2 hours and 25 minutes** and changed five of the same files. They were stacked. The second branch already contained the first PR's commits, then merged `main` after the first PR landed as a squash commit. Replaying that recorded merge's parents (`9bf64a2b` and `ef4d6ea0`) with Git 2.49's `merge-tree` reported conflicts in all five shared paths. The fork's earlier sync PR #71 was also open during the login work, with shared paths including `storedLogin.go` and `device.go`. Git merged those files automatically in the subsequent fork sync. Its one conflict was `requests.go`, where the fork had split up the upstream file. [Upstream PR #1490](https://github.com/kosli-dev/cli/pull/1490) · [Upstream PR #1491](https://github.com/kosli-dev/cli/pull/1491) · [Upstream branch merge](https://github.com/kosli-dev/cli/commit/a23294e4d9597c88e1ccfe10b4dd0948a00037d2) · [Earlier fork sync #71](https://github.com/dhansak79/kosli-cli/pull/71)

To isolate the effect of ancestry in the upstream replay, I created a temporary commit with the exact same tree as `ef4d6ea0` and included the original #1490 head `a9d63b78` as an extra parent. Merging it with the same #1491 parent produced **zero conflict paths**. The clean replay still differed from the recorded merge in `token.go` and `token_test.go`. The experiment shows how commit history alone can change the text conflicts Git reports, even when both input trees stay the same. A clean result still leaves behaviour to verify.

## The business case

Joel Spolsky's warning about rewrites was about the cost of starting over. A team can spend years keeping the old product available while recreating behaviour and bug fixes that users already rely on. In his account of our *Street Fighter III* work, Adam Tornhill asked how much that choice changes when agents make large-scale refactoring feasible. The Kosli CLI gave me a way to explore that question on a codebase that is still taking changes from upstream. [Joel Spolsky on rewrites](https://www.joelonsoftware.com/2000/04/06/things-you-should-never-do-part-i/) · [Adam Tornhill on evolutionary refactoring](https://adamtornhill.substack.com/p/evolutionary-refactoring-let-agents)

The fork merged all 39 PRs in this series within **14 hours, 12 minutes and 19 seconds**. Git records the first merge at 13:55:34 UTC on 9 December 2026 and the checkpoint merge at 04:07:53 UTC on 10 December. The first startup refactor commit was made at 16:19:04 UTC on 8 December, so the full recorded span from that commit to the checkpoint was **35 hours, 48 minutes and 49 seconds**. [First refactor commit](https://github.com/dhansak79/kosli-cli/commit/5aee1b4fb64ff15c26f370d8e2358334087f1417) · [First PR merge](https://github.com/dhansak79/kosli-cli/commit/439feaa36dc924265dcfc2b8de3c2468c912771e) · [Checkpoint merge](https://github.com/dhansak79/kosli-cli/commit/042022c90cfa1543c8f9f35e62e0b841f3a0ace0)

I ran Codex on my existing **£15-per-month ChatGPT subscription** and used **CodeRabbit's free open-source plan** on the public fork. I used my existing **CodeScene licence** for the analysis. CodeScene also offers a free Community Edition for open-source projects. On branches where I hit CodeRabbit's included CLI review limit, I documented the manual review and test results in the PR. [CodeRabbit for open source](https://www.coderabbit.ai/oss) · [CodeScene Community Edition](https://codescene.com/product/codescene-for-open-source) · [Example quota-limited PR](https://github.com/dhansak79/kosli-cli/pull/67)

We worked in reviewable PRs, checked existing behaviour as we went, and continued merging upstream changes. By the checkpoint, the local count of files below 9.0 had fallen from 79 to 49, and the fresh look at existing code had led to a security fix upstream. Those are benefits the work delivered while the broader 10.0 goal was still in progress. [Fork pull requests](https://github.com/dhansak79/kosli-cli/pulls?q=is%3Apr+is%3Amerged) · [Upstream security fix](https://github.com/kosli-dev/cli/pull/1484)

The most useful prioritisation question was how often a team expects to pay for the complexity again. A difficult file that changes repeatedly creates a recurring cost. In the Sonar integration, scan selection, task polling, and quality-gate reporting shared the same flow. Recent changes to branch and pull-request matching made that coupling relevant to future work. In the request client, growing confidence in upload and retry behaviour made the later production refactor easier to verify. [Sonar refactor](https://github.com/dhansak79/kosli-cli/pull/22) · [Request client coverage](https://github.com/dhansak79/kosli-cli/pull/31) · [Request client refactor](https://github.com/dhansak79/kosli-cli/pull/32)

Adam Tornhill and Markus Borg's *Code Red* study examined 39 proprietary production codebases and 30,737 files. It linked the low-quality group to 15 times as many defects as the high-quality group and reported 124% more time in development, on average, for resolving issues in low-quality code. CodeScene's benchmarking uses 9.1 as its top-5% hotspot benchmark. Its MCP business-case tool turns a proposed file-level uplift into projected changes in development time and defects, with a 90% confidence interval. [Code Red paper](https://arxiv.org/abs/2203.04374) · [CodeScene benchmarking](https://codescene.com/blog/benchmarking-code-health-refactoring-roi) · [MCP business-case methodology](https://codescene.io/docs/developer-tools/mcp/codescene-mcp-server.html#how-does-codescene-help-me-make-a-business-case-for-refactoring)

| Example | Starting score | Forecast at 9.1, less development time | Forecast at 9.1, fewer defects | Observed result |
| --- | ---: | ---: | ---: | --- |
| Sonar scan and gate code | 6.25 | 24.3–36.9% | 27.9–44.2% | Resulting implementation files at 10.0. [PR #22](https://github.com/dhansak79/kosli-cli/pull/22) |
| Request client | 7.98 | 13.8–22.2% | 23.5–30.7% | Resulting implementation files at 10.0. [PR #32](https://github.com/dhansak79/kosli-cli/pull/32) |
| Policy evaluation command | 7.85 | 15.0–23.8% | 24.5–32.4% | All four implementation files at 10.0. [PR #57](https://github.com/dhansak79/kosli-cli/pull/57) |
| Digest tests | 5.75 | 25.5–39.9% | 29.0–46.6% | All nine resulting test files at 10.0. [PR #67](https://github.com/dhansak79/kosli-cli/pull/67) |

The forecast column uses the model's 9.1 scenario and its 90% intervals. The observed column reports the score achieved. For a business decision, I would apply each forecast to historical work that actually touched the hotspot, account for overlaps between files, and deduct the effort of changing, testing, reviewing, and maintaining the result. For example, 100 hours of comparable future Sonar work would imply roughly 24–37 hours of potential capacity at the modelled target. For a test file, the relevant maintenance work is in the test suite. Kosli's delivery time, product defect rate, and cost savings remain outcomes to measure.

There is also a reason to expect value for later agent work. In *Code for Machines, Not Just Humans*, five medium-sized models had lower test-break rates when refactoring healthy code, with relative risk reductions around 15–30% on the study's 5,000 Python files. A separate 465-PR study associated each additional Code Health point with 3.5–6.1% fewer tokens in its agentic review-and-fix workflow after adjusting for PR footprint, language, and repository. Those study designs differ from this Go CLI and our CodeRabbit workflow. They motivate a measurement of review cost and test failures here. [Refactoring test-break study](https://arxiv.org/abs/2601.02200) · [Agentic review token study](https://arxiv.org/abs/2610.21914)

## The verification we gained

| Change | Evidence |
| --- | --- |
| Root startup | 126 offline cases and subcases exercising config, precedence, and the standalone token round-trip. [PR #1](https://github.com/dhansak79/kosli-cli/pull/1) |
| Request client | Offline package coverage rose from 84.1% to 95.6%. Upload and S3 error rendering went from zero coverage to 100% of statements in the focused run. [PR #31](https://github.com/dhansak79/kosli-cli/pull/31) |
| Kubernetes collection | A local HTTP fixture exercised the real client. Short-suite coverage rose from 52.8% to 92.2%. A later regression test also caught removal of the 49-request cap. [Coverage PR #49](https://github.com/dhansak79/kosli-cli/pull/49) · [Collection PR #64](https://github.com/dhansak79/kosli-cli/pull/64) |
| CLI entry point | Twelve comparisons of the built CLIs matched stdout, stderr, and exit codes, including build failure under dry-run and multi-host logging. [PR #62](https://github.com/dhansak79/kosli-cli/pull/62) |
| Artifact assertions | Targeted coverage rose from 45.9% to 89.5%. The new cases checked query parameters, output, and ordered failure messages on both revisions. [PR #65](https://github.com/dhansak79/kosli-cli/pull/65) |
| Digest and Git view | Respectively 214 and 56 cases passed with the race detector and matched the covered production blocks before and after. [Digest PR #67](https://github.com/dhansak79/kosli-cli/pull/67) · [Git view PR #68](https://github.com/dhansak79/kosli-cli/pull/68) |

Those comparisons are scoped to the tests recorded in each PR. Some suites depend on Docker, kind, cloud accounts, or a live Kosli server. Fork CI compiles all Go test packages, runs Go vet, and exercises selected offline suites with the race detector. The live integration suites retain their role in release verification. [Fork CI workflow](https://github.com/dhansak79/kosli-cli/blob/042022c90cfa1543c8f9f35e62e0b841f3a0ace0/.github/workflows/fork-ci.yml) · [Upstream test guidance](https://github.com/kosli-dev/cli/blob/9d81647445fa2aed2d9da1be5581ea023952e575/CONTRIBUTING.md)

## What the second review found

### An upstream security fix

Policy evaluation was one of the first areas we split. Reviewing the resulting policy-loading code surfaced a filesystem boundary vulnerability. The CLI could read beyond the directory selected for policy evaluation. We kept the security discussion on the coordinated disclosure track. Kosli merged a fix on 9 December 2026 that confines policy directory reads to the selected directory. The fork then merged that upstream commit and carried the fix into its reorganised loader. [Evaluation refactor #13](https://github.com/dhansak79/kosli-cli/pull/13) · [Upstream fix #1484](https://github.com/kosli-dev/cli/pull/1484) · [Fork sync #44](https://github.com/dhansak79/kosli-cli/pull/44) · [Kosli security policy](https://github.com/kosli-dev/cli/blob/9d81647445fa2aed2d9da1be5581ea023952e575/SECURITY.md)

Finding that vulnerability was one of the most valuable outcomes for me. The work started with a maintainability goal. Splitting the code gave us a reason to trace what the policy loader could read, and that second look turned into a security fix in the upstream project. That benefit came before the fork reached its Code Health target. [Evaluation refactor #13](https://github.com/dhansak79/kosli-cli/pull/13) · [Upstream fix #1484](https://github.com/kosli-dev/cli/pull/1484)

### Bugs, test gaps, and questions worth tracking

| Finding | What happened |
| --- | --- |
| Startup quiet-mode precedence | Startup could emit a warning before the effective logging options from the environment or config took effect. The fork incorporated the upstream correction and tested precedence across configuration sources. [Upstream #1472](https://github.com/kosli-dev/cli/pull/1472) · [Fork PR #1](https://github.com/dhansak79/kosli-cli/pull/1) |
| Registry credential help | The help and validation disagreed about whether the registry password was required. Kosli closed the report after updating the help text, and the fork synced the fix. [Upstream issue #1482](https://github.com/kosli-dev/cli/issues/1482) · [Upstream fix #1485](https://github.com/kosli-dev/cli/pull/1485) · [Fork sync #50](https://github.com/dhansak79/kosli-cli/pull/50) |
| Empty Kubernetes namespace | The existing empty-result test skipped the equality assertion. The fork added the assertion and covered the collection path in its offline suite. [Issue #48](https://github.com/dhansak79/kosli-cli/issues/48) · [PR #49](https://github.com/dhansak79/kosli-cli/pull/49) |
| Git fixture author | CodeRabbit spotted that fixture commits inherited the developer's Git identity. The refactor now pins a test identity and asserts it. The reviewer's separate question about reuse of a test directory was resolved by checking the suite's existing per-test setup. [PR #68](https://github.com/dhansak79/kosli-cli/pull/68) |
| Request client and Bitbucket semantics | The second pass raised pre-existing questions about multipart headers, error messages, and metadata in Bitbucket evidence. These are tracked with the expected contract to verify before changing behaviour. [Multipart boundary](https://github.com/dhansak79/kosli-cli/issues/34) · [HTTP error text](https://github.com/dhansak79/kosli-cli/issues/35) · [Bitbucket merge timestamp](https://github.com/dhansak79/kosli-cli/issues/60) · [Bitbucket approval state](https://github.com/dhansak79/kosli-cli/issues/61) |

By this checkpoint the fork tracker contained 29 issues, including follow-ups, test gaps, and a coordination item. The statuses in the table matter. A finding can turn into a confirmed bug, a test improvement, or a question whose answer is already in another file. Comparing the review with the base revision was the step that let us act on the useful findings without broadening a behaviour-preserving PR. [Fork issue tracker](https://github.com/dhansak79/kosli-cli/issues?q=is%3Aissue)

My working hypothesis is that CodeRabbit can follow some behaviours more readily when the logic and tests are easier to trace. A split can also leave a reviewer with more files to consult. The reviews in this case study show what another look uncovered. Measuring the effect of the healthier structure would require paired CodeRabbit reviews of the same behaviour before and after cleanup, with comparable review scope and an independent assessment of which findings were correct.

### Following the two review workflows over time

Keeping the fork in sync gives me a second question for this case study. When an upstream change goes through my development and review process, what does that pass catch, which guardrail catches it, and how much work does it take to verify? The comparison starts with the documented local workflow and public checks as of 10 December 2026. Upstream's public record covers its contribution guidance, PR activity, and CI runs.

| Stage | Kosli upstream | My fork |
| --- | --- | --- |
| Development and first checks | The contributor guide documents local integration-test targets, including a way to run one suite. Some tests need external credentials. [Contribution guide](https://github.com/kosli-dev/cli/blob/550de494a353be06c2ee6d45e61300ea34a3c64c/CONTRIBUTING.md) | I set the scope. Codex with GPT-6.2 Sol High traces callers, establishes a test baseline, edits on a branch, and runs targeted tests. CodeScene MCP guides hotspot selection and checks the staged or branch diff for Code Health regressions. [Local workflow](#how-the-work-ran) |
| Review of the change | GitHub Actions runs Claude's general review on ordinary PRs and a separate review for dependency-bot updates. Maintainers also review changes. [Claude review workflow](https://github.com/kosli-dev/cli/blob/550de494a353be06c2ee6d45e61300ea34a3c64c/.github/workflows/claude-pr-review.yml) · [Example approval](https://github.com/kosli-dev/cli/pull/1491) | CodeRabbit CLI reviews the committed diff. Codex checks its findings against the base, callers, and tests. I use that evidence to decide what to fix or report. The hosted CodeRabbit check can skip even when the CLI review runs. [Fork review with a confirmed finding](https://github.com/dhansak79/kosli-cli/pull/73) · [Fork review with zero findings](https://github.com/dhansak79/kosli-cli/pull/77) |
| Build, lint, and test | The Main workflow runs for pushes and eligible same-repository Dependabot PR events. For eligible changes, the test workflow runs golangci-lint, checks module tidiness, vets for Linux, macOS, and Windows, and runs the CI integration suite with access to external services. Some branch changes can skip these jobs by path. [Main workflow](https://github.com/kosli-dev/cli/blob/550de494a353be06c2ee6d45e61300ea34a3c64c/.github/workflows/main.yml) · [Test workflow](https://github.com/kosli-dev/cli/blob/550de494a353be06c2ee6d45e61300ea34a3c64c/.github/workflows/test.yml) | GitHub Actions compiles all Go tests, runs `go vet`, and runs selected offline suites and CLI regressions with the race detector. Hosted CodeScene reviews the submitted branch for Code Health changes. Both repositories run PR title validation and labelling. [Fork CI workflow](https://github.com/dhansak79/kosli-cli/blob/7c16f7979571a1a3a8b16ca9e5b0a9f68005f90d/.github/workflows/fork-ci.yml) · [Fork PR checks](https://github.com/dhansak79/kosli-cli/pull/77/checks) |
| Security, artifacts, and release | Snyk scans source and dependencies. The delivery pipeline builds Linux images for two architectures, then merges and attests the image and scans it with Amazon Inspector. Release and scheduled workflows add binary provenance and contract tests. [Test workflow](https://github.com/kosli-dev/cli/blob/550de494a353be06c2ee6d45e61300ea34a3c64c/.github/workflows/test.yml) · [Docker workflow](https://github.com/kosli-dev/cli/blob/550de494a353be06c2ee6d45e61300ea34a3c64c/.github/workflows/docker.yml) · [Release workflow](https://github.com/kosli-dev/cli/blob/550de494a353be06c2ee6d45e61300ea34a3c64c/.github/workflows/release.yml) · [Daily workflow](https://github.com/kosli-dev/cli/blob/550de494a353be06c2ee6d45e61300ea34a3c64c/.github/workflows/daily-cli-tests.yml) | The fork PR workflow in this study covers source changes and offline verification. For integration, security scans, and release evidence, I record the upstream jobs that actually ran for the incoming revision. [Upstream feature run](https://github.com/kosli-dev/cli/actions/runs/48544509642) · [Fork sync checks](https://github.com/dhansak79/kosli-cli/pull/73/checks) |

The login-cache bug gives me a first comparison. On upstream PR #1491, Claude's general review, lint, tests, Snyk source and dependency scans, and a maintainer approval all completed before merge. Claude's visible follow-up said it found no earlier Claude findings and reviewed the changes since the prior head. Docker attestation and Inspector scanning completed after merge. The cache bug was still in the merged revision. CodeRabbit raised it when we reviewed the incoming changes on the fork. Codex verified it on a clean copy of upstream with a regression test, then we reported it with the fix. [Upstream PR #1491](https://github.com/kosli-dev/cli/pull/1491) · [Claude follow-up](https://github.com/kosli-dev/cli/pull/1491#issuecomment-7581988526) · [Upstream CI run](https://github.com/kosli-dev/cli/actions/runs/48544509642) · [Fork review and fix](https://github.com/dhansak79/kosli-cli/pull/73) · [Upstream issue #1499](https://github.com/kosli-dev/cli/issues/1499)

Kosli merged its fix on 10 December 2026 and closed the report. Upstream clears the in-memory login on any renewal error, while the fork's initial patch cleared it when renewal ended the login. Both patches touched the same branch in `Source.Renew`, which caused a merge conflict when we synced. The fork adopted upstream's implementation and kept its regression test covering the stored login and the next call to `Token`. [Upstream fix #1500](https://github.com/kosli-dev/cli/pull/1500) · [Fork fix #73](https://github.com/dhansak79/kosli-cli/pull/73)

The feature crossed the request client, where `requests.go` scored **7.49 upstream** and **10.0 on the fork**. The defect itself was in `internal/login/token.go`, whose contents were identical on both trees before the fix and scored **9.68**. In this instance the clearest result is that a second review found a defect that had passed an earlier workflow. The reviewer, timing, and surrounding code also differed between the two reviews. [Upstream revision](https://github.com/kosli-dev/cli/tree/897b305755d7721e6fdb60fb149f95f493bd8ad1) · [Fork revision before the fix](https://github.com/dhansak79/kosli-cli/tree/99aaafee4345c5b4f89bd797160c25866454a6da)

I want to keep a record of every upstream change we sync, including the ones with zero findings and the ones where a check skips or fails to run. For each change I would pin the revisions, record the affected files' Code Health and the checks that ran before merge, after merge, and during the fork sync. For each finding I would record which guardrail surfaced it first, whether we could confirm it, what verification took, and where any fix landed. That would let us compare confirmed findings per reviewed change, time spent verifying them, and the gaps each workflow catches. Upstream PR #1500 and fork PR #77 reviewed a known fix. They provide a useful record of a sync with zero CodeRabbit findings and a different review scope from the feature that introduced the bug. [Upstream fix #1500](https://github.com/kosli-dev/cli/pull/1500) · [Fork sync #77](https://github.com/dhansak79/kosli-cli/pull/77)

This is a comparison of two workflows in use. The fork sees an additional pass at a later point, so the results measure what that pass contributes in practice.

#### Rewind and replay after the observation period

After a few weeks of tracking upstream changes, I want to freeze the set and replay every change in it. During the observation period, I'll save each PR's original base and head revisions, its diff, the upstream CI and review record, and the fork revision from before any fixes. I'll keep confirmed findings and their regression tests for scoring after the replay. The set will include changes with zero findings as well as changes that turned up bugs.

1. **Add CodeRabbit to the original upstream change.** Review the original base and head in a fresh session. This asks which of the bugs we found on the fork CodeRabbit would flag in the original upstream diff, with the code and context available at the time.
2. **Run CodeScene and CodeRabbit on the same upstream change.** Keep the code and CodeRabbit settings fixed. Record which maintainability risks CodeScene flags, which findings CodeRabbit surfaces, and whether CodeScene's guidance leads to any additional confirmed findings during follow-up. Attribute each finding to the step that first surfaced it.
3. **Test the effect of healthier code where we can make a fair pair.** Review the same behaviour on the original and healthier layouts using the same CodeRabbit settings, comparable diff scope, and fresh sessions. Check that the known bug is present in both versions before reviewing. This asks whether CodeRabbit flags the same bug more reliably when the surrounding code is easier to follow.

I'll record tool versions, settings, and review scope, and keep later fixes, existing findings, and regression tests out of the review context. Once the outputs are saved, I'll check each finding against the code and tests, count which known bugs each pass rediscovers, and record newly confirmed findings, false positives, and time spent verifying them. Repeating a sample will show how much the review varies between runs. The replay estimates what those guardrails could add to the original changes under the replay conditions. The historical CI and review record shows what happened at the time.

## What remains

The local scan leaves **49 files below 9.0** and **142 from 9.0 to below 10.0**. The remaining work calls for another pass through active hotspots and batches of related near-10 changes that can be reviewed together. The next checkpoint should capture a new pair of Git revisions, CodeScene CLI version and rules, the file inventory, and a handful of unchanged verification commands.

To turn this into a delivery study, I would also record the human review time, agent usage, CI time, and conflict-resolution cost for each PR. We could then compare future comparable changes on the two trees, including elapsed development time, regressions found in review or after merge, and review findings per unit of effort. That would give the CodeScene forecasts a project-specific test.

## Pull request record

| PR | Change |
| --- | --- |
| 1 | Split root startup, restored rationale comments, and verified configuration precedence and token handling. [PR #1](https://github.com/dhansak79/kosli-cli/pull/1) |
| 2 | Split CLI utilities and tests into focused areas. The original production file scored 4.08. [PR #2](https://github.com/dhansak79/kosli-cli/pull/2) |
| 3 | Separated command execution and golden-output test support. [PR #3](https://github.com/dhansak79/kosli-cli/pull/3) |
| 9 | Split the AWS test suite by service and added the fork's CodeScene badges. [PR #9](https://github.com/dhansak79/kosli-cli/pull/9) |
| 10 | Separated ECS discovery from task scanning. [PR #10](https://github.com/dhansak79/kosli-cli/pull/10) |
| 11 | Separated Lambda discovery and snapshot metadata. [PR #11](https://github.com/dhansak79/kosli-cli/pull/11) |
| 12 | Separated S3 snapshot and fingerprinting concerns, completing the staged `aws.go` uplift to 10.0. [PR #12](https://github.com/dhansak79/kosli-cli/pull/12) |
| 13 | Split policy evaluation, including input, bundles, and output responsibilities. [PR #13](https://github.com/dhansak79/kosli-cli/pull/13) |
| 18 | Split GitHub pull request evidence collection by responsibility. [PR #18](https://github.com/dhansak79/kosli-cli/pull/18) |
| 22 | Split Sonar scan lookup, task polling, and quality gates. [PR #22](https://github.com/dhansak79/kosli-cli/pull/22) |
| 23 | Synced upstream `main` into the fork. [PR #23](https://github.com/dhansak79/kosli-cli/pull/23) |
| 24 | Separated Azure App Service discovery and fingerprinting. [PR #24](https://github.com/dhansak79/kosli-cli/pull/24) |
| 30 | Split the HTTP tests and established a fully offline package suite. [PR #30](https://github.com/dhansak79/kosli-cli/pull/30) |
| 31 | Added upload, multipart, and response failure coverage. [PR #31](https://github.com/dhansak79/kosli-cli/pull/31) |
| 32 | Split HTTP client responsibilities against the expanded coverage. [PR #32](https://github.com/dhansak79/kosli-cli/pull/32) |
| 39 | Refactored shared attestation payload and repository metadata preparation. [PR #39](https://github.com/dhansak79/kosli-cli/pull/39) |
| 41 | Replaced the CLI test fixture bucket with files named for the resources they set up. [PR #41](https://github.com/dhansak79/kosli-cli/pull/41) |
| 43 | Separated filesystem and image fingerprinting in the digest package. [PR #43](https://github.com/dhansak79/kosli-cli/pull/43) |
| 44 | Synced the upstream policy-directory fix. [PR #44](https://github.com/dhansak79/kosli-cli/pull/44) |
| 45 | Separated Jira validation, issue search, and result handling. [PR #45](https://github.com/dhansak79/kosli-cli/pull/45) |
| 47 | Split Kubernetes tests by responsibility. [PR #47](https://github.com/dhansak79/kosli-cli/pull/47) |
| 49 | Added offline Kubernetes API collection and error coverage. [PR #49](https://github.com/dhansak79/kosli-cli/pull/49) |
| 50 | Synced the upstream registry help fix. [PR #50](https://github.com/dhansak79/kosli-cli/pull/50) |
| 51 | Separated artifact attestation preparation and delivery. [PR #51](https://github.com/dhansak79/kosli-cli/pull/51) |
| 52 | Grouped small refactors in repository listing, Azure App flags, and trail evaluation. [PR #52](https://github.com/dhansak79/kosli-cli/pull/52) |
| 53 | Split Sonar attestation suites and scan fixtures. [PR #53](https://github.com/dhansak79/kosli-cli/pull/53) |
| 54 | Added the fork's credential-free Go build, vet, and test workflow. [PR #54](https://github.com/dhansak79/kosli-cli/pull/54) |
| 55 | Split the Mintlify formatter tests, preserving the same 78 cases and 93.1% coverage. [PR #55](https://github.com/dhansak79/kosli-cli/pull/55) |
| 56 | Grouped Cloud Run, JUnit, and trail reporting cleanups. [PR #56](https://github.com/dhansak79/kosli-cli/pull/56) |
| 57 | Separated policy evaluation requests, decision setup, and output. [PR #57](https://github.com/dhansak79/kosli-cli/pull/57) |
| 58 | Split policy evaluation tests and verified the same 116 cases and covered blocks. [PR #58](https://github.com/dhansak79/kosli-cli/pull/58) |
| 59 | Separated Bitbucket pull request evidence and commit paging. [PR #59](https://github.com/dhansak79/kosli-cli/pull/59) |
| 62 | Separated CLI execution, routing, and error reporting and added subprocess checks. [PR #62](https://github.com/dhansak79/kosli-cli/pull/62) |
| 63 | Split server-side evaluation tests and gave their shared HTTP fixtures a named home. [PR #63](https://github.com/dhansak79/kosli-cli/pull/63) |
| 64 | Separated Kubernetes collection and snapshot conversion and pinned the concurrency cap with a test. [PR #64](https://github.com/dhansak79/kosli-cli/pull/64) |
| 65 | Separated artifact assertion requests, table rendering, and failure messages. [PR #65](https://github.com/dhansak79/kosli-cli/pull/65) |
| 66 | Split Jira attestation tests and preserved the order and expectations of the 40 integration cases. [PR #66](https://github.com/dhansak79/kosli-cli/pull/66) |
| 67 | Split digest tests and simplified their fixtures while preserving the expected hashes. [PR #67](https://github.com/dhansak79/kosli-cli/pull/67) |
| 68 | Split Git view tests and fixed the fixture's reliance on a machine-specific Git identity. [PR #68](https://github.com/dhansak79/kosli-cli/pull/68) |
