/**
 * File Explorer — renders the project tree, handles file CRUD and context menus.
 */
const FileExplorer = (() => {
  const treeEl = document.getElementById('file-tree');
  let onFileSelect = null;
  let fileTree = [];

  function init(selectCallback) {
    onFileSelect = selectCallback;
    refresh();
    setupContextMenu();
  }

  async function refresh() {
    try {
      const resp = await fetch('/api/files');
      fileTree = await resp.json();
      render();
    } catch (err) {
      console.error('[FileExplorer] Refresh failed:', err);
    }
  }

  function render() {
    treeEl.innerHTML = '';
    if (!fileTree || fileTree.length === 0) {
      treeEl.innerHTML = '<div style="padding:12px;color:#666;font-size:12px">No files yet.</div>';
      return;
    }
    const frag = document.createDocumentFragment();
    renderNodes(frag, fileTree, 0);
    treeEl.appendChild(frag);
  }

  function renderNodes(parent, nodes, depth) {
    for (const node of nodes) {
      const item = document.createElement('div');
      item.className = 'tree-item';
      item.dataset.path = node.path;
      item.dataset.isDir = node.isDir;
      item.style.paddingLeft = `${8 + depth * 16}px`;

      const icon = document.createElement('span');
      icon.className = 'icon';
      if (node.isDir) {
        icon.textContent = node._expanded ? '\u25BC' : '\u25B6';
      } else {
        icon.textContent = getFileIcon(node.name);
      }

      const name = document.createElement('span');
      name.className = `name${node.isDir ? ' is-dir' : ''}`;
      name.textContent = node.name;

      item.appendChild(icon);
      item.appendChild(name);
      parent.appendChild(item);

      item.addEventListener('click', (e) => {
        e.stopPropagation();
        if (node.isDir) {
          node._expanded = !node._expanded;
          render();
        } else {
          treeEl.querySelectorAll('.tree-item').forEach(el => el.classList.remove('active'));
          item.classList.add('active');
          if (onFileSelect) onFileSelect(node.path);
        }
      });

      if (node.isDir && node.children) {
        if (node._expanded === undefined) node._expanded = true;
        if (node._expanded) {
          renderNodes(parent, node.children, depth + 1);
        }
      }
    }
  }

  function getFileIcon(name) {
    if (name.endsWith('.go')) return '\u{1F4E6}';
    if (name === 'go.mod' || name === 'go.sum') return '\u{1F4CB}';
    return '\u{1F4C4}';
  }

  function setupContextMenu() {
    let menu = null;
    treeEl.addEventListener('contextmenu', (e) => {
      e.preventDefault();
      removeMenu();
      const item = e.target.closest('.tree-item');
      const path = item ? item.dataset.path : '';
      const isDir = item ? item.dataset.isDir === 'true' : true;

      menu = document.createElement('div');
      menu.className = 'context-menu';
      menu.style.left = e.clientX + 'px';
      menu.style.top = e.clientY + 'px';

      const actions = [];
      if (isDir || !item) {
        actions.push({ label: 'New File', fn: () => promptNewFile(path) });
        actions.push({ label: 'New Folder', fn: () => promptNewFolder(path) });
      }
      if (item) {
        actions.push({ label: 'Rename', fn: () => promptRename(path) });
        actions.push({ label: 'Delete', fn: () => deleteItem(path) });
      }

      for (const a of actions) {
        const el = document.createElement('div');
        el.className = 'context-menu-item';
        el.textContent = a.label;
        el.addEventListener('click', () => { removeMenu(); a.fn(); });
        menu.appendChild(el);
      }
      document.body.appendChild(menu);
    });
    document.addEventListener('click', removeMenu);
    function removeMenu() { if (menu) { menu.remove(); menu = null; } }
  }

  async function promptNewFile(dir) {
    const name = prompt('File name:');
    if (!name) return;
    const path = dir ? `${dir}/${name}` : name;
    await fetch('/api/files/write', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ path, content: '' }),
    });
    await refresh();
    if (onFileSelect) onFileSelect(path);
  }

  async function promptNewFolder(dir) {
    const name = prompt('Folder name:');
    if (!name) return;
    const path = dir ? `${dir}/${name}` : name;
    await fetch('/api/files/mkdir', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ path }),
    });
    await refresh();
  }

  async function promptRename(oldPath) {
    const newName = prompt('New name:', oldPath.split('/').pop());
    if (!newName) return;
    const parts = oldPath.split('/');
    parts[parts.length - 1] = newName;
    await fetch('/api/files/rename', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ oldPath, newPath: parts.join('/') }),
    });
    await refresh();
  }

  async function deleteItem(path) {
    if (!confirm(`Delete "${path}"?`)) return;
    await fetch('/api/files/delete', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ path }),
    });
    await refresh();
  }

  return { init, refresh };
})();
