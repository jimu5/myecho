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
    document.addEventListener('pointerdown', (event) => {
      if (header.classList.contains('menu-open') && !header.contains(event.target)) setMenuOpen(false);
    });
    mobile.addEventListener('change', (event) => {
      if (!event.matches) setMenuOpen(false);
    });
  }

  const dialog = document.getElementById('preview-dialog');
  const image = dialog?.querySelector('#preview-image');
  const title = dialog?.querySelector('#preview-title');
  const close = dialog?.querySelector('#preview-close');

  if (typeof dialog?.showModal === 'function' && image && title && close) {
    let trigger;
    const size = dialog.querySelector('#preview-size');
    const canvas = dialog.querySelector('.dialog-canvas');

    function setZoom(zoomed) {
      dialog.classList.toggle('is-zoomed', zoomed);
      size.setAttribute('aria-pressed', String(zoomed));
      size.textContent = zoomed ? '适应窗口' : '查看原寸';
      canvas.scrollTo(0, 0);
    }
    function updateSizeControl() {
      if (!dialog.open || !image.naturalWidth) return;
      const zoomed = dialog.classList.contains('is-zoomed');
      size.hidden = !zoomed && image.clientWidth >= image.naturalWidth - 1;
    }

    size.addEventListener('click', () => {
      setZoom(!dialog.classList.contains('is-zoomed'));
      updateSizeControl();
    });
    image.addEventListener('load', updateSizeControl);
    window.addEventListener('resize', updateSizeControl);
    document.querySelectorAll('a[data-preview]').forEach((link) => {
      link.addEventListener('click', (event) => {
        if (!isPlainClick(event)) return;
        title.textContent = link.dataset.previewTitle;
        image.alt = link.querySelector('img')?.alt || title.textContent;
        size.hidden = true;
        image.src = link.href;
        setZoom(false);
        dialog.showModal();
        close.focus();
        updateSizeControl();
        event.preventDefault();
        trigger = link;
      });
    });
    close.addEventListener('click', () => dialog.close());
    dialog.addEventListener('click', (event) => {
      if (event.target !== dialog) return;
      const rect = dialog.getBoundingClientRect();
      if (event.clientX < rect.left || event.clientX > rect.right ||
          event.clientY < rect.top || event.clientY > rect.bottom) dialog.close();
    });
    dialog.addEventListener('close', () => {
      trigger?.focus({ preventScroll: true });
      trigger = null;
    });
  }

  const coverTitle = document.getElementById('journal-title');
  document.addEventListener('myecho:preview-updated', () => {
    const title = document.getElementById('ed-article-title');
    if (title && coverTitle.textContent !== title.textContent) coverTitle.textContent = title.textContent;
  });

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
