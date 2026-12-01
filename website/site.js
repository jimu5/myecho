document.addEventListener('DOMContentLoaded', () => {
  const isPlainClick = (event) => event.button === 0 && !event.defaultPrevented
    && !event.metaKey && !event.ctrlKey && !event.shiftKey && !event.altKey;

  const header = document.getElementById('site-header');
  const menu = header?.querySelector('#menu-toggle');
  const nav = header?.querySelector('#site-nav');

  if (menu && nav) {
    const mobile = window.matchMedia('(max-width: 760px)');
    const setMenuOpen = (open) => {
      header.classList.toggle('menu-open', open);
      menu.setAttribute('aria-expanded', String(open));
      menu.setAttribute('aria-label', open ? '关闭导航菜单' : '打开导航菜单');
    };

    menu.setAttribute('aria-controls', nav.id);
    setMenuOpen(false);
    menu.hidden = false;
    document.documentElement.classList.add('enhanced');
    menu.addEventListener('click', () => {
      setMenuOpen(mobile.matches && !header.classList.contains('menu-open'));
    });
    nav.addEventListener('click', (event) => {
      if (event.target.closest('a[href]')) setMenuOpen(false);
    });
    document.addEventListener('keydown', (event) => {
      if (event.key === 'Escape' && header.classList.contains('menu-open')) {
        const focusInHeader = header.contains(document.activeElement);
        setMenuOpen(false);
        if (focusInHeader) menu.focus();
      }
    });
    mobile.addEventListener('change', (event) => {
      if (!event.matches) setMenuOpen(false);
    });
  }

  const tabList = document.querySelector('[data-demo-tabs]');
  const tabs = Array.from(tabList?.querySelectorAll('a[data-demo-tab]') || []);
  const panels = tabs.map((tab) => document.getElementById(tab.hash.slice(1)));

  if (tabs.length && panels.every((panel) => panel?.hasAttribute('data-demo-panel'))) {
    const selectTab = (index) => {
      tabs.forEach((tab, position) => {
        const selected = position === index;
        tab.setAttribute('aria-selected', String(selected));
        tab.tabIndex = selected ? 0 : -1;
        panels[position].hidden = !selected;
      });
    };

    tabList.setAttribute('role', 'tablist');
    if (!tabList.hasAttribute('aria-label') && !tabList.hasAttribute('aria-labelledby')) {
      tabList.setAttribute('aria-label', '功能演示');
    }
    tabs.forEach((tab, index) => {
      const panel = panels[index];
      tab.id ||= `tab-${panel.id}`;
      tab.setAttribute('role', 'tab');
      tab.setAttribute('aria-controls', panel.id);
      panel.setAttribute('role', 'tabpanel');
      panel.setAttribute('aria-labelledby', tab.id);
      panel.tabIndex = 0;

      tab.addEventListener('click', (event) => {
        if (!isPlainClick(event)) return;
        event.preventDefault();
        selectTab(index);
      });
      tab.addEventListener('keydown', (event) => {
        if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
        let next;
        switch (event.key) {
          case 'ArrowRight': next = (index + 1) % tabs.length; break;
          case 'ArrowLeft': next = (index + tabs.length - 1) % tabs.length; break;
          case 'Home': next = 0; break;
          case 'End': next = tabs.length - 1; break;
          case ' ': next = index; break;
          default: return;
        }
        event.preventDefault();
        selectTab(next);
        tabs[next].focus();
      });
    });

    const hashTabIndex = () => tabs.findIndex((tab) => tab.hash === window.location.hash);
    selectTab(Math.max(0, hashTabIndex()));
    window.addEventListener('hashchange', () => {
      const index = hashTabIndex();
      if (index >= 0) selectTab(index);
    });
  }

  const dialog = document.getElementById('preview-dialog');
  const image = dialog?.querySelector('#preview-image');
  const title = dialog?.querySelector('#preview-title');
  const close = dialog?.querySelector('#preview-close');

  if (typeof dialog?.showModal === 'function' && image && title && close) {
    let trigger;
    dialog.setAttribute('aria-labelledby', title.id);
    document.querySelectorAll('a[data-preview]').forEach((link) => {
      link.addEventListener('click', (event) => {
        if (!isPlainClick(event)) return;
        title.textContent = link.dataset.previewTitle;
        image.alt = link.querySelector('img')?.alt || title.textContent;
        image.src = link.href;
        dialog.showModal();
        event.preventDefault();
        trigger = link;
      });
    });
    close.addEventListener('click', () => dialog.close());
    dialog.addEventListener('click', (event) => {
      if (event.target === dialog) dialog.close();
    });
    dialog.addEventListener('close', () => {
      trigger?.focus({ preventScroll: true });
      trigger = null;
    });
  }

  const copy = document.getElementById('copy-setup');
  const copyLabel = copy?.querySelector('#copy-label');
  const code = document.getElementById('setup-code');
  const status = document.getElementById('copy-status');

  if (copy && copyLabel && code && status) {
    let resetLabel;
    copy.hidden = false;
    copy.addEventListener('click', async () => {
      try {
        await navigator.clipboard.writeText(code.textContent);
        copyLabel.textContent = '已复制';
        status.textContent = '命令已复制到剪贴板。';
      } catch {
        const selection = window.getSelection();
        if (selection) {
          const range = document.createRange();
          range.selectNodeContents(code);
          selection.removeAllRanges();
          selection.addRange(range);
        }
        copyLabel.textContent = '请手动复制';
        status.textContent = selection?.toString() === code.textContent
          ? '已选中命令，请按 Ctrl+C 或 ⌘C 复制。'
          : '请选中命令后手动复制。';
      }
      window.clearTimeout(resetLabel);
      resetLabel = window.setTimeout(() => {
        copyLabel.textContent = '复制命令';
        status.textContent = '';
      }, 2500);
    });
  }
});
