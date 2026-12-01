document.addEventListener('DOMContentLoaded', () => {
  const workbench = document.getElementById('ed-workbench');
  if (!workbench) return;

  const source = document.getElementById('ed-source');
  const title = document.getElementById('ed-article-title');
  const rendered = document.getElementById('demo-rendered');
  const reset = document.getElementById('ed-reset');
  const feedback = document.getElementById('ed-feedback');
  const storage = document.getElementById('ed-storage');
  const conflict = document.getElementById('ed-conflict');
  const recover = document.getElementById('ed-recover');
  const switches = document.getElementById('ed-switch');
  const viewButtons = switches.querySelectorAll('[data-ed-view]');
  const draftKey = 'myecho.website.writing.v1';
  const copiesKey = draftKey + '.local-copies';
  const writer = Math.random().toString(36).slice(2);
  const savedStatus = storage.textContent;
  const transientStatus = '仅在本页保留，刷新会清空';
  const sample = source.defaultValue;
  let previousDraft = null;
  let shared = readRecord(null);
  let lastWritten = null;
  let revision = 0;
  let copies = [];
  let composing = false;
  let compositionTimer;

  function readRecord(raw) {
    if (raw?.startsWith('{"id":')) {
      try {
        const record = JSON.parse(raw);
        if (typeof record.id === 'string' && typeof record.text === 'string') return record;
      } catch { /* Plain-text drafts can start with a brace. */ }
    }
    return { id: null, parent: null, text: raw ?? sample };
  }

  function saveCopies() {
    conflict.hidden = !copies.length;
    try {
      if (copies.length) window.sessionStorage.setItem(copiesKey, JSON.stringify(copies));
      else window.sessionStorage.removeItem(copiesKey);
    } catch {
      document.getElementById('ed-conflict-note').textContent = '本页还有一份修改，刷新或关闭前可以找回。';
    }
  }

  function keepCopy(text) {
    if (!copies.includes(text)) copies.push(text);
    saveCopies();
    feedback.textContent = '发现同时修改，已保留本页草稿。';
  }

  function receive(record) {
    shared = record;
    lastWritten = null;
    previousDraft = null;
    if (source.value !== record.text) source.value = record.text;
  }

  function appendInline(parent, text) {
    const parts = text.split(/(\*\*[^*\n]+\*\*|__[^_\n]+__)/);
    parts.forEach((part, index) => {
      if (index % 2 === 0) {
        parent.append(part);
      } else {
        const strong = document.createElement('strong');
        strong.textContent = part.slice(2, -2);
        parent.append(strong);
      }
    });
  }

  function render() {
    const fragment = document.createDocumentFragment();
    let firstLine = true;
    let headingText = '';
    let block = null;

    function startBlock(tag) {
      block = document.createElement(tag);
      fragment.append(block);
    }

    for (const rawLine of source.value.split(/\r\n?|\n/)) {
      const line = rawLine.trim();
      if (!line) {
        block = null;
        continue;
      }
      const heading = /^(#{1,6})(?:\s+(.*))?$/.exec(line);
      const isTitle = firstLine && heading?.[1] === '#';
      firstLine = false;
      if (heading) {
        const text = (heading[2] || '').replace(/(?:^|\s+)#+$/, '');
        if (isTitle) {
          headingText = text;
        } else if (text) {
          // The article title is an h3 on this page.
          const level = Math.min(6, Math.max(4, heading[1].length + 2));
          startBlock('h' + level);
          appendInline(block, text);
        }
        block = null;
        continue;
      }

      const list = /^(?:([-+*])|(\d{1,9})[.)])\s+(.+)$/.exec(line);
      if (list) {
        const tag = list[1] ? 'ul' : 'ol';
        if (block?.localName !== tag) {
          startBlock(tag);
          if (tag === 'ol' && Number(list[2]) !== 1) block.start = Number(list[2]);
        }
        const item = document.createElement('li');
        appendInline(item, list[3]);
        block.append(item);
        continue;
      }

      const quote = /^>\s?(.*)$/.exec(line);
      const tag = quote ? 'blockquote' : 'p';
      const text = quote ? quote[1] : line;
      if (!text) {
        block = null;
        continue;
      }
      if (block?.localName === tag) block.append('\n');
      else startBlock(tag);
      appendInline(block, text);
    }

    title.replaceChildren();
    appendInline(title, headingText || '未命名手记');
    rendered.replaceChildren(fragment);
    rendered.dataset.empty = String(!rendered.childElementCount);
    document.dispatchEvent(new Event('myecho:preview-updated'));
  }

  function save() {
    try {
      const latest = readRecord(window.localStorage.getItem(draftKey));
      storage.textContent = savedStatus;
      if (source.value === latest.text) {
        shared = latest;
        return;
      }
      if (latest.id !== shared.id || latest.text !== shared.text) {
        if (source.value !== shared.text) keepCopy(source.value);
        receive(latest);
        return;
      }
      const next = { id: writer + '.' + ++revision, parent: shared.id, text: source.value };
      window.localStorage.setItem(draftKey, JSON.stringify(next));
      shared = next;
      lastWritten = next.id;
    } catch {
      storage.textContent = transientStatus;
    }
  }

  function update() {
    render();
    reset.textContent = previousDraft === null ? '恢复示例' : '撤销恢复';
    reset.disabled = previousDraft === null && source.value === sample;
    reset.hidden = reset.disabled;
  }

  function setView(view) {
    workbench.dataset.view = view;
    for (const button of viewButtons) {
      button.setAttribute('aria-pressed', String(button.dataset.edView === view));
    }
  }

  try {
    receive(readRecord(window.localStorage.getItem(draftKey)));
  } catch {
    storage.textContent = transientStatus;
  }

  try {
    const saved = JSON.parse(window.sessionStorage.getItem(copiesKey));
    if (Array.isArray(saved)) copies = saved.filter((text) => typeof text === 'string');
  } catch { /* The shared draft also works without per-tab storage. */ }
  conflict.hidden = !copies.length;

  window.addEventListener('storage', (event) => {
    if (composing || (event.key !== draftKey && event.key !== null)) return;
    try {
      if (event.storageArea !== window.localStorage) return;
      const latest = readRecord(window.localStorage.getItem(draftKey));
      if (latest.id === shared.id && latest.text === shared.text) return;
      const incoming = readRecord(event.newValue);
      const prior = readRecord(event.oldValue);
      // Two writers can read the same parent before either write becomes visible.
      const fork = lastWritten !== null && incoming.id !== null && incoming.id !== shared.id &&
        (incoming.parent === shared.parent || (prior.id === shared.id && incoming.parent !== shared.id));
      if (source.value !== latest.text && (source.value !== shared.text || fork)) keepCopy(source.value);
      receive(latest);
      update();
    } catch {
      storage.textContent = transientStatus;
    }
  });

  function inputChanged(event) {
    previousDraft = null;
    feedback.textContent = '';
    if (!composing && !event?.isComposing) save();
    update();
  }
  source.addEventListener('input', inputChanged);
  source.addEventListener('compositionstart', () => {
    window.clearTimeout(compositionTimer);
    composing = true;
  });
  source.addEventListener('compositionend', () => {
    // Browsers deliver the final input on different sides of compositionend.
    compositionTimer = window.setTimeout(() => {
      composing = false;
      inputChanged();
    }, 0);
  });
  reset.addEventListener('click', () => {
    if (previousDraft === null) {
      previousDraft = source.value;
      source.value = sample;
      feedback.textContent = '已恢复示例，可以撤销。';
    } else {
      source.value = previousDraft;
      previousDraft = null;
      feedback.textContent = '已还原你的草稿。';
    }
    save();
    update();
  });
  recover.addEventListener('click', () => {
    if (!copies.length) return;
    previousDraft = source.value;
    source.value = copies.pop();
    saveCopies();
    feedback.textContent = '已找回本页草稿，可以撤销。';
    save();
    update();
  });
  for (const button of viewButtons) {
    button.addEventListener('click', () => setView(button.dataset.edView));
  }
  update();
  workbench.dataset.ready = 'true';
  switches.hidden = false;
  document.getElementById('ed-write-pane').hidden = false;
  document.getElementById('ed-controls').hidden = false;
  document.getElementById('ed-intro-copy').textContent = '改写下方的 Markdown，即时预览标题、段落、列表、粗体和引用。';

  const heroLink = document.querySelector('a[data-start-writing][href="#experience"]');
  if (heroLink) {
    const label = heroLink.querySelector('[data-start-writing-label]') || heroLink;
    label.textContent = '试写一段';
  }
  document.addEventListener('click', (event) => {
    const trigger = event.target.closest?.('a[data-start-writing], a[data-resume-writing]');
    if (trigger?.getAttribute('href') !== '#experience' || event.defaultPrevented || event.button !== 0 ||
        event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
    event.preventDefault();
    setView('write');
    if (window.location.hash !== trigger.hash) {
      try {
        window.history.pushState(null, '', trigger.hash);
      } catch {
        window.location.hash = trigger.hash;
      }
    }
    document.getElementById('experience').scrollIntoView({ block: 'start' });
    source.focus({ preventScroll: true });
  });
});
