# Initial plan: research item manager

**Date:** 2026-12-26
**Status:** Product brief and implementation handoff; unresolved decisions are called out below.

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
- Copy imported image files into `data/uploaded-images/` so the app does not depend on their original location. Preserve original image quality; no resize or compression in the first pass.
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
- Backend: Go.
- Desktop wrapper: latest stable Wails v3 at implementation time, pinned to an explicit version.
- Frontend: Svelte + Vite.
- Use the reference project at `C:\Users\ktkm2\Desktop\newprojs\task-time-tracker\task-time-tracker-web` for the web-side setup. Follow its folder structure and inherit its main configuration files. Pay particular attention to the configuration files at the project top level and the layout/organization of its `web` folder; do not invent a competing frontend structure before inspecting them.
- The app name will be chosen when setting up the Go module. Do not invent a final app/executable name in this plan.
- Use https://neurosama.com/concert/ as a reference for colors and visual theming only. Do not copy its page layout or UI elements. Inspect the live reference during implementation and record the chosen palette/tokens.
- Code style: make types explicit. In Go, prefer `var name Type` declarations and avoid `:=`; only use short declarations where the language makes the explicit form impractical. In TypeScript, type declarations/annotations should be explicit and use `const` when the binding is not reassigned.

### Data location and portability

The intended on-disk layout is:

```text
thing.exe
 data/
   data.json
   uploaded-images/
```

The data folder must be next to the running executable. The app should work when freely moved to another directory and must not depend on installation state or the process working directory. This is intended to complement Go programs' usual location independence while keeping data alongside the executable. Resolve the executable path at runtime; never use the current working directory as the data root. Development-mode behavior should also be explicit and should not accidentally write into an unrelated working directory.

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

Keep images in `data/uploaded-images/`; store references in JSON. Copy image inputs into managed storage. Treat folder links as paths and do not copy folder contents. Use stable generated IDs, never names, URLs, paths, or labels as keys.

## Interaction and behavior notes

- A newly created item should be inserted at the top immediately and enter inline edit mode. Save commits it; Cancel removes/discards it.
- Editing an existing item should keep a working copy until Save; Cancel restores the saved item state.
- “Drag onto item” needs an unambiguous hit target, especially when the item has multiple image controls or the lightbox is open.
- Random thumbnail selection should be stable while the list is open; rerolling on every render would make the UI jump. Decide when a new random image is chosen (for example, once per app session or when the user explicitly requests another).
- Store creation times in a consistent timestamp format and display them in the user's local timezone.
- Keyboard focus should remain usable with edit controls, completed items, image selectors, and the lightbox.

## Questions still open before implementation

### Reference project and setup

1. Inspect `C:\Users\ktkm2\Desktop\newprojs\task-time-tracker\task-time-tracker-web`. Which top-level configuration files should be inherited, and how should the new app follow the reference project's `web` folder layout? Are any files intentionally excluded?
2. Which Windows versions/architectures should the first release support?
3. What data behavior is expected if the executable is stored in a Windows-protected directory where the app cannot write beside itself? The required data location is beside the executable, so this may need a clear error or a documented constraint rather than silently choosing another location.

### Attachments and interaction details

4. Should link and folder attachments have user-editable ordering, and should image attachments be reorderable/removable in the first pass?
5. Should pasted clipboard images be supported from all common screenshot tools, and should dragging an online image preserve only the image bytes or also its source page URL?
6. Should selected/current image or random thumbnail choice persist across app restarts? Should users be able to pin a preferred thumbnail?
7. What should happen if an image file is corrupted, unsupported, or too large to display? No image size limit is currently specified.
8. When Cancel is used during creation, should images copied while editing be deleted immediately if no other item references them?

### Completion and visual details

9. When completed items are shown, should they remain interleaved by creation date or move to a separate section?
10. What visual treatment should communicate completion beyond the check control?
11. What exact colors, fonts, and effects from the concert reference should be carried into the app, and what accessibility contrast target is desired?

### Persistence and recovery

12. What should happen if `data.json` is malformed or partially corrupt? Should the app create backups before writes?
13. Should saves be atomic (write a temporary file and replace) to reduce corruption risk?
14. Should there be import/export or backup support in the first release?
15. Should the app watch for external edits to `data.json` or assume it is the sole writer?

## Technical investigation before implementation

- Confirm the current stable Wails v3 release and use its v3 documentation/API; pin an explicit version rather than relying on a moving `latest` tag. Verify exact release at implementation start: https://v3.wails.io/ and https://wails.io/status/.
- Inspect `C:\Users\ktkm2\Desktop\newprojs\task-time-tracker\task-time-tracker-web`, paying particular attention to top-level configuration files and the layout of its `web` folder. Align Wails v3 setup, generated bindings, Svelte/Vite scripts, folder structure, and main config files with it.
- Verify Wails v3 APIs for opening URLs, invoking Windows Explorer, clipboard image access, drag-and-drop, and resolving the executable path. Use Windows default browser behavior for web URLs.
- Prototype browser/file drag payloads in the target Wails WebView. Browser image drags and desktop folder drags can expose different payloads; do not assume a normal DOM drop event provides readable image bytes or an absolute folder path.
- Test the data directory beside the executable from a launch whose working directory differs from the executable directory. Confirm behavior for development builds and when Windows permissions prevent writing beside the executable.
- Define validation and safe storage rules for copied image names/paths, JSON writes, malformed records, and launch errors for unavailable folder paths.
- Inspect the visual reference directly and define a small token set (background, surfaces, text, accent, borders, focus, completed state) without borrowing its layout.

## Suggested implementation sequence

1. Inspect the reference project at `C:\Users\ktkm2\Desktop\newprojs\task-time-tracker\task-time-tracker-web`, especially its top-level configuration files and `web` folder layout; confirm Windows support targets and resolve the data-folder write-permission behavior.
2. Create the Wails v3 + Svelte/Vite skeleton using the reference project conventions, set the Go module/app name, and pin an explicit Wails version.
3. Implement typed Go models and a persistence/service layer for items and managed image files.
4. Implement the centred list, inline create/edit with Save/Cancel, completion toggle, collapsible items, and newest-first date ordering.
5. Implement image ingestion, image selectors, and keyboard-operable lightbox with full image files.
6. Implement URL and folder drag/click behavior on Windows, including error handling when a folder cannot be opened.
7. Apply the reference-derived color tokens and verify focus, contrast, and lightbox behavior.
8. Manually exercise persistence, drag/drop, links, folder launching, completion visibility, and launch from a non-default working directory.

## Handoff acceptance outline

An implementation is ready for review when a user can create an item inline, save or cancel it, preserve its context with description, links, images, and folder shortcuts, return later to the newest-first list, expand the item to inspect its attachments, view images in the lightbox, and mark items complete with the default completed-item filter behavior. The Windows app should reopen with its data intact in the folder beside the executable, regardless of its launch working directory, subject to the agreed write-permission constraint.
