<p align="center">
  <img src="./.github/logo.webp" width="256" alt="amber logo">
</p>

# amber

A dead simple CLI that periodically displays information about running processes, read directly from /proc.

This project is about learning. Give it a try to, and use this repo as a reference.

These are the rules/constraints:
1. Go standard library only.
2. No shelling out to ps, top, or htop.
3. Read information directly from /proc.
4. Refresh every second.
5. Handle processes appearing and disappearing.
6. Use goroutines to collect process data concurrently.
7. Use channels to aggregate results.
8. Gracefully handle permission errors and race conditions.

---

# Contributions

You are always free to contribute. Feel free to open a pull request.


---


kosail in the korealm, 2026.
<br />
With love, from Honduras.
