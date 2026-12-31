# llmtui security audit — commit 65bca16

An adversarial, defensive security review of llmtui at commit
`65bca161da7ce8466352e3e4bcb9336266a0248a`, run as an educational exercise in
bug finding and reverse engineering. A quorum of five language models from two
vendors (Anthropic Opus 5.6 and Sonnet 5.6; OpenAI GPT-6.3, GPT-6.2 Sol and
GPT-6.1 Terra) audited the source in three passes — find, refute, prove.

- **Report (interactive, public):** https://claude.ai/artifact/2taUWgVhjtVfey7UyDG1MT
- **Findings (machine-readable):** [`findings.json`](findings.json)
- **Exploit-chain output:** [`exploit-chains.txt`](exploit-chains.txt)

## Results

71 findings — 2 high after median voting, 41 medium, 28 low. 44 are reproduced
by running the project's own code, 5 are machine-checked in Lean 4, and 2
exploit chains run end to end. On this commit `go vet`, `gofmt`, the full Go
test suite and `govulncheck` all pass; the findings are latent behaviours those
gates do not cover.

The worst issues need the optional workspace tools switched **on** (they are off
by default) and a model steered by text it read — the documented risk surface.

## How the proofs run

Every finding `Fxx`/`Nxx` has a reproduction test named `TestPOC<id>` (or a
`TestExploitChain_*`) in the package it concerns, in a file named `zz_poc*.go`,
`zz_exploit_test.go`, or `ZZPocTests.swift`. Each **passes only when the defect
is present** — it asserts the broken behaviour, and prints `PROVEN` with the
evidence.

```bash
# Go reproductions and exploit chains (per package, e.g.):
go test -run 'TestPOC|TestExploitChain' ./internal/tools/... ./internal/tui/... ./internal/mcp/...

# macOS app reproductions (Xcode):
xcodebuild -project macos/setup/LLMTUIGUI.xcodeproj -scheme LLMTUIGUI \
  -destination 'platform=macOS,arch=arm64' -only-testing:LLMTUIGUITests/ZZPocTests test

# Machine-checked failure proofs (Lean 4.37.1):
cd audit/lean && lean Proofs/Failures.lean   # exit 0 == all proofs hold
```

## Exploit chains

[`exploit-chains.txt`](exploit-chains.txt) holds the recorded output of two
chains that compose the single-step defects into an end-to-end attack a hostile
repository would run, both confined to temporary directories:

1. **Silent secret exfiltration** — an auto-approved recursive grep reads
   `.env` and the bytes reach the model prompt (F04, F05).
2. **Code execution to out-of-workspace persistence** — an auto-approved
   `go list -toolexec` runs a repository script that writes outside the
   workspace (F01).

Two further chains (the agent certifying broken code, N45; blind approval of a
destructive command, F08/F16) are described in the report and proved by their
own tests.

## Lean failure proofs

[`lean/Proofs/Failures.lean`](lean/Proofs/Failures.lean) reduces five bugs to a
statement Lean refuses to let us fudge: each models the buggy logic as the
source carries it and proves the property that makes it a defect (N47, F06,
F29, F28, F41).

See [`DISCLOSURE.md`](DISCLOSURE.md) for the disclosure posture.
