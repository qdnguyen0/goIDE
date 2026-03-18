/**
 * App — main orchestrator. Wires up all components.
 */
(function () {
  'use strict';

  // Initialize all components
  window.addEventListener('DOMContentLoaded', () => {
    Editor.init();
    Terminal.init();
    FileExplorer.init((path) => Editor.openFile(path));
    LSPClient.connect();
    setupSidebarResize();
    setupTerminalResize();
    setupDragAndDrop();
    setupToolbarButtons();
    setupKeyboardShortcuts();
  });

  // Sidebar resize
  function setupSidebarResize() {
    const handle = document.getElementById('sidebar-resize');
    const sidebar = document.getElementById('sidebar');
    let dragging = false;

    handle.addEventListener('mousedown', (e) => {
      dragging = true;
      e.preventDefault();
    });

    document.addEventListener('mousemove', (e) => {
      if (!dragging) return;
      const width = Math.max(140, Math.min(500, e.clientX));
      sidebar.style.width = width + 'px';
    });

    document.addEventListener('mouseup', () => { dragging = false; });
  }

  // Terminal resize
  function setupTerminalResize() {
    const handle = document.getElementById('terminal-resize');
    const panel = document.getElementById('terminal-panel');
    let dragging = false;

    handle.addEventListener('mousedown', (e) => {
      dragging = true;
      e.preventDefault();
    });

    document.addEventListener('mousemove', (e) => {
      if (!dragging) return;
      const editorPanel = document.getElementById('editor-panel');
      const rect = editorPanel.getBoundingClientRect();
      const height = Math.max(80, Math.min(600, rect.bottom - e.clientY));
      panel.style.height = height + 'px';
    });

    document.addEventListener('mouseup', () => { dragging = false; });
  }

  // Drag-and-drop file upload
  function setupDragAndDrop() {
    const overlay = document.getElementById('drop-overlay');
    let dragCounter = 0;

    document.addEventListener('dragenter', (e) => {
      e.preventDefault();
      dragCounter++;
      overlay.classList.remove('hidden');
    });

    document.addEventListener('dragleave', (e) => {
      e.preventDefault();
      dragCounter--;
      if (dragCounter <= 0) {
        dragCounter = 0;
        overlay.classList.add('hidden');
      }
    });

    document.addEventListener('dragover', (e) => e.preventDefault());

    document.addEventListener('drop', async (e) => {
      e.preventDefault();
      dragCounter = 0;
      overlay.classList.add('hidden');

      const formData = new FormData();
      const items = e.dataTransfer.items;

      if (items) {
        // Use webkitGetAsEntry for folder support
        const entries = [];
        for (const item of items) {
          const entry = item.webkitGetAsEntry?.();
          if (entry) entries.push(entry);
        }

        if (entries.length > 0) {
          const files = await readAllEntries(entries);
          for (const { path, file } of files) {
            formData.append('files', file, path);
          }
        }
      } else {
        for (const file of e.dataTransfer.files) {
          formData.append('files', file, file.name);
        }
      }

      try {
        await fetch('/api/upload', { method: 'POST', body: formData });
        FileExplorer.refresh();
      } catch (err) {
        console.error('[Upload] Failed:', err);
      }
    });
  }

  // Recursively read directory entries from drag-and-drop
  async function readAllEntries(entries) {
    const results = [];
    async function processEntry(entry, basePath) {
      if (entry.isFile) {
        const file = await new Promise((resolve) => entry.file(resolve));
        results.push({ path: basePath + entry.name, file });
      } else if (entry.isDirectory) {
        const reader = entry.createReader();
        const children = await new Promise((resolve) => reader.readEntries(resolve));
        for (const child of children) {
          await processEntry(child, basePath + entry.name + '/');
        }
      }
    }
    for (const entry of entries) {
      await processEntry(entry, '');
    }
    return results;
  }

  // Toolbar buttons
  function setupToolbarButtons() {
    document.getElementById('btn-upload').addEventListener('click', () => {
      const input = document.createElement('input');
      input.type = 'file';
      input.multiple = true;
      input.webkitdirectory = true;
      input.style.display = 'none';
      document.body.appendChild(input);
      input.addEventListener('change', async () => {
        const formData = new FormData();
        for (const file of input.files) {
          formData.append('files', file, file.webkitRelativePath || file.name);
        }
        try {
          await fetch('/api/upload', { method: 'POST', body: formData });
          FileExplorer.refresh();
        } catch (err) {
          console.error('[Upload] Failed:', err);
        }
        input.remove();
      });
      input.click();
    });

    document.getElementById('btn-new-file').addEventListener('click', async () => {
      const name = prompt('File name:');
      if (!name) return;
      await fetch('/api/files/write', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ path: name, content: '' }),
      });
      FileExplorer.refresh();
      Editor.openFile(name);
    });

    document.getElementById('btn-new-folder').addEventListener('click', async () => {
      const name = prompt('Folder name:');
      if (!name) return;
      await fetch('/api/files/mkdir', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ path: name }),
      });
      FileExplorer.refresh();
    });

    document.getElementById('btn-refresh').addEventListener('click', () => FileExplorer.refresh());
  }

  // Global keyboard shortcuts
  function setupKeyboardShortcuts() {
    document.addEventListener('keydown', (e) => {
      // Ctrl+Shift+B → Run
      if ((e.ctrlKey || e.metaKey) && e.shiftKey && e.key === 'B') {
        e.preventDefault();
        Terminal.run();
      }
      // Ctrl+S → Save
      if ((e.ctrlKey || e.metaKey) && e.key === 's') {
        e.preventDefault();
        Editor.saveCurrentFile();
      }
    });
  }
})();
