# Disclosure

This is a defensive, educational security review of the open-source, MIT-licensed
project `patrikcze/llmtui`, carried out on a public commit. It is published on a
personal fork to document the method (quorum review, reproduction, formal proof).

The reproduction and exploit-chain tests are **confined demonstrations** — they
run against the project's own code in temporary directories and target no live
system or person. They exist so the maintainer can reproduce and fix each issue.

**To the maintainer:** coordinated disclosure is welcome. The findings carry
severities, exact file and line references, a reproduction test each, and a
suggested fix. Open an issue referencing this folder, or request a private
channel, and fixes can be verified against the same tests.

The most severe issues require the optional workspace tools to be enabled (they
are off by default) and a model steered by untrusted text — the risk surface the
project's own documentation already describes.
