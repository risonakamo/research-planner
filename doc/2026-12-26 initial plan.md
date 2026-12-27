# Initial plan: research item manager

**Date:** 2026-12-26
**Status:** Product brief and implementation handoff; core first-pass behavior is specified.

## Purpose

Build a Windows desktop app for collecting things the user wants to investigate later. Each item keeps the original context (description, web links or local folders, and images) together, so a short list entry does not lose the reason it was saved.

The first implementation should be a usable local single-user app. Avoid adding accounts, cloud sync, or collaboration unless that scope is explicitly added later.

## User requirements

### Main list

- Centre-align the list on the page. Show research items newest first by creation date. Ties are not important; alphabetical ordering is an acceptable tie-breaker if needed.
- Each item shows its name, creation date, description, and one attached image on the right. Choose a random attached image for the displayed thumbnail when there are multiple. The name should normally fit on one line; allow CSS styling to handle longer names. Do not impose a data length limit for now.
- Description may be blank and should be styled slightly faded compared with the name.
- Clicking an item expands it to show its links/shortcuts and attached-images browser. Clicking the thumbnail also expands the item because it is part of the item click target. Indicate whether links/shortcuts exist while collapsed.
- Provide an edit action for the name, description, and links/shortcuts.
- In edit mode, show an X control on each image and link/folder attachment so it can be removed from the item. Attachment ordering is not important for the first pass.
- Place a square “+ New item” button centred at the top of the page. Creating an item inserts it at the top of the list and uses the same inline editing surface as editing an existing item; do not open a separate creation screen.
- Edit and create modes have Save and Cancel buttons at the bottom of the item. Canceling a create discards the new item; canceling an edit discards unsaved changes.
- A name is required. Names do not need to be unique. Use stable IDs for item and attachment identity; never use user-provided names or labels as identifiers.
- Place the “Show completed” toggle button in the bottom-right area of the page. The list defaults to hiding completed items.
- A check control on the right marks an item complete. Hide completed items when the toggle is off; when shown, give them a completed appearance and allow the same control to mark them incomplete.
- Deletion, advanced search, extra filtering, and other sorting controls are out of scope for the first pass.

### Images and viewer

- Users can add images by pasting screenshots, dragging image files from the system, or dragging images from online.
- Dragging an image onto an existing item adds it immediately without entering edit mode.
- During inline item creation/editing, dropping an image adds it to that item.
- The thumbnail is rectangular and sits to the right of the text. Do not generate thumbnails for the first pass: save and display the full image.
- Copy imported image files into `data/images/` so the app does not depend on their original location. Download online image drops into the same folder. Preserve original image quality; no resize or compression in the first pass.
- Name copied image files with app-generated IDs. Preserve the image bytes as received; detailed handling for unusual, corrupt, or oversized images is out of scope for the first pass.
- Support common image formats such as PNG, JPEG/JPG, GIF, and WebP. Exact format detection and acceptance behavior should account for Windows WebView support and be investigated before coding.
- In an expanded item, show a row of square selectors for every attached image, including the currently displayed image. The expanded item ends with a full-width bottom-row “Collapse” control using an upward caret (^). Clicking it collapses the item.
- Selecting an image opens a lightbox over the app: darkened background, image fitted to the available window.
- Right-clicking the thumbnail opens the lightbox directly. Right-clicking in the lightbox dismisses it.
- Arrow keys move through attached images with wraparound. Define sensible behavior when there are zero or one images.

### Links and local folders

- An item can contain any number of image attachments, web links, and system folder links.
- Dropping a URL onto an item adds it as a web link. Display the full URL, truncated visually so it does not become too long. In edit mode, the user can optionally provide display text; if omitted, use the truncated URL display behavior. Clicking opens it in the default browser.
- Dropping a folder from the desktop adds a system folder link. Store an absolute path. Display the path, truncated visually if needed; the user can optionally provide display text in edit mode. Clicking opens the folder in Windows File Explorer.
- Do not monitor whether a stored folder path still exists. Attempt to open it only when clicked and surface an error if opening fails.
- The UI should distinguish web links from system folder links.

### Platform, stack, and visual direction

- First release target: Windows only.
- Target Windows 11 on the system used for the first iteration. Build normally for the present system; no special cross-architecture build setup is required.
- Backend: Go.
- Desktop wrapper: latest stable Wails v3 at implementation time, pinned to an explicit version.
- Frontend: Svelte + Vite.
- Use the reference project at `C:\Users\ktkm2\Desktop\newprojs\task-time-tracker\task-time-tracker-web` for the web-side setup. Inherit all of its configuration files and follow its `web` folder layout. Do not invent a competing frontend structure.
- Wails may impose generated files and frontend conventions that conflict with this project's setup. Research Wails v3 documentation and determine how to keep the reference project's frontend structure/configuration while integrating Wails. Do not accept Wails scaffolding defaults without checking how they affect the existing setup.
- The older attempt at `C:\Users\ktkm2\Desktop\newprojs\old\task-time-tracker` can inform the Wails integration investigation, but it uses an older Wails version and must not be copied exactly. Inspect current online Wails v3 documentation as well.
- The app name will be chosen when setting up the Go module. Do not invent a final app/executable name in this plan.
- Use https://neurosama.com/concert/ as a reference for colors, fonts, and visual theming only. The pulled stylesheet is saved at `doc/neurosama-concert-reference.css`. Use it for inspiration; do not copy its page layout or UI elements, or transplant the full stylesheet into the app. The user will review visuals and direct changes; automated visual checks are not required.
- Code style: make types explicit. In Go, prefer `var name Type` declarations and avoid `:=`; only use short declarations where the language makes the explicit form impractical. In TypeScript, type declarations/annotations should be explicit and use `const` when the binding is not reassigned.

### Reference project notes (checked 2026-12-27)

- The current reference project's top level contains `.gitignore`, `package.json`, `pnpm-lock.yaml`, `pnpm-workspace.yaml`, `readme.md`, `svelte.config.js`, `tsconfig-svelte-check.json`, `tsconfig.json`, and `vite.config.mts`. Inherit all configuration files, including the package manager/lockfile setup.
- Its `web` folder is organized into `components/`, `html/`, `lib/`, `pages/`, `types/`, and `utils/`. Follow this organization. Reinspect the reference at implementation time and update these notes if its files or structure have changed.
- Explicit implementer handoff: before creating the app skeleton, reinvestigate the reference and determine the Wails v3 integration that preserves this frontend structure and inherited configuration.
- The old attempt at `C:\Users\ktkm2\Desktop\newprojs\old\task-time-tracker` contains a Wails v2.12.0 project and an old Wails config. It is useful historical context only; implementation must use current Wails v3 docs and must not copy this setup exactly.

### Wails bindings and frontend build notes (checked 2026-12-27)

- The old Wails v2 desktop project confirms the described build pipeline. Its `build-run.sh` runs `wails generate module` with `wails.json` setting `wailsjsdir` to `wails-js-out`, moves the generated `wailsjs` folder into the separate web project at `web/wailsjs`, runs that project's `pnpm b` Vite build, copies the resulting `build/` into the Wails project as `web-build/`, then invokes `go build` on the Go app. The Go app embeds `web-build` with `//go:embed` and supplies those assets to Wails. The frontend imports the generated bindings as ordinary local JS/TS files; Vite does not need to understand Wails itself.
- This is a viable pipeline to investigate for the new project, not a confirmed Wails v3 recipe. Wails v3 documents `wails3 generate bindings` with an output-directory option (`-d`), and its default `wails3 dev`/`wails3 build` flow generates bindings as part of its tasks. The v3 build uses customizable Taskfiles, so a custom task sequence may preserve the same generate → copy bindings → run the project's Vite build → place/embed frontend output → Go build flow. Verify the exact command behavior, generated runtime imports, asset-server requirements, and task ordering during implementation.
- Current references: [Wails v3 CLI](https://v3.wails.io/reference/cli/), [Wails build customization](https://v3.wails.io/guides/build/customization/), and [Wails build pipeline](https://v3.wails.io/contributing/build-packaging/).
- Explicit implementer handoff: investigate this v2 pipeline against Wails v3 before choosing an integration. Keep the project’s existing frontend build authoritative and determine the smallest Wails v3 Taskfile/bindings adaptation. If the v2-style sequence does not work in v3, document the concrete incompatibility and adapt during implementation.

### Data location and portability

The intended on-disk layout is:

```text
thing.exe
 data/
   data.json
   images/
```

The data folder must be next to the running executable. The app should work when freely moved to another directory and must not depend on installation state or the process working directory. This is intended to complement Go programs' usual location independence while keeping data alongside the executable. Resolve the executable path at runtime; never use the current working directory as the data root. Development-mode behavior should also be explicit and should not accidentally write into an unrelated working directory.

Development and normal runs use the same rule: `data/` is next to the executable. Add `build-run.sh` to build the executable at `cmd/research-planner/research-planner.exe` (next to `cmd/research-planner/research-planner.go`) and run it. On startup, the program ensures the data directory and any required configuration files exist. Failure to resolve the executable location or ensure required files/directories is a startup error: return/print the normal Go error and exit. Do not silently choose another data location.

## Suggested first-pass data model

Treat this as a starting point for implementation, subject to the reference project and Wails API.

- **ResearchItem**
  - stable ID
  - required name
  - optional/blank description
  - created timestamp
  - updated timestamp (useful for persistence/debugging; not necessarily shown)
  - completed boolean
  - ordered collection of attachments
- **Attachment**
  - stable ID
  - kind: image, web link, or system folder link
  - image: app-managed relative file path plus original filename/metadata as needed
  - web link: URL plus optional user-facing display text
  - folder: absolute Windows path plus optional user-facing display text

Keep images in `data/images/`; store references in JSON. Copy local/pasted image inputs and download online image inputs into managed storage, naming files with generated IDs. Do not retain an online source URL in the first pass. Treat folder links as paths and do not copy folder contents. Use stable generated IDs, never names, URLs, paths, or labels as keys.

## Interaction and behavior notes

- A newly created item should be inserted at the top immediately and enter inline edit mode. Save commits it; Cancel removes/discards it.
- Editing an existing item should keep a working copy until Save; Cancel restores the saved item state.
- Removing an attachment in edit mode removes its reference from the item. Image files copied into managed storage do not need to be deleted when an edit is canceled or an attachment is removed.
- “Drag onto item” needs an unambiguous hit target, especially when the item has multiple image controls or the lightbox is open.
- The displayed thumbnail is random each time the app opens. Do not persist the thumbnail choice. Keep it as frontend-only state, or have the backend choose a random image on every request to get the item list.
- Completed items are hidden by default. With “Show completed” enabled, they remain inline in creation-date order with a faded or otherwise visibly completed appearance; the same check control can mark them incomplete.
- Store creation times in a consistent timestamp format and display them in the user's local timezone.
- Keyboard focus should remain usable with edit controls, completed items, image selectors, and the lightbox.

### Persistence behavior

- For each data update, read the complete JSON file, apply the change, and write the complete updated file. The expected first-pass data volume and write frequency are small and user-driven.
- Use Go's normal error handling for file reads and writes. Propagate or print errors appropriately; startup failures while ensuring required data/configuration paths should terminate the app with an error.
- Backups, recovery from malformed/partially corrupt JSON, external edit watching, and import/export are out of scope for the first pass.

## Questions still open before implementation

### Reference project and setup

1. How should Wails v3 generated files/bindings be configured or isolated so they coexist with the inherited frontend configuration and `web` folder structure?

No additional product decisions are required for the first pass. The implementer should resolve the Wails integration question through the documented investigation below.

## Technical investigation before implementation

- Confirm the current stable Wails v3 release and use its v3 documentation/API; pin an explicit version rather than relying on a moving `latest` tag. Verify exact release at implementation start: https://v3.wails.io/ and https://wails.io/status/.
- Reinvestigate the reference project's current files and structure at implementation time, then inherit all configuration files and follow its `web` layout. Leave this as an explicit handoff task for the implementer.
- Research current Wails v3 documentation for a way to preserve the reference project's own Svelte/Vite frontend setup and avoid unwanted scaffolding/generator conventions. Inspect `C:\Users\ktkm2\Desktop\newprojs\old\task-time-tracker` as historical context only; it is an older Wails attempt and is not an implementation template. Leave this as an explicit handoff task for the implementer.
- Verify Wails v3 APIs for opening URLs, invoking Windows Explorer, clipboard image access, drag-and-drop, and resolving the executable path. Use Windows default browser behavior for web URLs.
- Prototype browser/file drag payloads in the target Wails WebView. Browser image drags and desktop folder drags can expose different payloads; do not assume a normal DOM drop event provides readable image bytes or an absolute folder path.
- Test that `build-run.sh` places and launches the executable next to the Go entry point, and that data/configuration are ensured next to the executable regardless of the launch working directory. Confirm startup errors are reported when Windows permissions prevent writing beside the executable.
- Define safe storage rules for generated image IDs/paths and error handling for JSON reads/writes and unavailable folder paths.
- Use the pulled concert CSS in `doc/neurosama-concert-reference.css` for visual inspiration only. Review it for useful colors, fonts, and effects; do not copy its page layout or transplant the stylesheet into the app. The user will review and direct visual refinements; automated checks are not required.

## Suggested implementation sequence

1. Reinspect the reference project at `C:\Users\ktkm2\Desktop\newprojs\task-time-tracker\task-time-tracker-web` at implementation time. Inherit all configuration files and follow its `web` folder layout; note current details for the handoff.
2. Research current Wails v3 documentation for integrating Wails without replacing the reference project's frontend setup with unwanted generated/scaffolded structure. Inspect `C:\Users\ktkm2\Desktop\newprojs\old\task-time-tracker` for historical clues, but do not copy it exactly because it targets old Wails.
3. Create the Wails v3 + Svelte/Vite skeleton using the reference project conventions, set the Go module/app name, and pin an explicit Wails version. Add `build-run.sh` to build the executable next to `cmd/research-planner/research-planner.go` and launch it.
4. Implement typed Go models, startup creation/verification of the executable-adjacent data paths, and a persistence/service layer that reads and writes the full JSON data file on each update. Store managed image files under `data/images/` with generated IDs; download online image drops there and do not retain their source URLs.
5. Implement the centred list, inline create/edit with Save/Cancel, attachment removal, completion toggle, collapsible items, and newest-first date ordering with completed items inline when shown.
6. Implement image ingestion, image selectors, and keyboard-operable lightbox with full image files. Choose a random collapsed thumbnail each time the app opens without persisting the choice.
7. Implement URL and folder drag/click behavior on Windows, including error handling when a folder cannot be opened.
8. Apply visual inspiration from the pulled concert CSS; the user will review and direct refinements.
9. Manually exercise persistence, drag/drop, links, folder launching, completion visibility, and launch from a non-default working directory.

## Handoff acceptance outline

An implementation is ready for review when a user can create an item inline, save or cancel it, preserve its context with description, links, images, and folder shortcuts, remove attachments while editing, return later to the newest-first list, expand the item to inspect its attachments, view images in the lightbox, and mark items complete. Completed items are hidden by default and appear inline with a completed visual treatment when shown. The Windows 11 app should reopen with its data intact in the folder beside the executable, regardless of its launch working directory. Startup exits with a Go error if it cannot ensure the required data/configuration paths. `build-run.sh` builds and runs the executable next to the Go entry point.
