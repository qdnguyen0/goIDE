/**
 * LSP Client — WebSocket bridge to the gopls proxy.
 * Sends/receives JSON-RPC 2.0 messages.
 */
const LSPClient = (() => {
  let ws = null;
  let requestId = 0;
  let rootUri = 'file:///workspace'; // fetched from server at connect time
  const pending = new Map();
  const notificationHandlers = new Map();

  async function connect() {
    // Fetch the real workspace path from the server
    try {
      const resp = await fetch('/api/workspace');
      const data = await resp.json();
      rootUri = data.rootUri;
    } catch (err) {
      console.warn('[LSP] Could not fetch workspace info, using default');
    }

    const proto = location.protocol === 'https:' ? 'wss' : 'ws';
    ws = new WebSocket(`${proto}://${location.host}/ws/lsp`);

    ws.onopen = () => {
      console.log('[LSP] Connected');
      initialize();
    };

    ws.onmessage = (event) => {
      const msg = JSON.parse(event.data);
      if (msg.error && !msg.id) {
        console.error('[LSP] Server error:', msg.error);
        return;
      }
      if (msg.id !== undefined && pending.has(msg.id)) {
        const { resolve, reject } = pending.get(msg.id);
        pending.delete(msg.id);
        if (msg.error) reject(msg.error);
        else resolve(msg.result);
        return;
      }
      if (msg.method) {
        const handler = notificationHandlers.get(msg.method);
        if (handler) handler(msg.params);
      }
    };

    ws.onclose = () => {
      console.log('[LSP] Disconnected, reconnecting in 3s...');
      setTimeout(connect, 3000);
    };
  }

  function send(method, params) {
    const id = ++requestId;
    return new Promise((resolve, reject) => {
      pending.set(id, { resolve, reject });
      ws.send(JSON.stringify({ jsonrpc: '2.0', id, method, params }));
    });
  }

  function notify(method, params) {
    ws.send(JSON.stringify({ jsonrpc: '2.0', method, params }));
  }

  function onNotification(method, callback) {
    notificationHandlers.set(method, callback);
  }

  async function initialize() {
    try {
      await send('initialize', {
        processId: null,
        capabilities: {
          textDocument: {
            completion: { completionItem: { snippetSupport: true } },
            hover: { contentFormat: ['markdown', 'plaintext'] },
            definition: {},
            publishDiagnostics: { relatedInformation: true },
            synchronization: { didSave: true },
          },
          workspace: { workspaceFolders: true },
        },
        rootUri: rootUri,
        workspaceFolders: [{ uri: rootUri, name: 'workspace' }],
      });
      notify('initialized', {});
      console.log('[LSP] Initialized');
    } catch (err) {
      console.error('[LSP] Init failed:', err);
    }
  }

  function didOpen(uri, content) {
    notify('textDocument/didOpen', {
      textDocument: { uri, languageId: 'go', version: 1, text: content },
    });
  }

  function didChange(uri, version, content) {
    notify('textDocument/didChange', {
      textDocument: { uri, version },
      contentChanges: [{ text: content }],
    });
  }

  function didSave(uri) {
    notify('textDocument/didSave', { textDocument: { uri } });
  }

  function didClose(uri) {
    notify('textDocument/didClose', { textDocument: { uri } });
  }

  async function hover(uri, line, character) {
    return send('textDocument/hover', {
      textDocument: { uri }, position: { line, character },
    });
  }

  async function definition(uri, line, character) {
    return send('textDocument/definition', {
      textDocument: { uri }, position: { line, character },
    });
  }

  async function completion(uri, line, character) {
    return send('textDocument/completion', {
      textDocument: { uri }, position: { line, character },
    });
  }

  function fileUri(path) {
    return rootUri + '/' + path;
  }

  return {
    connect, send, notify, onNotification, fileUri,
    didOpen, didChange, didSave, didClose,
    hover, definition, completion,
  };
})();
