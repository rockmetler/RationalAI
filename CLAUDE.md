# Claude Code Guidelines for RationalAI

## Code Generation Philosophy

**Fix the generator, not the generated code.**

When generated code is broken or incorrect:
1. **Do NOT patch the broken generated output** — this creates technical debt and masks the real problem
2. **Always fix the generation logic** (templates, rules, extraction patterns)
3. **Regenerate the code** from the corrected generator

This ensures that:
- The same type of code generation won't break the next time
- The knowledge base and generation rules stay accurate
- We maintain a clean separation between generation logic and generated output
- The fix propagates to all future code generation
