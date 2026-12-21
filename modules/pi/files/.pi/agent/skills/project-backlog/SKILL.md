---
name: project-backlog
description: Use Ed's project backlog in his dash app to look up, pick up, work on, add, or record progress on a project. Use when Ed mentions his backlog, his projects list, a project from it, or the dash projects page. Not for unrelated coding.
---

# Project backlog

Ed keeps his project ideas in the projects part of his dash app on the homelab. Each project has a name, a slug, a status (idea, active, paused, done = finished and being maintained, archived), an optional repo, and two markdown docs:

- **brief**: Ed's plan (description, features, roadmap, goals). It says which parts are Ed's and which are for agents.
- **progress**: written by agents only; Ed doesn't read it. It's the handoff log between agents.

## Connect

Use `B=http://127.0.0.1:8100` on the homelab machine and `B=https://tekindar.tail14cac9.ts.net:10000` from other tailnet machines, such as the Mac. Check which one answers.

Start with `curl $B/api`. It returns the full, current API guide; follow it rather than guessing endpoints.

## Work on a project

1. Find the project with the list endpoint, then read its brief and its progress doc before starting.
2. Do only the work the brief assigns to agents, or what Ed asks for. Leave Ed's parts to him.
3. When you finish or stop, append a progress entry: what you did, decisions and why, and what's next. Write it for the next agent, who has no other context.
4. Update the brief only when Ed asks or the plan clearly changed. Keep his structure and wording, and read it right before you replace it.
5. Don't create, rename, change the status of, or delete projects unless Ed asks. Delete is permanent.
