# UI preview

Renders the real dashboard components with mock data, without the Go backend.
Useful for visual checks where the desktop window cannot be opened.

```bash
npm run ui-preview                       # builds to ../.task/ui-preview
cd ../.task/ui-preview && python3 -m http.server 8765 --bind 127.0.0.1
# open http://127.0.0.1:8765/  (?demo=1 README data · ?view=mosaic · ?modal=1 · ?screen=create · ?autotoggle=1 replays the evolution)
```
