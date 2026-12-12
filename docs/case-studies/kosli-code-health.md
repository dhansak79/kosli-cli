# Refactoring the Kosli CLI toward Code Health 10.0

*Working draft by Daniel Webb, 10 December 2026*

I wanted to test whether a coding agent could refactor a codebase to a measurable maintainability target, with a separate reviewer checking its changes. I used the Kosli CLI, an actively maintained, open-source Go CLI used in enterprise delivery workflows. I worked on a fork so we could share the changes, verification results, and issues with the Kosli team.

Markus Borg and I had already worked on the *Street Fighter III: 3rd Strike* refactoring case study. That project reached Code Health 10.0 and used replay traces to compare behaviour frame by frame. For the Kosli CLI, verification covered command output, exit codes, request payloads, generated evidence, and service integrations. Some of those services may be unavailable locally. We also continued to merge upstream changes during the refactor. [Street Fighter III case study](https://codescene.com/blog/case-study-refactoring-at-scale-with-agents) · [Kosli CLI upstream](https://github.com/kosli-dev/cli)

The goal is **10.0 for every scorable file in the study scope**. At this checkpoint, **505 files scored 10.0 and 191 scored below the target**. We merged 39 PRs on the fork, including upstream merges, test improvements, and CI changes. We also found a security vulnerability that Kosli fixed upstream and several behaviour or test coverage issues that we could track separately from the refactors. [Fork pull requests](https://github.com/dhansak79/kosli-cli/pulls?q=is%3Apr+is%3Amerged) · [CodeScene fork project](https://codescene.io/projects/88875)

## What changed in the fork

I compared fork commit `042022c9`, after PR #68, with its upstream merge base, `9d816474`. The local inventory includes tracked Go and Python files, including tests. I counted files that CodeScene CLI 1.0.41 assigned a numeric score. The upstream tree has about 105,000 physical lines of Go, including comments, blank lines, and tests. [Pinned upstream tree](https://github.com/kosli-dev/cli/tree/9d81647445fa2aed2d9da1be5581ea023952e575) · [Pinned fork tree](https://github.com/dhansak79/kosli-cli/tree/042022c90cfa1543c8f9f35e62e0b841f3a0ace0)

| Local file-level measure | Upstream at `9d816474` | Fork at `042022c9` |
| --- | ---: | ---: |
| Scored Go and Python files | 507 | 696 |
| Below 9.0 | 79 | 49 |
| 9.0 to below 10.0 | 152 | 142 |
| Exactly 10.0 | 276 | 505 |
| Share at 10.0 | 54% | 73% |

Splitting files changes the total file count. Of the **503 paths scored in both trees**, 38 improved, 465 kept the same score, and zero declined. Among those paths, the number below 9.0 fell from 75 to 49, and thirty-six reached 10.0. These counts come from the local analysis. The hosted badges report separate CodeScene average and hotspot metrics. [Fork badges and their scope](https://github.com/dhansak79/kosli-cli/pull/9) · [CodeScene hotspot guide](https://codescene.io/docs/guides/technical/hotspots.html)

To reproduce the inventory, list the tracked `.go` and `.py` paths at each pinned revision, run `cs review --output-format json "<revision>:./<path>"` with the same rules, and count the numeric scores. I reused scores from the earlier scan only when both the path and Git blob were identical. Five upstream files and six fork files in scope had no numeric score. [CodeScene CLI documentation](https://codescene.io/docs/cli/index.html)

### Hosted CodeScene comparison

I configured a hosted CodeScene project on a pinned upstream branch as the baseline for the fork. In the 10 December 2026 snapshots, **Hotspot Code Health increased from 6.8 to 10.0** and **System Code Health increased from 8.75 to 9.52**. The dashboard identified seven priority files for refactoring on the baseline and zero on the fork. [Hosted upstream baseline](https://codescene.io/projects/88941) · [Hosted fork project](https://codescene.io/projects/88875)

**Hotspot Code Health measures maintainability in frequently changed files.** CodeScene uses Git history to identify these files and weights their Code Health scores by lines of code. Complex code in a hotspot increases the time developers spend tracing control flow, understanding test fixtures, and checking assumptions on each change. The original Kubernetes test file scored 6.27 and had 12 non-merge revisions in the previous year. After the split, namespace filtering and pod collection have dedicated tests that are easier to locate. [CodeScene hotspot guide](https://codescene.io/docs/guides/technical/hotspots.html#what-is-a-hotspot) · [Code Health metric definitions](https://codescene.io/docs/guides/technical/code-health.html#the-code-health-profile-and-main-kpis) · [Kubernetes test refactor](https://github.com/dhansak79/kosli-cli/pull/47)

The **10.0** hotspot score applies to the fork at that checkpoint. The set of hotspots can change as contributors work on different files, so I track the metric when merging new upstream changes. The file-level inventory measures the full target and still lists 191 fork files below 10.0.

| Hosted CodeScene measure | Upstream baseline | Refactored fork |
| --- | ---: | ---: |
| Analysis time on 10 December 2026 (GMT) | 03:40 | 04:32 |
| Hotspot Code Health | 6.8 | 10.0 |
| Average Code Health on the dashboard | 8.7 | 9.5 |
| Code Health in the System map | 8.75 | 9.52 |
| Priority files to refactor | 7 | 0 |
| Files shown in the System map | 516 | 706 |
| Lines of code reported by CodeScene | 89,507 | 92,800 |

The hosted dashboards include Go, Python, and JavaScript. Decline alerts report historical trends in each project, with **59 alerts on the upstream baseline and 39 on the fork**. The local result of zero declines applies to the 503 Go and Python paths scored at both pinned revisions. [CodeScene on decline alerts](https://codescene.io/docs/guides/technical/code-health.html#alerts-codescene-auto-detects-files-that-decline-in-code-health)

Select a screenshot to see it at full size.

| CodeScene view | Upstream baseline | Refactored fork |
| --- | --- | --- |
| Project dashboard | [![Upstream dashboard showing Hotspot Code Health 6.8 and seven priority files](kosli-code-health-assets/2026-12-10-upstream-dashboard.png)](kosli-code-health-assets/2026-12-10-upstream-dashboard.png) | [![Fork dashboard showing Hotspot Code Health 10.0 and zero priority files](kosli-code-health-assets/2026-12-10-fork-dashboard.png)](kosli-code-health-assets/2026-12-10-fork-dashboard.png) |
| System map | [![Upstream System map showing Code Health 8.75 across 516 displayed files](kosli-code-health-assets/2026-12-10-upstream-system-map.png)](kosli-code-health-assets/2026-12-10-upstream-system-map.png) | [![Fork System map showing Code Health 9.52 across 706 displayed files](kosli-code-health-assets/2026-12-10-fork-system-map.png)](kosli-code-health-assets/2026-12-10-fork-system-map.png) |

## How the work ran

I used Codex with **GPT-6.2 Sol, High reasoning** to edit and verify changes, CodeScene MCP to prioritise files and measure Code Health, and CodeRabbit to review committed diffs. I set priorities, documented behaviour changes, and decided which issues to track on the fork, raise upstream, or report privately.

I always use **CodeScene and CodeRabbit together** for this work. CodeScene measures maintainability and identifies the findings that affect the score. CodeRabbit reviews the diff in context for issues such as unhandled cases and tests with ineffective assertions. Both tools can flag maintainability issues. I use CodeScene to guide the refactor and use CodeRabbit findings and test results to verify it. [CodeScene MCP documentation](https://codescene.io/docs/developer-tools/mcp/codescene-mcp-server.html) · [CodeRabbit CLI documentation](https://docs.coderabbit.ai/cli#review-local-changes)

1. **Prioritise hotspots.** Start with CodeScene hotspot data and review findings. Inspect Git history and callers. When the project hotspot endpoint returned no results, we combined local file scores with recent change counts. We prioritised frequently changed files with low scores.
2. **Verify baseline behaviour.** Run the smallest relevant test suite on the base revision and record its scope. If an external dependency prevents verification, add a focused test for the existing behaviour or compare the code paths that can run with local fixtures. Keep shared types, error contracts, comments that explain past decisions, and command entry points clear.
3. **Refactor on a branch.** Separate responsibilities and name the resulting files and functions by purpose. We split the AWS work into separate ECS, Lambda, and S3 PRs and verified each one. We grouped small related changes when the same tests covered them. [ECS](https://github.com/dhansak79/kosli-cli/pull/10) · [Lambda](https://github.com/dhansak79/kosli-cli/pull/11) · [S3](https://github.com/dhansak79/kosli-cli/pull/12) · [Small grouped changes](https://github.com/dhansak79/kosli-cli/pull/56)
4. **Check Code Health and behaviour separately.** Use `code_health_review` for individual files, `pre_commit_code_health_safeguard` for staged changes, and `analyze_change_set` for the branch diff. If the safeguard reports a lower score, Codex can revise the change and rerun the check before committing. Rerun the relevant tests. On some branches we compared every covered source block. For the CLI entry point, we also compared stdout, stderr, and exit codes directly. [CodeScene MCP tools](https://github.com/codescene-oss/codehealth-mcp/blob/main/docs/tools.md) · [CLI execution PR](https://github.com/dhansak79/kosli-cli/pull/62)
5. **Review the committed diff and verify each finding.** Run `coderabbit review --agent --fresh --committed --base-commit <base-sha>`. Check each finding against the base revision and the callers. Fix confirmed regressions on the branch. Track pre-existing issues that require behaviour changes separately. When the CLI quota prevented a review, we recorded the manual review and available test results in the PR. We used `coderabbit usage` to check when the next included review was available. [CodeRabbit CLI](https://docs.coderabbit.ai/cli)
6. **Record verification and merge.** Record the business case, the reason for each split, and the tests that ran in the PR and commit bodies. Hosted CodeScene checks and fork CI verify the submitted branch. Merge upstream changes while preserving upstream commit history. [Fork CI](https://github.com/dhansak79/kosli-cli/pull/54) · [Example upstream sync](https://github.com/dhansak79/kosli-cli/pull/50)

For the first startup refactor, the maintainer asked why the work should happen then, why we chose the new function boundaries, which tests ran without a local Kosli server, and what CodeScene flagged. I added that reasoning to the commit bodies. We also restored comments about past failures, moved the token round-trip to a standalone test, and made the configuration side effect explicit. [Startup refactor and verification](https://github.com/dhansak79/kosli-cli/pull/1)

CodeScene scored the original Kubernetes test file **6.27** and flagged low cohesion and complex test methods. We split the suite by responsibility, and all nine resulting files scored **10.0**. The same 33 short-suite cases passed before and after the split, with statement coverage of 52.8% in both runs. CodeRabbit found a missing assertion in the existing empty-namespace test. A separate PR added the assertion and tested the collection path with a local HTTP fixture, raising short-suite coverage to 92.2%. [Kubernetes test split #47](https://github.com/dhansak79/kosli-cli/pull/47) · [Coverage follow-up #49](https://github.com/dhansak79/kosli-cli/pull/49)

### Complex conditionals in the upstream sync

CodeScene flags a conditional expression with several logical operators as a **Complex Conditional**. An expression that combines several decisions makes it harder to identify dependencies and short-circuit paths when adding an exception or changing a rule. In the 465-PR study discussed below, Complex Conditional was associated with higher token use when agents applied review fixes across all three models tested, after accounting for diff size. [CodeScene's guide to Code Health smells](https://community.codescene.com/en/help/articles/9204152-how-is-code-health-calculated) · [Study results on smells and fix cost](https://arxiv.org/html/2610.21914v1#S4.SS4)

The upstream login changes after the measured checkpoint added two examples. In `storedLoginRejected`, a single `if` checked the credential type, error type, and status code. We separated those checks to show when the original error is returned and when the CLI reports an expired login. In `printableName`, we put each rejection condition in a separate `switch` case. Both changes preserved check order and behaviour. [Initial CodeScene findings](https://codescene.io/projects/88875/delta/results/8828179) · [Sync PR #71](https://github.com/dhansak79/kosli-cli/pull/71)

| File | Fork before sync (`1a4dcaf4`) | Incoming upstream (`85b55e34`) | Fork after sync (`a67be6a6`) |
| --- | ---: | ---: | ---: |
| `cmd/kosli/storedLogin.go` | 10.0 | 9.68 | 10.0 |
| `internal/login/device.go` | 9.09 | 8.81 | 9.09 |

The login and CLI tests passed with the race detector enabled. The updated change set passed CodeScene, and CodeRabbit reported zero findings on the two edits. [CodeScene recheck](https://codescene.io/projects/88875/delta/results/8828245) · [PR verification](https://github.com/dhansak79/kosli-cli/pull/71)

Complex Conditional is one of the findings I see most often in agent edits. My hypothesis is that agents add a case by appending `&&` or `||` to an existing conditional because the edit is small and appears low risk. Repeated edits can combine several decisions in one expression. The upstream expressions were already combined when we merged them. Testing the hypothesis would require tracking the expressions across successive agent edits.

### Request client Code Health during an upstream sync

The next sync tested whether the request-client split helped integrate an upstream feature. Kosli added per-request login token refresh and a retry when a request using a stored credential is rejected. Git reported a conflict in `requests.go`, which has different responsibilities in the two trees. We put token sourcing and renewal in `token_source.go`, kept response decoding in `response.go`, and integrated the feature through the existing client entry point. CodeScene scored upstream's `requests.go` at **7.49** and the fork's `requests.go`, `token_source.go`, and `response.go` at **10.0** each. The scores reflect the file boundaries in each implementation. [Original client split](https://github.com/dhansak79/kosli-cli/pull/32) · [Incoming commits](https://github.com/kosli-dev/cli/compare/85b55e34...897b3057)

The file-level analysis found two Code Health declines in test code. Reusing the setup for long-running CLI tests restored `storedLogin_test.go` from **9.38 to 10.0**. Separating the test server's response rendering from its routing restored `logintest/server.go` from **9.68 to 10.0**. The new token-source tests also increased from 9.38 to 10.0 after we shared their setup and grouped two retry cases. Of the 14 changed or added Go files, every existing file ended the sync at its pre-sync score, and all five new files scored 10.0. [Fork baseline](https://github.com/dhansak79/kosli-cli/tree/384a756a20c7af63144f1ab4d44737b3a4dc6aa7) · [Sync checkpoint](https://github.com/dhansak79/kosli-cli/tree/99aaafee4345c5b4f89bd797160c25866454a6da)

`internal/login/token.go` scored **9.68** before and after the change. CodeScene removed the Complex Method finding from `Token` and reported the same cyclomatic complexity in the new `currentLogin` helper. The control flow moved to the helper and the file score stayed the same.

CodeRabbit found a separate bug in the incoming token source. When renewal ended a login, the stored login was removed and the in-memory copy remained available. We extended the offline test to check the next token lookup. The test failed before the cache fix and passed after it. We checked the other findings against the request guards, header construction, and the shared CLI token source. [Upstream sync PR #73](https://github.com/dhansak79/kosli-cli/pull/73)

### Diff size and concurrent changes

The fork's request-client split had merged before upstream opened the two token refresh PRs. I compared production Go diffs in `internal/requests` from upstream `85b55e34` to `897b3057` and from the fork baseline `384a756a` to the conflict-resolution merge `a5000fcf`. The ranges cover the integration of both features before the test cleanup and CodeRabbit fix. [Original request-client split](https://github.com/dhansak79/kosli-cli/pull/32) · [Upstream changes](https://github.com/kosli-dev/cli/compare/85b55e34...897b3057) · [Fork integration merge](https://github.com/dhansak79/kosli-cli/commit/a5000fcfed09065070365a0239f7477a180fe6d9)

| Request-client measure | Upstream | Fork integration |
| --- | ---: | ---: |
| Production files changed or added | 1 | 3 |
| Lines added or removed in `requests.go` | 96 | 23 |
| Lines added or removed across production files in the package | 96 | 122 |
| Physical lines in the largest touched production file after the change | 762 | 120 |

On the fork, a reviewer can inspect token selection, request sending, and response handling in separate files. Tracing a full request requires reading several files, and the integration changed more lines across the package. To compare implementation time, I would use the same feature requirements, tests, and review criteria on both base revisions. I would record active editing time, files inspected, and changes requested in review for each implementation.

Upstream PRs #1490 and #1491 were open at the same time for **2 hours and 25 minutes** and changed five of the same files. The PRs were stacked. The second branch already contained the first PR's commits, then merged `main` after the first PR was squash-merged. Replaying the recorded merge's parents (`9bf64a2b` and `ef4d6ea0`) with Git 2.49's `merge-tree` reported conflicts in all five shared paths. Fork sync PR #71 was also open during the login work and shared paths including `storedLogin.go` and `device.go`. Git merged those files automatically in the next fork sync. The only conflict was `requests.go`, which the fork had split. [Upstream PR #1490](https://github.com/kosli-dev/cli/pull/1490) · [Upstream PR #1491](https://github.com/kosli-dev/cli/pull/1491) · [Upstream branch merge](https://github.com/kosli-dev/cli/commit/a23294e4d9597c88e1ccfe10b4dd0948a00037d2) · [Earlier fork sync #71](https://github.com/dhansak79/kosli-cli/pull/71)

To isolate the effect of commit ancestry in the upstream replay, I created a temporary commit with the same tree as `ef4d6ea0` and added the original #1490 head `a9d63b78` as a parent. Merging it with the same #1491 parent produced **zero conflict paths**. The result differed from the recorded merge in `token.go` and `token_test.go`. Changing the commit ancestry changed the conflicts Git reported while both input trees stayed the same. The result still required behavioural verification.

## The business case

Joel Spolsky warned that rewrites can require years of maintaining the existing product while recreating behaviour and bug fixes that users rely on. In his account of our *Street Fighter III* work, Adam Tornhill asked how much that decision changes when agents make large-scale refactoring feasible. I used the Kosli CLI to examine that question on a codebase that still receives upstream changes. [Joel Spolsky on rewrites](https://www.joelonsoftware.com/2000/04/06/things-you-should-never-do-part-i/) · [Adam Tornhill on evolutionary refactoring](https://adamtornhill.substack.com/p/evolutionary-refactoring-let-agents)

The fork merged all 39 PRs in this series over **14 hours, 12 minutes and 19 seconds**. Git records the first merge at 13:55:34 UTC on 9 December 2026 and the checkpoint merge at 04:07:53 UTC on 10 December. The first startup refactor commit was made at 16:19:04 UTC on 8 December. The elapsed time from that commit to the checkpoint was **35 hours, 48 minutes and 49 seconds**. [First refactor commit](https://github.com/dhansak79/kosli-cli/commit/5aee1b4fb64ff15c26f370d8e2358334087f1417) · [First PR merge](https://github.com/dhansak79/kosli-cli/commit/439feaa36dc924265dcfc2b8de3c2468c912771e) · [Checkpoint merge](https://github.com/dhansak79/kosli-cli/commit/042022c90cfa1543c8f9f35e62e0b841f3a0ace0)

I used Codex with my existing **£15-per-month ChatGPT subscription**, **CodeRabbit's free open-source plan** on the public fork, and my existing **CodeScene licence**. CodeScene also offers a free Community Edition for open-source projects. When I reached CodeRabbit's included CLI review limit, I recorded the manual review and test results in the PR. [CodeRabbit for open source](https://www.coderabbit.ai/oss) · [CodeScene Community Edition](https://codescene.com/product/codescene-for-open-source) · [Example quota-limited PR](https://github.com/dhansak79/kosli-cli/pull/67)

We kept PRs small enough to review, verified existing behaviour during the refactor, and continued merging upstream changes. Before reaching the overall 10.0 target, the local count of files below 9.0 fell from 79 to 49, and reviewing existing code led to an upstream security fix. [Fork pull requests](https://github.com/dhansak79/kosli-cli/pulls?q=is%3Apr+is%3Amerged) · [Upstream security fix](https://github.com/kosli-dev/cli/pull/1484)

We prioritised complex files that were likely to change again because each edit requires time to understand the code. In the Sonar integration, scan selection, task polling, and quality-gate reporting shared one control flow. Recent changes to branch and pull-request matching made that coupling relevant to future work. In the request client, better coverage of uploads and retries made the subsequent production refactor easier to verify. [Sonar refactor](https://github.com/dhansak79/kosli-cli/pull/22) · [Request client coverage](https://github.com/dhansak79/kosli-cli/pull/31) · [Request client refactor](https://github.com/dhansak79/kosli-cli/pull/32)

Adam Tornhill and Markus Borg's *Code Red* study examined 39 proprietary production codebases and 30,737 files. It associated low-quality code with 15 times as many defects as high-quality code. Resolving issues in low-quality code took 124% more development time on average. CodeScene uses 9.1 as its top-5% hotspot benchmark. Its MCP business-case tool estimates the effect of a proposed file-level Code Health improvement on development time and defects, with a 90% confidence interval. [Code Red paper](https://arxiv.org/abs/2203.04374) · [CodeScene benchmarking](https://codescene.com/blog/benchmarking-code-health-refactoring-roi) · [MCP business-case methodology](https://codescene.io/docs/developer-tools/mcp/codescene-mcp-server.html#how-does-codescene-help-me-make-a-business-case-for-refactoring)

| Example | Starting score | Forecast at 9.1, less development time | Forecast at 9.1, fewer defects | Observed result |
| --- | ---: | ---: | ---: | --- |
| Sonar scan and gate code | 6.25 | 24.3–36.9% | 27.9–44.2% | Resulting implementation files at 10.0. [PR #22](https://github.com/dhansak79/kosli-cli/pull/22) |
| Request client | 7.98 | 13.8–22.2% | 23.5–30.7% | Resulting implementation files at 10.0. [PR #32](https://github.com/dhansak79/kosli-cli/pull/32) |
| Policy evaluation command | 7.85 | 15.0–23.8% | 24.5–32.4% | All four implementation files at 10.0. [PR #57](https://github.com/dhansak79/kosli-cli/pull/57) |
| Digest tests | 5.75 | 25.5–39.9% | 29.0–46.6% | All nine resulting test files at 10.0. [PR #67](https://github.com/dhansak79/kosli-cli/pull/67) |

The forecast columns report the model's 9.1 scenario and 90% intervals. The observed column reports the Code Health score achieved. To estimate return on investment, I would apply the forecast to historical work on the hotspot, account for work that spans multiple files, and subtract the effort to refactor, test, review, and maintain the code. For example, 100 hours of comparable future Sonar work would imply a potential time saving of about 24–37 hours at the modelled target. For a test file, the relevant workload is test suite maintenance. Kosli's delivery time, product defect rate, and cost savings remain to be measured.

In *Code for Machines, Not Just Humans*, five medium-sized models introduced test failures less often when refactoring healthy code, with relative risk reductions of about 15–30% across 5,000 Python files. A separate 465-PR study associated each additional Code Health point with 3.5–6.1% fewer tokens in its agentic review-and-fix workflow after adjusting for diff size, language, and repository. Both studies used designs that differ from this Go CLI and our CodeRabbit workflow. They provide a basis for measuring review cost and test failures in this project. [Refactoring test-break study](https://arxiv.org/abs/2601.02200) · [Agentic review token study](https://arxiv.org/abs/2610.21914)

## Test coverage and behaviour verification

| Change | Evidence |
| --- | --- |
| Root startup | 126 offline cases and subcases exercising config, precedence, and the standalone token round-trip. [PR #1](https://github.com/dhansak79/kosli-cli/pull/1) |
| Request client | Offline package coverage rose from 84.1% to 95.6%. Upload and S3 error rendering went from zero coverage to 100% of statements in the focused run. [PR #31](https://github.com/dhansak79/kosli-cli/pull/31) |
| Kubernetes collection | A local HTTP fixture exercised the real client. Short-suite coverage rose from 52.8% to 92.2%. A later regression test also caught removal of the 49-request cap. [Coverage PR #49](https://github.com/dhansak79/kosli-cli/pull/49) · [Collection PR #64](https://github.com/dhansak79/kosli-cli/pull/64) |
| CLI entry point | Twelve comparisons of the built CLIs matched stdout, stderr, and exit codes, including build failure under dry-run and multi-host logging. [PR #62](https://github.com/dhansak79/kosli-cli/pull/62) |
| Artifact assertions | Targeted coverage rose from 45.9% to 89.5%. The new cases checked query parameters, output, and ordered failure messages on both revisions. [PR #65](https://github.com/dhansak79/kosli-cli/pull/65) |
| Digest and Git view | The 214 digest cases and 56 Git view cases passed with the race detector. The same production blocks were covered before and after each refactor. [Digest PR #67](https://github.com/dhansak79/kosli-cli/pull/67) · [Git view PR #68](https://github.com/dhansak79/kosli-cli/pull/68) |

The comparisons cover the tests documented in each PR. Some suites require Docker, kind, cloud accounts, or a live Kosli server. Fork CI compiles all Go test packages, runs Go vet, and runs selected offline suites with the race detector. Live integration tests remain part of release verification. [Fork CI workflow](https://github.com/dhansak79/kosli-cli/blob/042022c90cfa1543c8f9f35e62e0b841f3a0ace0/.github/workflows/fork-ci.yml) · [Upstream test guidance](https://github.com/kosli-dev/cli/blob/9d81647445fa2aed2d9da1be5581ea023952e575/CONTRIBUTING.md)

### Mutation testing

Statement coverage measures which statements ran. Mutation testing measures whether the tests fail when a tool makes a small change to the code. We used Gremlins v0.8.0 with Go 1.27.4 on macOS arm64. It tries one change at a time and reports whether the tests catch it. [Gremlins documentation](https://gremlins.dev/latest/)

The `internal/requests` pilot had 96.6% statement coverage and caught 74 of the 82 mutations that completed with a test verdict (90.2%). One surviving mutation skipped closing the first multipart attachment. It also survived a rerun with the full package suite, which makes attachment cleanup a concrete candidate for a regression test. [Multipart cleanup loop](https://github.com/dhansak79/kosli-cli/blob/99ec30a0130e9cb4693b11f915c63e58d2948b89/internal/requests/multipart.go#L43-L53)

#### Repository scan

The 12 December 2026 scan used fork `main` at commit `99ec30a0` and included all 37 Go packages. The short test baseline passed in 34 packages. The CLI, digest, and Docker packages needed filters for service-dependent cases. Docker and the local Kosli test stack were unavailable. The scratch test filters retained passing subtests where a suite mixed offline and service-dependent cases. [Source revision](https://github.com/dhansak79/kosli-cli/tree/99ec30a0130e9cb4693b11f915c63e58d2948b89)

Gremlins ran the internal packages with its default operators. The CLI's filtered baseline passed with 64.8% statement coverage, but the first parallel Gremlins run timed out on every attempted covered mutation. For the CLI we used go-mutants at `e7e4105e`, which builds the instrumented test binary once and enables one mutation per run. That run used comparison, condition negation, integer and float arithmetic, and arithmetic assignment operators. The runners used different operators, so the table reports separate figures. [go-mutants source revision](https://github.com/P4suta/go-mutants/tree/e7e4105e82f9b1bf9b6680038e7733ffc5ccee50)

| Scope | Runner | Caught | Survived | Uncovered | Build failed | Timed out | Efficacy |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 34 internal packages | Gremlins | 1,516 | 191 | 157 | 149 | 23 | 88.8% |
| `internal/digest` | Gremlins | 136 | 16 | 6 | 8 | 0 | 89.5% |
| `internal/docker` | Gremlins | 0 | 0 | 14 | 0 | 0 | Unscored |
| `cmd/kosli` | go-mutants | 2,273 | 165 | 1,226 | 0 | 5 | 93.2% |

Efficacy is caught divided by caught plus survived. Uncovered mutations, build failures, and timeouts have separate counts. The CLI runner's native score was 62.1% because it includes uncovered mutations as survivors and counts timeouts as detections. The Docker package had no test verdicts because its own suite needed a daemon and local registry.

In the CLI, reversing the artifact compliance condition in `get snapshot` survived the full offline suite. The test that exercised the renderer checked the relative timestamp. A table-output test with a compliant artifact and a non-compliant artifact would verify the exact compliance value in each row. This is the first gap to close because the output informs a compliance decision. [Snapshot table renderer](https://github.com/dhansak79/kosli-cli/blob/99ec30a0130e9cb4693b11f915c63e58d2948b89/cmd/kosli/getSnapshot.go#L189-L219)

One confirmed digest survivor skipped adding the symlink target text to a directory digest. A test that holds the link name constant, changes the target text, and asserts that the digest changes would cover this behaviour. [Directory symlink hashing](https://github.com/dhansak79/kosli-cli/blob/99ec30a0130e9cb4693b11f915c63e58d2948b89/internal/digest/directory_entries.go#L76-L99)

Two other mutations survived full offline package reruns. The Kubernetes mutation could make a snapshot with only an explicit namespace exclusion return no pods. The build execution mutation removed the fallback that terminates a child that ignores the first signal. A fixture with one excluded and one retained namespace and a test with a child that ignores the first signal would cover these paths. [Namespace selection](https://github.com/dhansak79/kosli-cli/blob/99ec30a0130e9cb4693b11f915c63e58d2948b89/internal/kube/pod_collection.go#L76-L95) · [Build signal handling](https://github.com/dhansak79/kosli-cli/blob/99ec30a0130e9cb4693b11f915c63e58d2948b89/internal/buildexec/buildexec_unix.go#L31-L55)

CodeScene scored `getSnapshot.go`, `multipart.go`, and `directory_entries.go` at 10.0. We would add regression tests for the confirmed behaviours and rerun their exact mutants. Other survivors need review for observable effects before they become test work.

#### GitHub Actions results

The fork's CI discovers every Go package. Pull requests run Gremlins on changed production lines across those packages. A manual run or a change to the mutation workflow, test filter, or Go module files starts a full scan. The full scan splits the CLI by source file and the other packages into batches. The Docker and digest packages share a dedicated job with a local registry. That job runs one mutation at a time because the tests modify shared image tags and containers. The CLI runners pull a pinned Alpine image once so the Docker fingerprint and snapshot tests can run during mutation analysis. Each job publishes a JSON report and applies no minimum mutation score. [Mutation workflow](../../.github/workflows/pr-mutation-tests.yml)

The first CI run with Docker reached all 14 mutants in `internal/docker`. Eight were killed and six survived. All 14 were uncovered in the initial local run, where the Docker daemon was unavailable. [Docker mutation report](https://github.com/dhansak79/kosli-cli/actions/runs/48936528203/artifacts/16601096575)

The CLI tests use a loopback Kosli mock in mutation CI. Each test process gets its own port and state. The fixture implements status, flows, environments, controls, trails, artifact reporting and lookup, search, typed snapshots, policies, and custom attestation types. Unexpected endpoints fail explicitly. In a local baseline with Docker disabled, CLI statement coverage rose from 64.8% to 77.6%. The CI exclusion list went from 104 to 46 test and suite paths. The remaining paths cover the live OpenAPI contract, backend API behavior beyond the mock, and external providers. [CLI test filter](../../cmd/kosli/mutation-ci-skip.txt)

Both complete GitHub Actions scans used Gremlins v0.8.0 and reported the same 4,589 mutation IDs. The run with fixtures passed all 15 jobs after a retry of the job interrupted by a hosted runner shutdown. [First full CI scan](https://github.com/dhansak79/kosli-cli/actions/runs/48932651051) · [Full scan with fixtures](https://github.com/dhansak79/kosli-cli/actions/runs/48938711056)

| Full CI scan | Caught | Survived | Uncovered | Not viable | Timed out |
| --- | ---: | ---: | ---: | ---: | ---: |
| Before the fixtures (`4c50912f`) | 2,779 | 309 | 1,207 | 275 | 19 |
| With the fixtures (`a298b97e`) | 3,018 | 335 | 915 | 296 | 25 |

The second run caught 239 more mutations overall. Comparing the same IDs shows that tests caught 222 previously uncovered mutations and ran without catching a further 49. Those changes help distinguish gaps in the test setup from gaps in what the tests assert. [Full scan with fixtures](https://github.com/dhansak79/kosli-cli/actions/runs/48938711056)

The local `make test_local` target packages the mock and Docker fixtures for contributors. On macOS with Docker Desktop, the short suite passed across 37 Go packages. Statement coverage was 81.9% across the run and 77.7% in the CLI package. The Kubernetes integration suite also passed separately against a temporary kind cluster. Upstream's integration workflow uses the actual Kosli server image from a private ECR registry and uses provider credentials for tests against those services. Contributors can run the short suite without access to that registry. [Local test instructions](../../CONTRIBUTING.md#running-tests) · [Upstream integration workflow](https://github.com/kosli-dev/cli/blob/cd0036cb846b20d48033462decee5862d806153c/.github/workflows/test.yml)

#### Reviewing the test fixtures

Local CodeRabbit review found three defects in the new mock. Renaming a flow or environment could overwrite a different resource, and renaming a flow could leave its artifacts indexed under the old name. We rejected occupied names, keyed trails and artifacts by flow identity, and added regression tests for the affected routes. The local follow-up review reported zero findings on the rename patch. [Fork PR #86](https://github.com/dhansak79/kosli-cli/pull/86) · [Rename fixes and tests](https://github.com/dhansak79/kosli-cli/commit/7c37782d)

A local rerun also caught an empty registry response during startup. We updated both the Make target and the workflow to retry it. The local suite passed again, CodeScene passed, and the fork merged the PR. GitHub started a repeat mutation scan on the final PR head. [Registry retry](https://github.com/dhansak79/kosli-cli/commit/02da4789) · [CodeScene review](https://codescene.io/projects/88875/delta/results/8861609) · [Repeat CI scan](https://github.com/dhansak79/kosli-cli/actions/runs/49005271636)

## What the second review found

### An upstream security fix

We split the policy evaluation code early in the refactor. Review of the resulting policy loader identified a filesystem boundary vulnerability that allowed the CLI to read outside the selected policy directory. We used coordinated disclosure. On 9 December 2026, Kosli merged a fix that limits policy reads to the selected directory. The fork merged that commit and applied the fix to its refactored loader. [Evaluation refactor #13](https://github.com/dhansak79/kosli-cli/pull/13) · [Upstream fix #1484](https://github.com/kosli-dev/cli/pull/1484) · [Fork sync #44](https://github.com/dhansak79/kosli-cli/pull/44) · [Kosli security policy](https://github.com/kosli-dev/cli/blob/9d81647445fa2aed2d9da1be5581ea023952e575/SECURITY.md)

On 10 December 2026, Kosli released the fix in `v2.63.1` and published advisory `GHSA-wrv6-v9jq-x9jp`. The advisory rates the vulnerability as medium severity and classifies it as **CWE-59 (Improper Link Resolution Before File Access)**. It lists versions from `v2.43.0` up to but excluding `v2.63.1` as affected. The advisory credits me as the reporter and Marko Bevc for the fix. [Published advisory](https://github.com/kosli-dev/cli/security/advisories/GHSA-wrv6-v9jq-x9jp) · [Patched release](https://github.com/kosli-dev/cli/releases/tag/v2.63.1) · [CWE-59](https://cwe.mitre.org/data/definitions/59.html)

Finding the vulnerability was one of the most valuable results for me. The refactor started as maintainability work. Splitting the code led us to inspect which files the policy loader could read, and that review led to an upstream security fix before the fork reached its Code Health target. [Evaluation refactor #13](https://github.com/dhansak79/kosli-cli/pull/13) · [Upstream fix #1484](https://github.com/kosli-dev/cli/pull/1484)

### Bugs, test gaps, and follow-up issues

| Finding | What happened |
| --- | --- |
| Startup quiet-mode precedence | Startup could emit a warning before the effective logging options from the environment or config took effect. The fork incorporated the upstream correction and tested precedence across configuration sources. [Upstream #1472](https://github.com/kosli-dev/cli/pull/1472) · [Fork PR #1](https://github.com/dhansak79/kosli-cli/pull/1) |
| Registry credential help | The help and validation disagreed about whether the registry password was required. Kosli closed the report after updating the help text, and the fork synced the fix. [Upstream issue #1482](https://github.com/kosli-dev/cli/issues/1482) · [Upstream fix #1485](https://github.com/kosli-dev/cli/pull/1485) · [Fork sync #50](https://github.com/dhansak79/kosli-cli/pull/50) |
| Empty Kubernetes namespace | The existing empty-result test skipped the equality assertion. The fork added the assertion and covered the collection path in its offline suite. [Issue #48](https://github.com/dhansak79/kosli-cli/issues/48) · [PR #49](https://github.com/dhansak79/kosli-cli/pull/49) |
| Git fixture author | CodeRabbit found that fixture commits inherited the developer's Git identity. The refactor sets and verifies a fixed test identity. We checked the existing per-test setup to resolve a separate review question about test directory reuse. [PR #68](https://github.com/dhansak79/kosli-cli/pull/68) |
| Request client and Bitbucket semantics | The second review raised questions about existing multipart headers, error messages, and Bitbucket evidence metadata. The issues document the expected behaviour to verify before making changes. [Multipart boundary](https://github.com/dhansak79/kosli-cli/issues/34) · [HTTP error text](https://github.com/dhansak79/kosli-cli/issues/35) · [Bitbucket merge timestamp](https://github.com/dhansak79/kosli-cli/issues/60) · [Bitbucket approval state](https://github.com/dhansak79/kosli-cli/issues/61) |

At this checkpoint, the fork had 29 issues, including follow-ups, test gaps, and a coordination item. Review findings could be confirmed defects, test improvements, or questions resolved by checking another file. Comparing findings with the base revision let us address relevant issues within the scope of a behaviour-preserving PR. [Fork issue tracker](https://github.com/dhansak79/kosli-cli/issues?q=is%3Aissue)

My hypothesis is that CodeRabbit can analyse some behaviours more reliably when the control flow and tests are easier to trace. Splitting code can also increase the number of files a reviewer must inspect. The case study records findings from a second review. Measuring the effect of code structure requires paired CodeRabbit reviews of the same behaviour before and after refactoring, with comparable review scope and independent verification of the findings.

#### Refactoring issue tracker

The fork links track triage and local fixes. The upstream column records public reports and fixes. A dash means no public upstream link is recorded.

| Finding | Fork status | Raised / fixed upstream |
| --- | --- | --- |
| Startup token warnings ignore configured quiet mode | Fixed via upstream | Raised in [#1470](https://github.com/kosli-dev/cli/issues/1470), fixed in [#1472](https://github.com/kosli-dev/cli/pull/1472) |
| Registry help disagrees with credential validation | Fixed via upstream | Raised in [#1482](https://github.com/kosli-dev/cli/issues/1482), fixed in [#1485](https://github.com/kosli-dev/cli/pull/1485) |
| Policy directory symlink handling (CWE-59) | Fixed via [fork sync #44](https://github.com/dhansak79/kosli-cli/pull/44) | [Published advisory](https://github.com/kosli-dev/cli/security/advisories/GHSA-wrv6-v9jq-x9jp), fixed in [#1484](https://github.com/kosli-dev/cli/pull/1484) and released in [v2.63.1](https://github.com/kosli-dev/cli/releases/tag/v2.63.1) |
| Refused renewal leaves an ended login cached | Fixed via [fork sync #77](https://github.com/dhansak79/kosli-cli/pull/77) | Raised in [#1499](https://github.com/kosli-dev/cli/issues/1499), fixed in [#1500](https://github.com/kosli-dev/cli/pull/1500) |
| Login caches a transient OAuth metadata read failure | Verified on the fork | Raised in [#1505](https://github.com/kosli-dev/cli/issues/1505), open |
| Browser login can open a listener after cancellation | Verified on the fork | Raised in [#1506](https://github.com/kosli-dev/cli/issues/1506), open |
| [#4](https://github.com/dhansak79/kosli-cli/issues/4) Report negative array indexes in golden JSON paths | Ready for fix · Low | — |
| [#5](https://github.com/dhansak79/kosli-cli/issues/5) Define whole-line matching for golden regex files | Needs validation · Low | — |
| [#6](https://github.com/dhansak79/kosli-cli/issues/6) Reject conflicting golden expectations before running a test command | Ready for fix · Medium | — |
| [#7](https://github.com/dhansak79/kosli-cli/issues/7) Report scanner errors during golden regex comparisons | Ready for fix · Low | — |
| [#8](https://github.com/dhansak79/kosli-cli/issues/8) Assert zero ECS artifacts for the wrong region | Needs validation · Medium | — |
| [#14](https://github.com/dhansak79/kosli-cli/issues/14) Apply policy bundle limits during collection | Ready for fix · High | Raised in [#1509](https://github.com/kosli-dev/cli/issues/1509), open |
| [#15](https://github.com/dhansak79/kosli-cli/issues/15) Handle symbolic-link policy directory arguments consistently | Closed after verifying the upstream fix | Fixed by [#1484](https://github.com/kosli-dev/cli/pull/1484) |
| [#16](https://github.com/dhansak79/kosli-cli/issues/16) Keep policy citations separate from custom outputs in table rendering | Ready for fix · Medium | — |
| [#17](https://github.com/dhansak79/kosli-cli/issues/17) Coordinate CLI hardening follow-up with upstream | Coordination · Medium | — |
| [#19](https://github.com/dhansak79/kosli-cli/issues/19) Preserve GitHub HTTP behaviour when debug logging is enabled | Ready for fix · High | Raised the response read error in [#1508](https://github.com/kosli-dev/cli/issues/1508), open |
| [#20](https://github.com/dhansak79/kosli-cli/issues/20) Limit private repository content in GitHub debug output | Ready for fix · High | — |
| [#21](https://github.com/dhansak79/kosli-cli/issues/21) Distinguish incomplete GitHub signer lookups from unresolved signers | Ready for fix · High | Raised in [the discussion on #1284](https://github.com/kosli-dev/cli/issues/1284#issuecomment-7641860660), open |
| [#25](https://github.com/dhansak79/kosli-cli/issues/25) Check Azure Apps log evidence during deployments | Needs validation · Medium | — |
| [#26](https://github.com/dhansak79/kosli-cli/issues/26) Support verified Kudu endpoints in App Service Environments | Needs validation · Medium | — |
| [#27](https://github.com/dhansak79/kosli-cli/issues/27) Bound the duration of Azure Kudu package downloads | Ready for fix · Medium | — |
| [#28](https://github.com/dhansak79/kosli-cli/issues/28) Use downloaded ZIP logs for Azure Apps fingerprints | Ready for fix · High | Raised in [#1507](https://github.com/kosli-dev/cli/issues/1507), open |
| [#29](https://github.com/dhansak79/kosli-cli/issues/29) Handle empty Azure App Service deployment packages | Needs validation · Medium | — |
| [#33](https://github.com/dhansak79/kosli-cli/issues/33) Treat an omitted request method like explicit GET | Ready for fix · Low | — |
| [#34](https://github.com/dhansak79/kosli-cli/issues/34) Keep the multipart boundary in the outgoing Content-Type header | Ready for fix · Medium | — |
| [#35](https://github.com/dhansak79/kosli-cli/issues/35) Report useful HTTP errors when JSON has no text message | Ready for fix · Medium | — |
| [#36](https://github.com/dhansak79/kosli-cli/issues/36) Close multipart attachments after copying each part | Ready for fix · Medium | — |
| [#37](https://github.com/dhansak79/kosli-cli/issues/37) Preserve typed retry errors from uploads | Ready for fix · Medium | — |
| [#38](https://github.com/dhansak79/kosli-cli/issues/38) Keep conflict retry delays within the configured limit | Ready for fix · Medium | — |
| [#40](https://github.com/dhansak79/kosli-cli/issues/40) Preserve CI namespace metadata when explicit flags identify the same repository | Ready for fix · Medium | — |
| [#42](https://github.com/dhansak79/kosli-cli/issues/42) Remove the unused organisation argument from the environment fixture | Ready for fix · Low | — |
| [#46](https://github.com/dhansak79/kosli-cli/issues/46) Fix the Jira issue-fields shell example | Ready for fix · Low | — |
| [#48](https://github.com/dhansak79/kosli-cli/issues/48) Assert that an empty Kubernetes namespace returns no pod data | Fixed in [fork PR #49](https://github.com/dhansak79/kosli-cli/pull/49) | — |
| [#60](https://github.com/dhansak79/kosli-cli/issues/60) Verify when Bitbucket evidence should report a merge timestamp | Needs validation · High | — |
| [#61](https://github.com/dhansak79/kosli-cli/issues/61) Confirm the Bitbucket V2 approval state contract | Needs validation · Medium | — |
| Pin the test identity used to create Git fixtures | Fixed in [fork PR #68](https://github.com/dhansak79/kosli-cli/pull/68) | — |

### Comparing the two review workflows over time

For each upstream change we merge into the fork, I want to measure what the fork workflow detects, which check detects it, and how much effort verification takes. The baseline is the documented fork workflow and the public upstream checks as of 10 December 2026. Upstream evidence comes from its contribution guide, PR activity, and CI runs.

| Stage | Kosli upstream | My fork |
| --- | --- | --- |
| Development and first checks | The contributor guide documents local integration-test targets, including a target for a single suite. Some tests need external credentials. [Contribution guide](https://github.com/kosli-dev/cli/blob/550de494a353be06c2ee6d45e61300ea34a3c64c/CONTRIBUTING.md) | I set the scope. Codex with GPT-6.2 Sol High inspects callers, runs baseline tests, edits on a branch, and runs targeted tests. CodeScene MCP identifies hotspots and checks staged changes or the branch diff for Code Health regressions. [Local workflow](#how-the-work-ran) |
| Review of the change | GitHub Actions runs Claude's general review on ordinary PRs and a separate review for dependency-bot updates. Maintainers also review changes. [Claude review workflow](https://github.com/kosli-dev/cli/blob/550de494a353be06c2ee6d45e61300ea34a3c64c/.github/workflows/claude-pr-review.yml) · [Example approval](https://github.com/kosli-dev/cli/pull/1491) | CodeRabbit CLI reviews the committed diff. Codex checks its findings against the base, callers, and tests. I use that evidence to decide what to fix or report. The hosted CodeRabbit check may report a skipped status on a PR reviewed with the CLI. [Fork review with a confirmed finding](https://github.com/dhansak79/kosli-cli/pull/73) · [Fork review with zero findings](https://github.com/dhansak79/kosli-cli/pull/77) |
| Build, lint, and test | The Main workflow runs on pushes and eligible Dependabot PR events from the same repository. For eligible changes, the test workflow runs golangci-lint, checks Go module tidiness, runs Go vet for Linux, macOS, and Windows, and runs the CI integration suite with access to external services. On some branches, the changed paths determine whether these jobs run. [Main workflow](https://github.com/kosli-dev/cli/blob/550de494a353be06c2ee6d45e61300ea34a3c64c/.github/workflows/main.yml) · [Test workflow](https://github.com/kosli-dev/cli/blob/550de494a353be06c2ee6d45e61300ea34a3c64c/.github/workflows/test.yml) | GitHub Actions compiles all Go tests, runs `go vet`, and runs selected offline suites and CLI regressions with the race detector. Hosted CodeScene reviews the submitted branch for Code Health changes. Both repositories run PR title validation and labelling. [Fork CI workflow](https://github.com/dhansak79/kosli-cli/blob/7c16f7979571a1a3a8b16ca9e5b0a9f68005f90d/.github/workflows/fork-ci.yml) · [Fork PR checks](https://github.com/dhansak79/kosli-cli/pull/77/checks) |
| Security, artifacts, and release | Snyk scans source and dependencies. The delivery pipeline builds Linux images for two architectures, then merges and attests the image and scans it with Amazon Inspector. Release and scheduled workflows add binary provenance and contract tests. [Test workflow](https://github.com/kosli-dev/cli/blob/550de494a353be06c2ee6d45e61300ea34a3c64c/.github/workflows/test.yml) · [Docker workflow](https://github.com/kosli-dev/cli/blob/550de494a353be06c2ee6d45e61300ea34a3c64c/.github/workflows/docker.yml) · [Release workflow](https://github.com/kosli-dev/cli/blob/550de494a353be06c2ee6d45e61300ea34a3c64c/.github/workflows/release.yml) · [Daily workflow](https://github.com/kosli-dev/cli/blob/550de494a353be06c2ee6d45e61300ea34a3c64c/.github/workflows/daily-cli-tests.yml) | The fork PR workflow in this study covers source changes and offline verification. I record which upstream integration tests, security scans, and release jobs ran for each incoming revision. [Upstream feature run](https://github.com/kosli-dev/cli/actions/runs/48544509642) · [Fork sync checks](https://github.com/dhansak79/kosli-cli/pull/73/checks) |

The login-cache bug is the first comparison. On upstream PR #1491, Claude's general review, lint, tests, Snyk source and dependency scans, and maintainer approval all completed before merge. Claude's public follow-up said it found no earlier Claude findings and reviewed the diff from the previous head. Docker attestation and Inspector scanning completed after merge. The merged revision contained the cache bug. CodeRabbit flagged it during the fork sync. Codex reproduced it on an unmodified upstream checkout with a regression test. We reported the bug and fix upstream. [Upstream PR #1491](https://github.com/kosli-dev/cli/pull/1491) · [Claude follow-up](https://github.com/kosli-dev/cli/pull/1491#issuecomment-7581988526) · [Upstream CI run](https://github.com/kosli-dev/cli/actions/runs/48544509642) · [Fork review and fix](https://github.com/dhansak79/kosli-cli/pull/73) · [Upstream issue #1499](https://github.com/kosli-dev/cli/issues/1499)

Kosli merged the fix on 10 December 2026 and closed the issue. Upstream clears the in-memory login on any renewal error. The fork's initial patch cleared it when renewal ended the login. Both patches modified the same branch of `Source.Renew`, causing a merge conflict. The fork adopted the upstream implementation and kept its regression test for the stored login and the next call to `Token`. [Upstream fix #1500](https://github.com/kosli-dev/cli/pull/1500) · [Fork fix #73](https://github.com/dhansak79/kosli-cli/pull/73)

The feature changed the request client. CodeScene scored `requests.go` **7.49 upstream** and **10.0 on the fork**. The bug was in `internal/login/token.go`, which was identical in both trees before the fix and scored **9.68**. A second review found a defect that had passed the upstream workflow. The reviewer, timing, and surrounding code differed between reviews. [Upstream revision](https://github.com/kosli-dev/cli/tree/897b305755d7721e6fdb60fb149f95f493bd8ad1) · [Fork revision before the fix](https://github.com/dhansak79/kosli-cli/tree/99aaafee4345c5b4f89bd797160c25866454a6da)

I plan to log every upstream change we merge, including changes with zero findings and checks that skip or fail to run. For each change, I would pin the revisions, record the affected files' Code Health scores, and log which checks ran before merge, after merge, and during the fork sync. For each finding, I would record the first check that reported it, whether it was confirmed, the verification effort, and where it was fixed. That would let us compare confirmed findings per reviewed change, verification time, and the types of issues each workflow detects. Upstream PR #1500 and fork PR #77 reviewed a known fix, with a different review scope from the original feature. CodeRabbit reported zero findings on that sync. [Upstream fix #1500](https://github.com/kosli-dev/cli/pull/1500) · [Fork sync #77](https://github.com/dhansak79/kosli-cli/pull/77)

In normal use, the fork reviews changes again after the upstream review. The comparison measures what that additional review finds.

#### Upstream change summary

This table covers every upstream commit synced after the measured baseline `9d816474` through `cd0036cb`. Rows are in upstream merge order. Findings from a batch review are marked as such. "Zero findings" means a review ran and returned zero. "No individual finding recorded" means the available evidence is for the batch or the refactor diff. [Upstream comparison](https://github.com/kosli-dev/cli/compare/9d816474...cd0036cb)

| Upstream change | Fork sync | Issues found | Code Health findings |
| --- | --- | --- | --- |
| [#1486](https://github.com/kosli-dev/cli/pull/1486) Show an expired-login error for a rejected stored login | [#71](https://github.com/dhansak79/kosli-cli/pull/71) | No individual finding recorded. | Complex Conditional in `storedLogin.go`. Refactoring restored 9.68 to 10.0. |
| [#1487](https://github.com/kosli-dev/cli/pull/1487) Require a secure device login page for an HTTPS host | [#71](https://github.com/dhansak79/kosli-cli/pull/71) | No individual finding recorded. | No individual finding recorded. |
| [#1488](https://github.com/kosli-dev/cli/pull/1488) Suppress login names with control characters | [#71](https://github.com/dhansak79/kosli-cli/pull/71) | No individual finding recorded. | Complex Conditional in `printableName`. Refactoring restored `device.go` from 8.81 to 9.09. |
| [#1489](https://github.com/kosli-dev/cli/pull/1489) Clarify where to enter the device code | [#71](https://github.com/dhansak79/kosli-cli/pull/71) | No individual finding recorded. | No individual finding recorded. |
| [#1494](https://github.com/kosli-dev/cli/pull/1494) Remove the Dockerfile and Go module version check | [#71](https://github.com/dhansak79/kosli-cli/pull/71) | No individual finding recorded. | No individual finding recorded. |
| [#1493](https://github.com/kosli-dev/cli/pull/1493) Update the Go Docker base image | [#73](https://github.com/dhansak79/kosli-cli/pull/73) | No individual issue confirmed in the batch. | No Go source changes. |
| [#1495](https://github.com/kosli-dev/cli/pull/1495) Update Go dependencies | [#73](https://github.com/dhansak79/kosli-cli/pull/73) | No individual issue confirmed in the batch. | No Go source changes. |
| [#1492](https://github.com/kosli-dev/cli/pull/1492) Add the CLI user agent to login requests | [#73](https://github.com/dhansak79/kosli-cli/pull/73) | No individual issue confirmed in the batch. | The batch refactor restored `logintest/server.go` from 9.68 to 10.0. |
| [#1496](https://github.com/kosli-dev/cli/pull/1496) Pin the Claude follow-up model | [#73](https://github.com/dhansak79/kosli-cli/pull/73) | No individual issue confirmed in the batch. | No Go source changes. |
| [#1490](https://github.com/kosli-dev/cli/pull/1490) Load the current login token for each request | [#73](https://github.com/dhansak79/kosli-cli/pull/73) | No individual issue confirmed in the batch. | After integrating #1490 and #1491, the fork's `requests.go` stayed at 10.0. Upstream scored 7.49. |
| [#1491](https://github.com/kosli-dev/cli/pull/1491) Renew a rejected login token and retry | [#73](https://github.com/dhansak79/kosli-cli/pull/73) | CodeRabbit found that a refused renewal could leave a token cached. Kosli fixed it in #1500. [Issue #1499](https://github.com/kosli-dev/cli/issues/1499) | `token.go` stayed at 9.68. The Complex Method finding moved from `Token` to `currentLogin`. |
| [#1497](https://github.com/kosli-dev/cli/pull/1497) Configure Claude models through organisation variables | [#75](https://github.com/dhansak79/kosli-cli/pull/75) | No CodeRabbit result recorded. Local checks passed for the default models, valid overrides, and invalid input. | No Go source changes. |
| [#1500](https://github.com/kosli-dev/cli/pull/1500) Clear the cached login when renewal fails | [#77](https://github.com/dhansak79/kosli-cli/pull/77) | CodeRabbit reported zero new findings. The change closed [#1499](https://github.com/kosli-dev/cli/issues/1499). | CodeScene passed with zero findings on the changed Go file. |
| [#1501](https://github.com/kosli-dev/cli/pull/1501) Make browser login the default | [#80](https://github.com/dhansak79/kosli-cli/pull/80) | Claude found two issues that were fixed before merge. CodeRabbit found two more reliability bugs after merge. [#1505](https://github.com/kosli-dev/cli/issues/1505) · [#1506](https://github.com/kosli-dev/cli/issues/1506) | CodeScene flagged six files in the initial fork merge. All six scored 10.0 after refactoring. |
| [#1502](https://github.com/kosli-dev/cli/pull/1502) Update the Go dependency group | [#82](https://github.com/dhansak79/kosli-cli/pull/82) | CodeRabbit reported zero findings for the batch. | CodeScene reported zero eligible files for the batch. |
| [#1503](https://github.com/kosli-dev/cli/pull/1503) Update `golang.org/x/net` | [#82](https://github.com/dhansak79/kosli-cli/pull/82) | CodeRabbit reported zero findings for the batch. | CodeScene reported zero eligible files for the batch. |
| [#1504](https://github.com/kosli-dev/cli/pull/1504) Add the Windows ZIP extraction fallback | [#82](https://github.com/dhansak79/kosli-cli/pull/82) | Upstream CI exposed the missing `unzip`. CodeRabbit reported zero new findings for the batch. | CodeScene reported zero eligible files for the batch. |

#### Browser-login sync on 11 December 2026

Kosli PR #1501 made browser login the default and kept device-code login as an option. Claude's review identified two issues before merge. The author fixed how the callback handles a mismatched OAuth state and added a same-origin check for the authorisation page. The Claude follow-up, maintainer approval, lint, integration tests, both Snyk scans, Docker builds, attestation, and Inspector scans completed before merge. [Upstream PR #1501](https://github.com/kosli-dev/cli/pull/1501) · [Claude follow-up](https://github.com/kosli-dev/cli/pull/1501#issuecomment-7617046217) · [Upstream CI run](https://github.com/kosli-dev/cli/actions/runs/48763651086)

The upstream PR base was `550de494`, its final head was `40411245`, and the upstream merge was `ae7a3cf8`. On the fork, the base was `b8066273`, the merge before refactoring was `a404816c`, and the refactored head was `cf8951b3`. Git merged the three overlapping paths automatically. The PR records the full commit IDs for the replay. [Fork sync #80](https://github.com/dhansak79/kosli-cli/pull/80) · [Fork merge before refactoring](https://github.com/dhansak79/kosli-cli/commit/a404816cff9cfea5edffebef47be44e4f6a865b8) · [Fork refactor](https://github.com/dhansak79/kosli-cli/commit/cf8951b357cbf135fac54c5674b7c78eda51ae04)

CodeScene CLI 1.0.41 reported new findings in six files at the initial fork merge. The refactor separated flow selection, callback handling, metadata parsing, and test fixtures. All six files and the four extracted files scored 10.0 after the refactor. The two device files kept their existing scores of 9.09 and 9.38. All 27 upstream redirect test functions remained present. Fork CI and the targeted race tests passed, and the listen and receive tests passed five consecutive runs. [Fork verification](https://github.com/dhansak79/kosli-cli/pull/80) · [CodeScene delta](https://codescene.io/projects/88875/delta/results/8845844)

| File | Initial fork merge | After refactoring |
| --- | ---: | ---: |
| `cmd/kosli/login.go` | 9.09 | 10.0 |
| `cmd/kosli/login_test.go` | 9.68 | 10.0 |
| `internal/login/logintest/server.go` | 9.38 | 10.0 |
| `internal/login/metadata.go` | 9.24 | 10.0 |
| `internal/login/redirect.go` | 9.09 | 10.0 |
| `internal/login/redirect_test.go` | 8.47 | 10.0 |

CodeRabbit's review of the incoming diff identified two reliability bugs. Focused local tests reproduced both on the original upstream merge, the refactored fork, and the source revision tagged `v2.64.2`. We reported them upstream as separate issues. [Fork review record](https://github.com/dhansak79/kosli-cli/pull/80) · [Release v2.64.2](https://github.com/kosli-dev/cli/releases/tag/v2.64.2)

- A transient OAuth metadata body read failure is cached as missing metadata. A second lookup on the same flow returns the cached error without sending another request. [Upstream issue #1505](https://github.com/kosli-dev/cli/issues/1505)
- A cancelled context can still open a loopback listener when metadata is cached. A test that cancels the context before calling `Listen` gets a redirect and a nil error. [Upstream issue #1506](https://github.com/kosli-dev/cli/issues/1506)

A separate CodeRabbit review of the refactor diff reported zero findings. The two reviews covered different diffs. The confirmed bugs give us two cases for a matched replay. [Fork review record](https://github.com/dhansak79/kosli-cli/pull/80)

#### Dependency updates and Windows installer sync

The fork merged three upstream commits in one batch. The fork base was `0b6c5930`, and the initial fork merge was `0e3cec48`. Git merged all three changed files without conflicts. The upstream PRs had maintainer approval and passed lint, integration tests, and both Snyk scans before merge. [Fork merge](https://github.com/dhansak79/kosli-cli/commit/0e3cec48b8255edb6a1efe9552b0cef04c0b877f)

| Upstream change | PR base | PR head | Merge commit | Upstream review and checks |
| --- | --- | --- | --- | --- |
| Go dependency group | `ae7a3cf8` | `6ca51a96` | `b99a823e` | Claude's dependency review assessed the updates. The general review was skipped. Docker attestation and Inspector scans completed after merge. [Upstream PR #1502](https://github.com/kosli-dev/cli/pull/1502) · [Dependency review](https://github.com/kosli-dev/cli/pull/1502#issuecomment-7626032678) |
| `golang.org/x/net` update | `b99a823e` | `54ed6982` | `d5ea6815` | Claude's general review reported zero findings. Docker attestation and Inspector scans completed before merge. [Upstream PR #1503](https://github.com/kosli-dev/cli/pull/1503) · [Review](https://github.com/kosli-dev/cli/pull/1503#issuecomment-7626277514) |
| Windows ZIP extraction fallback | `b99a823e` | `6458797c` | `cd0036cb` | Claude's general review reported zero findings. The Ubuntu, macOS, and Windows installer jobs, Docker attestation, and Inspector scans passed before merge. [Upstream PR #1504](https://github.com/kosli-dev/cli/pull/1504) · [Review](https://github.com/kosli-dev/cli/pull/1504#issuecomment-7626817027) |

The fork verified the Go modules and ran the login, request, Kubernetes, and Sonar tests with the race detector. On macOS, I ran the installer against local ZIP fixtures with a simulated Git Bash environment. The checks covered selection of `unzip`, fallback to `tar.exe`, missing extractors, and a corrupt archive. The upstream Windows job provides native runner coverage. CodeScene reported zero eligible files in the incoming diff, which changed `go.mod`, `go.sum`, and `install-cli.sh`.

CodeRabbit CLI reviewed the combined incoming diff and reported zero findings. The upstream PR heads and bases above preserve the three individual changes for the replay.

#### Rewind and replay after the observation period

After a few weeks, I'll close the tracking period and replay every upstream change we logged. During tracking, I'll save the original base and head revisions, the PR diff, upstream CI and review results, and the fork revision before any fixes. I'll retain confirmed findings and their regression tests for evaluation after the replay. The sample will include changes with and without findings.

1. **Run CodeRabbit on the original upstream diff.** Use the original base and head in a fresh review session. Record which bugs found on the fork CodeRabbit also flags using the original code and context.
2. **Run CodeScene and CodeRabbit on the original upstream diff.** Keep the code and CodeRabbit settings fixed. Record the maintainability findings from CodeScene, the CodeRabbit findings, and any additional confirmed findings from follow-up guided by CodeScene. Record the first step that identified each finding.
3. **Compare original and refactored code in matched reviews.** Use the same behaviour, CodeRabbit settings, comparable diff scope, and fresh review sessions. Verify that the known bug is present in both versions before review. Compare how reliably CodeRabbit identifies it in each version.

I'll record tool versions, settings, and review scope. I'll exclude later fixes, previous findings, and regression tests from the review sessions. After saving the results, I'll verify each finding against the code and tests and record known bugs detected, newly confirmed findings, false positives, and verification time. I'll repeat the review on a sample to measure variation between runs. The replay estimates what the added checks could detect under the recorded conditions. The historical CI and review records show what ran and what it reported.

## What remains

The local scan shows **49 files below 9.0** and **142 from 9.0 to below 10.0**. Next, review active hotspots and group related changes to files with scores close to 10. At the next checkpoint, record both Git revisions, the CodeScene CLI version and rules, the file inventory, and a small set of identical verification commands.

For a delivery study, I would also record human review time, agent usage, CI time, and conflict-resolution effort for each PR. For comparable changes in both trees, I would compare elapsed development time, regressions detected during review or after merge, and findings per unit of effort. This would test the CodeScene forecasts against project data.

## Pull request record

| PR | Change |
| --- | --- |
| 1 | Split root startup, restored rationale comments, and verified configuration precedence and token handling. [PR #1](https://github.com/dhansak79/kosli-cli/pull/1) |
| 2 | Split CLI utilities and tests into focused areas. The original production file scored 4.08. [PR #2](https://github.com/dhansak79/kosli-cli/pull/2) |
| 3 | Separated command execution and golden-output test support. [PR #3](https://github.com/dhansak79/kosli-cli/pull/3) |
| 9 | Split the AWS test suite by service and added the fork's CodeScene badges. [PR #9](https://github.com/dhansak79/kosli-cli/pull/9) |
| 10 | Separated ECS discovery from task scanning. [PR #10](https://github.com/dhansak79/kosli-cli/pull/10) |
| 11 | Separated Lambda discovery and snapshot metadata. [PR #11](https://github.com/dhansak79/kosli-cli/pull/11) |
| 12 | Separated S3 snapshotting and fingerprinting, bringing `aws.go` to 10.0 after the staged refactors. [PR #12](https://github.com/dhansak79/kosli-cli/pull/12) |
| 13 | Split policy evaluation, including input, bundles, and output responsibilities. [PR #13](https://github.com/dhansak79/kosli-cli/pull/13) |
| 18 | Split GitHub pull request evidence collection by responsibility. [PR #18](https://github.com/dhansak79/kosli-cli/pull/18) |
| 22 | Split Sonar scan lookup, task polling, and quality gates. [PR #22](https://github.com/dhansak79/kosli-cli/pull/22) |
| 23 | Synced upstream `main` into the fork. [PR #23](https://github.com/dhansak79/kosli-cli/pull/23) |
| 24 | Separated Azure App Service discovery and fingerprinting. [PR #24](https://github.com/dhansak79/kosli-cli/pull/24) |
| 30 | Split the HTTP tests and established a fully offline package suite. [PR #30](https://github.com/dhansak79/kosli-cli/pull/30) |
| 31 | Added upload, multipart, and response failure coverage. [PR #31](https://github.com/dhansak79/kosli-cli/pull/31) |
| 32 | Split HTTP client responsibilities against the expanded coverage. [PR #32](https://github.com/dhansak79/kosli-cli/pull/32) |
| 39 | Refactored shared attestation payload and repository metadata preparation. [PR #39](https://github.com/dhansak79/kosli-cli/pull/39) |
| 41 | Split the shared CLI fixture file into files named for the resources they initialise. [PR #41](https://github.com/dhansak79/kosli-cli/pull/41) |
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
| 56 | Grouped small refactors in Cloud Run, JUnit, and trail reporting. [PR #56](https://github.com/dhansak79/kosli-cli/pull/56) |
| 57 | Separated policy evaluation requests, decision setup, and output. [PR #57](https://github.com/dhansak79/kosli-cli/pull/57) |
| 58 | Split policy evaluation tests and verified the same 116 cases and covered blocks. [PR #58](https://github.com/dhansak79/kosli-cli/pull/58) |
| 59 | Separated Bitbucket pull request evidence and commit paging. [PR #59](https://github.com/dhansak79/kosli-cli/pull/59) |
| 62 | Separated CLI execution, routing, and error reporting and added subprocess checks. [PR #62](https://github.com/dhansak79/kosli-cli/pull/62) |
| 63 | Split server-side evaluation tests and moved the shared HTTP fixtures into a dedicated file. [PR #63](https://github.com/dhansak79/kosli-cli/pull/63) |
| 64 | Separated Kubernetes collection and snapshot conversion and added a test for the concurrency cap. [PR #64](https://github.com/dhansak79/kosli-cli/pull/64) |
| 65 | Separated artifact assertion requests, table rendering, and failure messages. [PR #65](https://github.com/dhansak79/kosli-cli/pull/65) |
| 66 | Split Jira attestation tests and preserved the order and expectations of the 40 integration cases. [PR #66](https://github.com/dhansak79/kosli-cli/pull/66) |
| 67 | Split digest tests and simplified their fixtures while preserving the expected hashes. [PR #67](https://github.com/dhansak79/kosli-cli/pull/67) |
| 68 | Split Git view tests and fixed the fixture's reliance on a machine-specific Git identity. [PR #68](https://github.com/dhansak79/kosli-cli/pull/68) |
