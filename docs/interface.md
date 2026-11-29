---
title: "Web interface"
permalink: /interface/
---

## Commands
Search the hierarchical Nuxt UI Tree sidebar. Expand or collapse groups using the chevrons; select a leaf to open its form. Command and workflow labels have no terminal icons. Select a command to see its description and parameters. Static and dynamic choices appear as dropdowns; password and checkbox fields have dedicated controls. Paths are text inputs. The compact command card uses one, two or three parameter columns depending on screen width, inline checkbox labels and small controls. Run, Cancel and Resume are grouped in the header. Cards without parameters omit the form body.
{% include capture.html file="/assets/screenshots/command.png" alt="Direct command and parameter form" %}
{% include capture.html file="/assets/screenshots/dependent-dropdown.png" alt="Dependent model selector" %}

## Execution
Run starts immediately. A spinner appears next to the button. A single Execution card contains the status, workflow steps (when applicable) and ANSI-formatted output; single commands do not display a redundant command step. A horizontal dependency diagram appears directly below the Execution header, above the detailed step rows and log. It uses live task statuses, progress counts and durations. Parallel tasks share a column; arrows show explicit dependencies. Large graphs scroll horizontally without shrinking the task cards. Single commands omit the graph.

![Horizontal workflow execution diagram (illustrative)]({{ '/assets/images/workflow-execution-horizontal.svg' | relative_url }})

Each workflow step displays its icon, label, progress count, message, progress bar, status and duration on a single compact row. Long labels and messages are truncated with their full text available on hover. Cancel requests cancellation and shows Cancelling until the backend reports a terminal state. On macOS and Linux, local command process groups are terminated together; detached processes and external services are not stopped automatically. The status and live output arrive through Server-Sent Events. Reconnection restores the latest cumulative snapshot.
{% include capture.html file="/assets/screenshots/completed.png" alt="Execution status and logs" %}

## History
Select an execution to review it. Resume is available for failed, interrupted or cancelled workflows with matching configuration and re-entered parameters.
{% include capture.html file="/assets/screenshots/history.png" alt="Execution history" %}

## Explorer
Read and edit existing UTF-8 text files. Save performs revision checks and JSON/YAML/XML syntax validation. Hidden paths and out-of-project files are restricted. This is not a full IDE.
{% include capture.html file="/assets/screenshots/explorer.png" alt="Explorer with YAML editor" %}

### Terminal colors

Live output and historical logs render ANSI SGR colors (including 256-color and RGB), bold, dim, italic, underline and resets. Unsupported terminal controls are hidden. Output is rendered as text, not HTML; this is a log viewer rather than a full interactive terminal.

## Launch behaviour

Command Studio opens a separate browser window automatically. Use `--no-browser` to start only the local server. See [CLI reference]({{ '/cli/' | relative_url }}).

## Project title

Set `studio.title` in the project configuration to customize the web header and browser tab. Migration and sync fill missing titles from the project directory. Restart after changing the title.

Both the project and admin launchers explicitly create a new Chromium window on macOS using AppleScript, with a CLI fallback. The admin Workflows view creates workflows for the selected project.

Use `command-studio --list` and `command-studio --run <slug>` for headless execution. Project selection uses `--root` in the default CLI.

## Closing the application

On macOS Chrome, Chromium, Edge and Brave, closing the specific window launched by Command Studio cancels active owned runs and stops the server. Reloading the page does not stop it. Other browser windows are unaffected. If automation is unavailable or a different browser is used, stop with Ctrl-C. Use `--no-browser` for an independent server lifecycle.

The shutdown path cancels in-flight HTTP request contexts before stopping owned tasks and closing the listener. Closing a window may take a few seconds while cancellation and history persistence complete.

Normal browser-window opening and closing are silent. Browser launch and tracking errors remain visible; automatic shutdown behavior is unchanged.

## Compact workflow diagram

Workflow nodes are numbered by declaration order, matching the detailed step list. Pending steps are 34px circles showing their number; finished steps show status icons. Hover or keyboard focus opens a detail popover with number, label, command, status, duration, attempts, dependencies, progress and errors. Running steps expand to 160×68px cards with a spinner, status and progress bar (indeterminate when no total is reported). Parallel running steps expand independently; the graph recalculates spacing and arrows to prevent node overlap. On completion a running card collapses and its open popover closes automatically. The terminal log and detailed rows remain unchanged except for leading numbers.

![Compact numbered workflow diagram]({{ '/assets/images/workflow-compact.svg' | relative_url }})

### Diagram display mode

The selector in the upper-right corner of the workflow diagram switches between **Kompakt** (numbered circles and expanding running cards) and **Details** (all steps displayed as full cards with labels, status, duration and progress when available). The selection is saved in browser local storage and applies to subsequent workflow views. Switching modes does not restart or interrupt execution. Both modes use the same live events and stable step numbers.

### Sidebar toggle

Click the hamburger icon to the left of the project title to collapse or expand the command sidebar. The main panel uses the released width. The selected command, search query, expanded tree groups and active execution remain intact because the sidebar stays mounted. The sidebar is expanded by default on page load. The toggle is keyboard accessible and announces its expanded state.

## Profile menu and parameter layouts

Profile in the upper-right contains Commands, History, Explorer, Admin, Theme, Layout and Display. Admin starts a separate local administration process for the current project; its default port is 8081 and a port conflict is reported in the terminal. Layout and Display are independent browser-local preferences. Header is the default and is used for individual commands. Column displays each workflow parameter once above the earliest consuming dependency layer, accounting for explicit mappings and conditional steps; unused parameters are placed above the first layer. Start places a shared input card before the graph. All parameters must be supplied before Run, not interactively during execution. Display switches between Details and Kompakt; the existing diagram selector stays synchronized.

The `file` parameter type supports one file via picker or drag/drop (32 MiB maximum). Uploaded files are stored in private, unique `.studio-upload-*` directories within the project and passed as project-relative paths; files remain available for reruns and are not deleted automatically. Remove unneeded upload directories manually after execution. No external upload service is used. A `path` parameter remains a text field for existing paths.

Design references: [Node-RED configuration nodes](https://nodered.org/docs/user-guide/editor/workspace/nodes), [n8n Form Trigger](https://docs.n8n.io/integrations/builtin/core-nodes/n8n-nodes-base.formtrigger/), and [progressive disclosure](https://www.nngroup.com/articles/progressive-disclosure/). Header minimizes layout complexity, Column makes task association explicit, and Start makes initial inputs visible in the graph.

The Execution diagram includes a Layout dropdown immediately left of Display. Both are synchronized with the Profile menu and share the same persisted preferences. Layout changes are disabled during file uploads.

Admin AI Configuration uses a Name / Value table. Admin workflow pages show the Execution panel above the editor, including Layout and Display, with typed inputs and live results. AI Models provides a Prompt modal with stage progress and output.

### Admin workflow navigation

Workflows contains a global Overview and a nested tree for each saved workflow, with Overview and numbered step entries. Selecting a workflow parent opens its Overview. Selecting a step opens its editor, while the workflow draft remains mounted. The Execution header toggles the graph, inputs, steps and terminal output without stopping execution; Run and Cancel remain accessible in the header. During execution or upload, navigation to another workflow or admin section is blocked to protect the active request. Running automatically expands the panel.
