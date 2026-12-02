document.addEventListener('DOMContentLoaded', () => {
  const studio = document.getElementById('studio');
  if (!studio) return;

  const tablist = studio.querySelector('[data-scene-tabs]');
  const tabs = [...tablist.querySelectorAll('a[href]')];
  const panels = tabs.map((tab) => document.getElementById(tab.hash.slice(1)));
  const toggle = studio.querySelector('#tour-toggle');
  const replay = studio.querySelector('#tour-replay');
  const label = toggle.querySelector('[data-tour-label]');
  const labels = { idle: '播放导览', playing: '暂停导览', paused: '继续导览', ended: '重播导览' };
  const dwell = 4000;
  let current = -1;
  let remaining = dwell;
  let deadline;
  let timer;

  const visibility = window.IntersectionObserver && new IntersectionObserver(([entry]) => {
    if (!entry.isIntersecting) pause();
  });

  function show(index) {
    if (current === index) return;
    current = index;
    remaining = dwell;
    tabs.forEach((tab, i) => {
      const selected = i === current;
      tab.setAttribute('aria-selected', String(selected));
      tab.tabIndex = selected ? 0 : -1;
      panels[i].hidden = !selected;
    });
  }

  function setState(state) {
    toggle.dataset.state = state;
    label.textContent = labels[state];
    const canRestart = state === 'playing' || state === 'paused';
    if (!canRestart && document.activeElement === replay) toggle.focus({preventScroll: true});
    replay.hidden = !canRestart;
    if (state === 'playing') visibility?.observe(studio);
    else visibility?.disconnect();
  }

  function pause() {
    if (toggle.dataset.state !== 'playing') return;
    clearTimeout(timer);
    remaining = Math.max(0, deadline - performance.now());
    setState('paused');
  }

  function visit(index) {
    pause();
    if (index !== current && toggle.dataset.state !== 'idle') {
      setState(index === tabs.length - 1 ? 'ended' : 'paused');
    }
    show(index);
  }

  function writeHash(replace) {
    const hash = tabs[current].hash;
    if (location.hash === hash) return;
    try {
      if (replace) history.replaceState(history.state, '', hash);
      else history.pushState(null, '', hash);
    } catch {
      if (!replace) location.hash = hash;
    }
  }

  function schedule() {
    deadline = performance.now() + remaining;
    timer = setTimeout(() => {
      show(current + 1);
      writeHash(true);
      if (current === tabs.length - 1) setState('ended');
      else schedule();
    }, remaining);
  }

  function play(restart) {
    clearTimeout(timer);
    if (restart) {
      show(0);
      remaining = dwell;
      writeHash(true);
    }
    setState('playing');
    schedule();
  }

  tablist.setAttribute('role', 'tablist');
  tabs.forEach((tab, i) => {
    tab.setAttribute('role', 'tab');
    tab.setAttribute('aria-controls', panels[i].id);
    panels[i].setAttribute('role', 'tabpanel');
    panels[i].setAttribute('aria-labelledby', tab.id);
    panels[i].tabIndex = 0;
  });

  function targetForHash(hash) {
    if (!hash) return null;
    try {
      return document.getElementById(decodeURIComponent(hash.slice(1)));
    } catch {
      return null;
    }
  }

  function followLocation() {
    const atStudio = location.hash === '#studio';
    const hash = atStudio ? history.state?.myechoScene : location.hash;
    const target = targetForHash(hash);
    const index = panels.indexOf(target?.closest('[data-scene]'));
    if (index >= 0) {
      const wasHidden = panels[index].hidden;
      visit(index);
      if (wasHidden && !atStudio && target !== panels[index]) target.scrollIntoView();
    }
    else if (!location.hash) visit(0);
    else {
      pause();
      if (atStudio) {
        // A visit to the whole studio keeps its current scene on reload or Back.
        try {
          history.replaceState({ ...history.state, myechoScene: tabs[current].hash }, '');
        } catch { /* The visible scene still works when session history is restricted. */ }
      }
    }
  }

  // Reveal the destination before the native jump or the editor's focus handler.
  document.addEventListener('click', (event) => {
    if (event.defaultPrevented || event.button !== 0 || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
    const link = event.target.closest?.('a[href^="#"]');
    if (!link || (link.target && link.target !== '_self') || link.hasAttribute('download')) return;
    const index = panels.indexOf(targetForHash(link.hash)?.closest('[data-scene]'));
    if (index < 0) return;
    visit(index);
    if (link === tabs[index]) {
      event.preventDefault();
      writeHash(false);
    }
  }, true);

  tablist.addEventListener('keydown', (event) => {
    if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
    const index = tabs.indexOf(event.target);
    if (index < 0) return;
    let next;
    switch (event.key) {
      case 'Home': next = 0; break;
      case 'End': next = tabs.length - 1; break;
      case 'ArrowLeft': next = (index + tabs.length - 1) % tabs.length; break;
      case 'ArrowRight': next = (index + 1) % tabs.length; break;
      case ' ': next = index; break;
      default: return;
    }
    event.preventDefault();
    visit(next);
    writeHash(false);
    tabs[next].focus();
  });

  for (const type of ['focusin', 'pointerdown', 'click', 'input', 'change']) {
    studio.addEventListener(type, (event) => {
      if (!toggle.contains(event.target) && !replay.contains(event.target)) pause();
    });
  }
  studio.addEventListener('wheel', pause, {passive: true});
  toggle.addEventListener('click', () => {
    if (toggle.dataset.state === 'playing') pause();
    else play(toggle.dataset.state !== 'paused');
  });
  replay.addEventListener('click', () => play(true));
  document.addEventListener('visibilitychange', () => { if (document.hidden) pause(); });
  window.addEventListener('blur', pause);
  window.addEventListener('pagehide', pause);
  window.addEventListener('popstate', followLocation);
  window.addEventListener('hashchange', followLocation);

  setState('idle');
  show(0);
  followLocation();
  toggle.hidden = false;
  studio.dataset.ready = 'true';
});
