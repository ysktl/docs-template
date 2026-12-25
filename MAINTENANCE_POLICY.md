# Evidence-led harness maintenance

This repository is a documentation *harness*, not a mandate to produce more documentation. Prefer the smallest set of instructions and files that measurably helps an agent and a human implement, verify, and recover a change.

## Weekly decision procedure

1. Inspect the current `main` branch, open PRs, CI, tests, and recent maintenance decisions before changing anything. Consult the latest practical findings in [AIループエンジニアリング研究室](https://chatgpt.com/space/page_6b2a71e046808191b3dec70b147c69ba) and follow primary sources to distinguish evidence from hypotheses.
2. Identify one specific failure mode or measurable inefficiency. Choose **keep**, **simplify**, **remove**, or **add**; do not default to adding a new rule or document.
3. Compare with the unchanged baseline on representative Small / Middle / Large scenarios when feasible. Track correctness, safety failures, task success, agent instruction compliance, unnecessary file reads, context/token use, maintenance effort, and human review burden. State model/version, test tasks, and limitations. A model upgrade alone does **not** prove that instructions are obsolete.
4. Prefer a small reversible PR with a concrete rationale, expected gain, risks, tests, and rollback path. Never auto-merge. If there is no meaningful improvement, report **no change** rather than create a ceremonial PR.

## Signals that a document may be harmful

| Signal | Why it may hurt | First response |
| --- | --- | --- |
| `AGENTS.md` and `CLAUDE.md` repeat the same long rules | Duplicates consume context and can drift into conflicting instructions | Test a shared, concise source of truth, while retaining compatible agent entry points |
| A required file is mostly placeholders or repeats code | Agents may optimize for filling documents instead of passing tests | Make the file optional at the appropriate scale; verify setup/check behavior first |
| A mandatory rule specifies an implementation technique without an invariant | It may prevent a better solution from a more capable model | Replace with the underlying goal, constraint, or acceptance test |
| More written policy, with no executable check | Compliance cannot be assumed and reviewers inherit extra text | Replace with deterministic validation where possible, or remove unsupported policy |
| Old instructions contradict current source or tooling | Stale guidance can misdirect even a capable agent | Fix or remove the stale section; prefer code and verified commands |

These are **hypotheses for evaluation**, not a blanket authorization to delete rules.

## Before removing or relaxing a rule

For each proposed deletion, record in the PR:

- **Target:** exact file, instruction, or mandatory output affected.
- **Mechanism:** how the content adds context noise, causes conflicting instructions, constrains legitimate solutions, or wastes human/agent work.
- **Evidence:** source/date, measured result or explicit hypothesis, and baseline comparison. Distinguish a research claim from a successful reproduction in this repository.
- **Trade-off:** which guarantee, traceability, security property, or user expectation could be lost.
- **Validation:** setup and check behavior, Go tests, representative tasks, links and compatibility with existing copied templates.
- **Rollback:** revert commit/PR and restore the previous templates if regressions appear.

Reduce one narrow scope at a time; do not simultaneously delete instructions, templates, and validation for the same invariant. Preserve hard security boundaries, deterministic quality gates, and auditable architectural decisions unless equivalent protections are demonstrated. Files already copied into other repositories do not change retroactively; document migration implications when behavior changes.

## PR review checklist

- [ ] Checked existing open PRs and avoided a duplicate change.
- [ ] Mapped improvement to an observed problem or a cited, appropriately qualified research result.
- [ ] Compared keep / simplify / remove / add.
- [ ] Identified what becomes less safe or less clear after the change.
- [ ] Ran available Go tests, lint and relevant setup / check scenarios; explicitly listed anything not run.
- [ ] Assessed Small / Middle / Large compatibility and consumer migration when applicable.
- [ ] Provided rollback instructions and left the PR unmerged.

For the first iteration, establish this decision framework only. **Do not delete existing templates or hard requirements without comparative evidence.**
