# Personal Note Taker

Personal productivity backend focused on low-friction capture.

Built in Go to support:

- mobile voice capture
- Linux shortcuts
- API-first workflows
- personal productivity experimentation

## Tech Stack

- Go
- SQLite
- Fly.io
- Tasker integration
- Bash + Zenity + Gnome Shortcuts to capture notes on desktop

## Current Status

POC functional.

Implemented:

- [x] POST /post/tasks
- [x] SQLite persistence
- [x] auto schema creation
- [x] JSON API

Planned:

- [ ] GET tasks
- [ ] PATCH task state
- [ ] DELETE tasks
- [ ] Linux CLI workflow