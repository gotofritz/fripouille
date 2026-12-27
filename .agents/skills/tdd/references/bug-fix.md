# Fixing a bug

**Bug:** a title of only spaces gives a slug that is not empty.

1. **RED**: write a test that gives the function `"  "` and expects an empty slug
2. **Verify RED**: run it. It fails because the slug is not empty, which is the bug
3. **GREEN**: trim the title, and return early when nothing is left
4. **Verify GREEN**: run the whole suite
5. **REFACTOR**: extract the trimming if something else does it too

The reference for your language has this in code.

Never fix a bug without a test that shows it.
