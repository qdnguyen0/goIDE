/**
 * Editor — Monaco editor setup with LSP integration (hover, go-to-definition, completion).
 */
const Editor = (() => {
  let monacoEditor = null;
  let currentFile = null;
  let currentUri = null;
  let docVersion = 0;
  const openTabs = new Map(); // path → { model, viewState, modified }
  const tabBar = document.getElementById('tab-bar');
  const statusEl = document.getElementById('current-file');
  const saveStatusEl = document.getElementById('save-status');
  let saveTimeout = null;

  function init() {
    require.config({ paths: { vs: 'https://cdn.jsdelivr.net/npm/monaco-editor@0.45.0/min/vs' } });
    require(['vs/editor/editor.main'], (monaco) => {
      monacoEditor = monaco.editor.create(document.getElementById('editor-container'), {
        value: '// Open a file from the explorer to start editing\n',
        language: 'go',
        theme: 'vs-dark',
        automaticLayout: true,
        minimap: { enabled: false },
        fontSize: 14,
        fontFamily: "'Cascadia Code', 'Fira Code', Menlo, monospace",
        fontLigatures: true,
        scrollBeyondLastLine: false,
        renderWhitespace: 'selection',
        tabSize: 4,
        insertSpaces: false,
        wordWrap: 'off',
      });

      // Save on Ctrl+S / Cmd+S
      monacoEditor.addCommand(monaco.KeyMod.CtrlCmd | monaco.KeyCode.KeyS, () => saveCurrentFile());

      // Go to Definition on Ctrl+Click / Cmd+Click
      monacoEditor.addCommand(monaco.KeyMod.CtrlCmd | monaco.KeyCode.F12, () => goToDefinition());

      // Auto-save on change (debounced)
      monacoEditor.onDidChangeModelContent(() => {
        if (!currentFile) return;
        const tab = openTabs.get(currentFile);
        if (tab) tab.modified = true;
        renderTabs();
        docVersion++;
        LSPClient.didChange(currentUri, docVersion, monacoEditor.getValue());

        clearTimeout(saveTimeout);
        saveTimeout = setTimeout(() => saveCurrentFile(), 2000);
      });

      // Hover provider — delegates to LSP
      monaco.languages.registerHoverProvider('go', {
        provideHover: async (model, position) => {
          if (!currentUri) return null;
          try {
            const result = await LSPClient.hover(currentUri, position.lineNumber - 1, position.column - 1);
            if (!result || !result.contents) return null;
            const value = typeof result.contents === 'string'
              ? result.contents
              : result.contents.value || JSON.stringify(result.contents);
            return {
              range: result.range ? new monaco.Range(
                result.range.start.line + 1, result.range.start.character + 1,
                result.range.end.line + 1, result.range.end.character + 1,
              ) : undefined,
              contents: [{ value: '```go\n' + value + '\n```' }],
            };
          } catch { return null; }
        },
      });

      // Completion provider — delegates to LSP
      monaco.languages.registerCompletionItemProvider('go', {
        triggerCharacters: ['.'],
        provideCompletionItems: async (model, position) => {
          if (!currentUri) return { suggestions: [] };
          try {
            const result = await LSPClient.completion(currentUri, position.lineNumber - 1, position.column - 1);
            if (!result) return { suggestions: [] };
            const items = result.items || result;
            return {
              suggestions: items.map((item) => ({
                label: item.label,
                kind: mapCompletionKind(monaco, item.kind),
                insertText: item.textEdit ? item.textEdit.newText : (item.insertText || item.label),
                detail: item.detail || '',
                documentation: item.documentation ? { value: item.documentation.value || item.documentation } : undefined,
              })),
            };
          } catch { return { suggestions: [] }; }
        },
      });

      // Definition provider
      monaco.languages.registerDefinitionProvider('go', {
        provideDefinition: async (model, position) => {
          if (!currentUri) return null;
          try {
            const result = await LSPClient.definition(currentUri, position.lineNumber - 1, position.column - 1);
            if (!result) return null;
            const locs = Array.isArray(result) ? result : [result];
            return locs.map((loc) => ({
              uri: monaco.Uri.parse(loc.uri),
              range: new monaco.Range(
                loc.range.start.line + 1, loc.range.start.character + 1,
                loc.range.end.line + 1, loc.range.end.character + 1,
              ),
            }));
          } catch { return null; }
        },
      });

      // Diagnostics from LSP
      LSPClient.onNotification('textDocument/publishDiagnostics', (params) => {
        if (!params.uri.startsWith('file://')) return;
        const markers = params.diagnostics.map((d) => ({
          severity: mapSeverity(monaco, d.severity),
          message: d.message,
          startLineNumber: d.range.start.line + 1,
          startColumn: d.range.start.character + 1,
          endLineNumber: d.range.end.line + 1,
          endColumn: d.range.end.character + 1,
          source: d.source || 'gopls',
        }));
        // Find matching model
        for (const [, tab] of openTabs) {
          if (tab.model.uri.toString() === params.uri) {
            monaco.editor.setModelMarkers(tab.model, 'gopls', markers);
            break;
          }
        }
      });

      // Keyboard shortcut: Ctrl+Shift+B → Run
      monacoEditor.addCommand(monaco.KeyMod.CtrlCmd | monaco.KeyMod.Shift | monaco.KeyCode.KeyB, () => {
        Terminal.run();
      });
    });
  }

  async function openFile(path) {
    // Save view state of current file
    if (currentFile && openTabs.has(currentFile)) {
      openTabs.get(currentFile).viewState = monacoEditor.saveViewState();
    }

    if (openTabs.has(path)) {
      activateTab(path);
      return;
    }

    try {
      const resp = await fetch(`/api/files/read?path=${encodeURIComponent(path)}`);
      const content = await resp.text();
      const uri = LSPClient.fileUri(path);

      const monaco = window.require('vs/editor/editor.main');
      const model = monaco.editor.createModel(content, 'go', monaco.Uri.parse(uri));

      openTabs.set(path, { model, viewState: null, modified: false });
      renderTabs();
      activateTab(path);

      LSPClient.didOpen(uri, content);
    } catch (err) {
      console.error('[Editor] Failed to open:', err);
    }
  }

  function activateTab(path) {
    const tab = openTabs.get(path);
    if (!tab) return;
    currentFile = path;
    currentUri = LSPClient.fileUri(path);
    docVersion = 0;
    monacoEditor.setModel(tab.model);
    if (tab.viewState) monacoEditor.restoreViewState(tab.viewState);
    monacoEditor.focus();
    statusEl.textContent = path;
    renderTabs();
  }

  function closeTab(path) {
    const tab = openTabs.get(path);
    if (!tab) return;
    LSPClient.didClose(LSPClient.fileUri(path));
    tab.model.dispose();
    openTabs.delete(path);

    if (currentFile === path) {
      const remaining = [...openTabs.keys()];
      if (remaining.length > 0) {
        activateTab(remaining[remaining.length - 1]);
      } else {
        currentFile = null;
        currentUri = null;
        statusEl.textContent = 'No file open';
        const monaco = window.require('vs/editor/editor.main');
        monacoEditor.setModel(monaco.editor.createModel('// Open a file from the explorer\n', 'go'));
      }
    }
    renderTabs();
  }

  function renderTabs() {
    tabBar.innerHTML = '';
    for (const [path, tab] of openTabs) {
      const el = document.createElement('div');
      el.className = `tab${path === currentFile ? ' active' : ''}`;
      const nameSpan = document.createElement('span');
      nameSpan.textContent = (tab.modified ? '\u25CF ' : '') + path.split('/').pop();
      if (tab.modified) nameSpan.classList.add('modified');
      const closeBtn = document.createElement('button');
      closeBtn.className = 'close-btn';
      closeBtn.textContent = '\u00D7';
      closeBtn.addEventListener('click', (e) => { e.stopPropagation(); closeTab(path); });
      el.appendChild(nameSpan);
      el.appendChild(closeBtn);
      el.addEventListener('click', () => activateTab(path));
      tabBar.appendChild(el);
    }
  }

  async function saveCurrentFile() {
    if (!currentFile) return;
    const content = monacoEditor.getValue();
    try {
      await fetch('/api/files/write', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ path: currentFile, content }),
      });
      const tab = openTabs.get(currentFile);
      if (tab) tab.modified = false;
      renderTabs();
      LSPClient.didSave(currentUri);
      saveStatusEl.textContent = 'Saved';
      setTimeout(() => { saveStatusEl.textContent = ''; }, 2000);
    } catch (err) {
      saveStatusEl.textContent = 'Save failed!';
      console.error('[Editor] Save failed:', err);
    }
  }

  function goToDefinition() {
    if (!monacoEditor) return;
    monacoEditor.getAction('editor.action.revealDefinition')?.run();
  }

  function mapCompletionKind(monaco, kind) {
    const map = {
      1: monaco.languages.CompletionItemKind.Text,
      2: monaco.languages.CompletionItemKind.Method,
      3: monaco.languages.CompletionItemKind.Function,
      4: monaco.languages.CompletionItemKind.Constructor,
      5: monaco.languages.CompletionItemKind.Field,
      6: monaco.languages.CompletionItemKind.Variable,
      7: monaco.languages.CompletionItemKind.Class,
      8: monaco.languages.CompletionItemKind.Interface,
      9: monaco.languages.CompletionItemKind.Module,
    };
    return map[kind] || monaco.languages.CompletionItemKind.Text;
  }

  function mapSeverity(monaco, sev) {
    const map = { 1: monaco.MarkerSeverity.Error, 2: monaco.MarkerSeverity.Warning, 3: monaco.MarkerSeverity.Info, 4: monaco.MarkerSeverity.Hint };
    return map[sev] || monaco.MarkerSeverity.Info;
  }

  return { init, openFile, closeTab, saveCurrentFile, getCurrentFile: () => currentFile };
})();
