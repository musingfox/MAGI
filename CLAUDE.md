# MAGI Project Configuration

## Task Management System

**System**: Local
**Location**: `.agents/.state/tasks/`

Tasks are tracked locally in the agent workspace for this project.

## Agent Workspace

Location: `.agents/`

### Structure

```
.agents/
├── .gitignore          # Ignores .state/
├── goal.md             # Human-defined goal
├── outputs/            # Agent output files
│   ├── pm.md           # @pm requirements analysis
│   ├── arch.md         # @arch architecture design
│   ├── dev.md          # @dev execution report
│   └── hive.md         # @hive completion report
└── .state/             # Infrastructure (gitignored)
    ├── config.json     # Workspace configuration
    ├── state.json      # Task state tracking
    └── tasks/          # Task tracking data
```

### Workflow Commands

- `/omt "goal"` — Launch autonomous Agent-First workflow
- `/omt:help` — View command reference
- `TaskList` — View all tasks
- `TaskGet <id>` — Get task details

## Project Notes

Initialized on 2026-02-16 with local task management system.
