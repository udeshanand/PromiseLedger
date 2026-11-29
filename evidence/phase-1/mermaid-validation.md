# Mermaid validation

Tool: locally installed and lockfile-pinned Mermaid CLI 12.2.0, using its bundled Chromium renderer. Command: `npm run validate` from `tools/mermaid/`.

Initial source validation found four parsing errors in sequence diagram message text in `docs/03-workflows.md`; the punctuation was adjusted without changing workflow meaning. Initial renderer invocation could not launch Chromium inside the default sandbox; the user-authorized feasibility task was rerun with the approved elevated command path.

Final observed result on 2026-11-30: **22 Mermaid blocks; 22 rendered successfully; 0 failed.** This confirms local parse and rendering. GitHub CI has the same validation command configured but has not run.

The validator scans all Markdown files in `docs/` and writes generated output under an ignored local validation directory. No exported diagram image is treated as an architecture deliverable; editable source remains in Markdown.
