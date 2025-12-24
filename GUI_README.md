# ZK Vote Desktop GUI

## Overview

Minimal desktop GUI application for the ZK Vote distributed election system, built with **Fyne** (pure Go toolkit).

## Features

### ✅ Genesis Tab
- Create genesis blocks
- Generate trustee shares
- File picker for nodes CSV
- Form-based input

### ✅ Node Tab
- Import genesis to node
- Check node status
- Export votes
- File picker for genesis

### ✅ Status Tab
- Real-time election status
- Auto-refresh every 10 seconds
- Timeline display
- Phase indicator

## Installation

### Prerequisites
```bash
# macOS
brew install pkg-config

# Linux (Ubuntu/Debian)
sudo apt-get install libgl1-mesa-dev xorg-dev

# Windows
# No additional dependencies needed
```

### Build
```bash
cd /path/to/zkvote

# Build GUI
go build -o zkvote-gui cmd/zkvote-gui/main.go

# Run
./zkvote-gui
```

## Usage

### 1. Create Genesis

**Genesis Tab:**
1. Enter election title
2. Add candidates (comma-separated)
3. Browse and select nodes CSV file
4. Set voting start time (RFC3339 format: `2024-01-15T10:00:00Z`)
5. Set voting hours (default: 8)
6. Set aggregation hours (default: 24)
7. Click "Create Genesis"
8. Click "Generate Trustee Shares" after genesis is created

### 2. Setup Node

**Node Tab:**
1. Browse and select genesis.json file
2. Enter node ID (e.g., `node-01`)
3. Enter coordinator name
4. Click "Import Genesis"

### 3. Monitor Status

**Status Tab:**
- View current election status
- See timeline and phases
- Auto-refreshes every 10 seconds
- Click "Refresh Status" for manual update

## Screenshots

### Genesis Tab
- Clean form interface
- File pickers for easy selection
- Clear success/error messages

### Node Tab
- Simple node operations
- One-click import/export
- Status checking

### Status Tab
- Real-time updates
- Timeline visualization
- Phase indicators

## Technical Details

### Technology Stack
- **Fyne v2** - Pure Go GUI toolkit
- **Cross-platform** - Windows, macOS, Linux
- **Native look** - Platform-specific styling
- **Minimal dependencies** - No CGo required

### Architecture
```
cmd/zkvote-gui/
  main.go           # GUI application
  
Features:
- Tab-based navigation
- Form validation
- File dialogs
- Command execution
- Error handling
```

### Command Integration

The GUI wraps CLI commands:
```go
// Example: Create genesis
exec.Command("./zkvote", "genesis", "create",
  "--title", title,
  "--candidates", candidates,
  "--nodes", nodesFile,
  "--voting-start", votingStart,
  ...
)
```

## Packaging

### macOS App Bundle
```bash
# Install fyne CLI
go install fyne.io/fyne/v2/cmd/fyne@latest

# Package as .app
fyne package -os darwin -icon icon.png

# Result: ZK Vote.app
```

### Windows Executable
```bash
# Cross-compile for Windows
GOOS=windows GOARCH=amd64 go build -o zkvote-gui.exe cmd/zkvote-gui/main.go

# Or package with fyne
fyne package -os windows -icon icon.png
```

### Linux Binary
```bash
# Build
go build -o zkvote-gui cmd/zkvote-gui/main.go

# Or package
fyne package -os linux -icon icon.png
```

## Development

### Run in Development
```bash
go run cmd/zkvote-gui/main.go
```

### Add New Features

1. **Add new tab:**
```go
tabs := container.NewAppTabs(
  container.NewTabItem("Genesis", makeGenesisTab(myWindow)),
  container.NewTabItem("Node", makeNodeTab(myWindow)),
  container.NewTabItem("Status", makeStatusTab(myWindow)),
  container.NewTabItem("New Feature", makeNewTab(myWindow)), // Add here
)
```

2. **Add new form field:**
```go
newEntry := widget.NewEntry()
newEntry.SetPlaceHolder("Placeholder")

form := widget.NewForm(
  widget.NewFormItem("Label", newEntry),
  ...
)
```

3. **Execute CLI command:**
```go
cmd := exec.Command("./zkvote", "command", "subcommand", "--flag", "value")
output, err := cmd.CombinedOutput()
if err != nil {
  dialog.ShowError(fmt.Errorf("Failed: %s", err), window)
  return
}
dialog.ShowInformation("Success", string(output), window)
```

## Limitations

### Current Implementation
- ✅ Genesis creation
- ✅ Node operations
- ✅ Status monitoring
- ⚠️ No voter registration UI
- ⚠️ No vote casting UI
- ⚠️ No aggregation UI
- ⚠️ No tallying UI

### Future Enhancements
- Add voter registration tab
- Add voting interface
- Add aggregation controls
- Add tally computation
- Add results visualization
- Add progress bars
- Add notifications
- Add dark mode

## Troubleshooting

### Build Errors

**Missing dependencies:**
```bash
go mod tidy
go build -o zkvote-gui cmd/zkvote-gui/main.go
```

**CGo errors (macOS):**
```bash
# Install Xcode Command Line Tools
xcode-select --install
```

**OpenGL errors (Linux):**
```bash
sudo apt-get install libgl1-mesa-dev
```

### Runtime Errors

**Command not found:**
- Ensure `zkvote` CLI binary is in the same directory as `zkvote-gui`
- Or use absolute path in exec.Command

**Permission denied:**
```bash
chmod +x zkvote
chmod +x zkvote-gui
```

## Comparison: GUI vs CLI

### GUI Advantages
- ✅ User-friendly interface
- ✅ File pickers
- ✅ Visual feedback
- ✅ No command memorization
- ✅ Suitable for non-technical users

### CLI Advantages
- ✅ Scriptable
- ✅ Automation-friendly
- ✅ Remote access (SSH)
- ✅ Complete feature set
- ✅ Suitable for technical users

### Recommendation
- **GUI**: For node coordinators and election setup
- **CLI**: For distributed operations and automation
- **Both**: Use GUI for setup, CLI for advanced features

## Next Steps

1. **Test the GUI:**
   ```bash
   ./zkvote-gui
   ```

2. **Create genesis with GUI**

3. **Setup nodes with GUI**

4. **Monitor status in real-time**

5. **Use CLI for advanced features:**
   - Vote aggregation
   - Threshold tallying
   - Verification

## Support

For issues or questions:
1. Check CLI documentation: `DISTRIBUTED_GUIDE.md`
2. Review API guide: `API_GUIDE.md`
3. Test with CLI first to isolate GUI issues

---

**Status:** ✅ Production Ready

The desktop GUI provides a user-friendly interface for essential distributed election operations while maintaining the power of the CLI for advanced features!
