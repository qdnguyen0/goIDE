/**
 * Terminal — xterm.js integration for streaming go run output.
 */
const Terminal = (() => {
  let term = null;
  let fitAddon = null;
  let ws = null;
  const btnRun = document.getElementById('btn-run');
  const btnStop = document.getElementById('btn-stop');
  const btnClear = document.getElementById('btn-clear-terminal');

  function init() {
    term = new window.Terminal({
      theme: {
        background: '#1e1e1e',
        foreground: '#cccccc',
        cursor: '#cccccc',
        red: '#f44747',
        green: '#608b4e',
        yellow: '#dcdcaa',
        blue: '#569cd6',
      },
      fontSize: 13,
      fontFamily: "'Cascadia Code', 'Fira Code', Menlo, monospace",
      cursorBlink: false,
      disableStdin: true,
      convertEol: true,
      scrollback: 5000,
    });

    fitAddon = new window.FitAddon.FitAddon();
    term.loadAddon(fitAddon);
    term.open(document.getElementById('terminal-container'));
    fitAddon.fit();

    term.writeln('\x1b[36mgoIDE Terminal\x1b[0m — Click "Run" to execute your Go program.\r\n');

    window.addEventListener('resize', () => fitAddon.fit());
    new ResizeObserver(() => fitAddon.fit()).observe(document.getElementById('terminal-panel'));

    btnRun.addEventListener('click', run);
    btnStop.addEventListener('click', stop);
    btnClear.addEventListener('click', () => { term.clear(); term.writeln('\x1b[2mCleared.\x1b[0m'); });
  }

  function connect() {
    const proto = location.protocol === 'https:' ? 'wss' : 'ws';
    ws = new WebSocket(`${proto}://${location.host}/ws/run`);
    ws.onopen = () => console.log('[Runner] Connected');
    ws.onmessage = (event) => {
      const msg = JSON.parse(event.data);
      switch (msg.type) {
        case 'stdout':
          term.write(msg.data);
          break;
        case 'stderr':
          term.write(`\x1b[31m${msg.data}\x1b[0m`);
          break;
        case 'exit':
          if (msg.data === '0') {
            term.writeln('\r\n\x1b[32m[Process exited successfully]\x1b[0m');
          } else {
            term.writeln(`\r\n\x1b[31m[Process exited: ${msg.data}]\x1b[0m`);
          }
          setRunning(false);
          break;
        case 'error':
          term.writeln(`\r\n\x1b[31m[Error: ${msg.data}]\x1b[0m`);
          setRunning(false);
          break;
      }
    };
    ws.onclose = () => {
      console.log('[Runner] Disconnected');
      setRunning(false);
    };
  }

  function run() {
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      connect();
      // Wait for connection then send
      const orig = ws.onopen;
      ws.onopen = () => {
        if (orig) orig();
        sendRun();
      };
    } else {
      sendRun();
    }
  }

  function sendRun() {
    const file = Editor.getCurrentFile();
    const target = file || '.';
    term.writeln(`\x1b[36m$ go run ${target}\x1b[0m`);
    ws.send(JSON.stringify({ action: 'run', file: file || '' }));
    setRunning(true);
  }

  function stop() {
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({ action: 'stop' }));
    }
    setRunning(false);
  }

  function setRunning(running) {
    btnRun.disabled = running;
    btnStop.disabled = !running;
  }

  return { init, run, stop };
})();
