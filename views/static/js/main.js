document.addEventListener('DOMContentLoaded', () => {
  const root = document.documentElement;
  root.setAttribute('data-myecho-js', '');
  const header = document.querySelector('.site-header');
  if (header) {
    const updateHeaderHeight = () => {
      const position = window.getComputedStyle(header).position;
      const height = position === 'sticky' || position === 'fixed' ? header.offsetHeight : 0;
      root.style.setProperty('--reader-header-height', height + 'px');
    };
    updateHeaderHeight();
    if (window.ResizeObserver) {
      new ResizeObserver(updateHeaderHeight).observe(header);
    } else {
      window.addEventListener('resize', updateHeaderHeight);
    }
  }

  const colorModeToggle = document.querySelector('[data-myecho-color-mode-toggle]');

  if (root.hasAttribute('data-myecho-color-mode-theme') && colorModeToggle) {
    const colorModeStorageKey = 'myecho:color-mode';
    const darkModeQuery = window.matchMedia?.('(prefers-color-scheme: dark)');
    const themeColor = document.querySelector('[data-myecho-theme-color]');
    let sessionPreference = null;

    const readColorModePreference = () => {
      try {
        const preference = window.localStorage.getItem(colorModeStorageKey);
        return preference === 'light' || preference === 'dark' ? preference : null;
      } catch (_) {
        return null;
      }
    };

    const applyColorMode = (mode) => {
      const isDark = mode === 'dark';
      root.setAttribute('data-myecho-color-mode', isDark ? 'dark' : 'light');
      colorModeToggle.setAttribute('aria-pressed', String(isDark));
      colorModeToggle.setAttribute('aria-label', isDark ? '切换至浅色模式' : '切换至深色模式');
      const backgroundColor = window.getComputedStyle(root).getPropertyValue('--background-color').trim();
      themeColor?.setAttribute('content', backgroundColor || (isDark ? '#101714' : '#faf9f5'));
    };

    const resolvedMode = readColorModePreference()
      || root.getAttribute('data-myecho-color-mode')
      || (darkModeQuery?.matches ? 'dark' : 'light');
    applyColorMode(resolvedMode);

    colorModeToggle.addEventListener('click', () => {
      const nextMode = root.getAttribute('data-myecho-color-mode') === 'dark' ? 'light' : 'dark';
      sessionPreference = nextMode;
      try {
        window.localStorage.setItem(colorModeStorageKey, nextMode);
      } catch (_) {}
      applyColorMode(nextMode);
    });

    const handleSystemColorModeChange = (event) => {
      if (!sessionPreference && !readColorModePreference()) {
        applyColorMode(event.matches ? 'dark' : 'light');
      }
    };
    if (darkModeQuery?.addEventListener) {
      darkModeQuery.addEventListener('change', handleSystemColorModeChange);
    } else {
      darkModeQuery?.addListener?.(handleSystemColorModeChange);
    }
  }

  const query = new URLSearchParams(window.location.search);
  const menuToggle = document.querySelector('.menu-toggle');
  const nav = menuToggle?.closest('.site-nav, nav');
  const navLinks = nav?.querySelector('.nav-links');

  if (menuToggle && navLinks) {
    nav.dataset.menuReady = '';
    const compact = window.matchMedia('(max-width: 720px)');
    const path = window.location.pathname.replace(/\/+$/, '') || '/';
    let section = path;
    if (path === '/') {
      if (query.get('category_uid')) section = '/article/categories';
      else if (query.get('tag_uid')) section = '/tags';
      else if (query.get('date_from') || query.get('date_to')) section = '/archive';
    }

    const links = [...navLinks.querySelectorAll('a[href]')];
    const currentLink = links.find((link) => {
      const target = link.pathname.replace(/\/+$/, '') || '/';
      return link.origin === window.location.origin
        && (target === section || (target !== '/' && section.startsWith(target + '/')));
    });
    if (currentLink) {
      const filtered = section !== path || (path === '/' && !!query.get('keyword')?.trim());
      currentLink.setAttribute('aria-current', filtered ? 'location' : 'page');
    }

    const setMenuState = (open, restoreFocus = false) => {
      navLinks.classList.toggle('active', open);
      menuToggle.classList.toggle('active', open);
      menuToggle.setAttribute('aria-expanded', String(open));
      menuToggle.setAttribute('aria-label', open ? '关闭导航菜单' : '打开导航菜单');
      if (restoreFocus) menuToggle.focus({ preventScroll: true });
      navLinks.inert = compact.matches && !open;
    };

    const syncMenuViewport = () => {
      const focusWasOnToggle = document.activeElement === menuToggle;
      setMenuState(false, compact.matches && navLinks.contains(document.activeElement));
      if (!compact.matches && focusWasOnToggle) (currentLink || links[0])?.focus();
    };
    syncMenuViewport();
    if (compact.addEventListener) compact.addEventListener('change', syncMenuViewport);
    else compact.addListener(syncMenuViewport);

    menuToggle.addEventListener('click', () => {
      setMenuState(!navLinks.classList.contains('active'));
    });
    navLinks.addEventListener('click', (event) => {
      if (compact.matches && event.target.closest('a')) setMenuState(false, true);
    });
    nav.addEventListener('focusout', (event) => {
      if (navLinks.classList.contains('active') && event.relatedTarget && !nav.contains(event.relatedTarget)) {
        setMenuState(false);
      }
    });
    document.addEventListener('keydown', (event) => {
      if (event.key === 'Escape' && navLinks.classList.contains('active')) {
        event.preventDefault();
        setMenuState(false, true);
      }
    });
    document.addEventListener('pointerdown', (event) => {
      if (navLinks.classList.contains('active') && !navLinks.contains(event.target) && !menuToggle.contains(event.target)) {
        setMenuState(false, navLinks.contains(document.activeElement));
      }
    });
  }

  document.querySelectorAll('[data-search-form]').forEach((searchForm) => {
    const searchToggle = searchForm.querySelector('.article-search-toggle');
    const searchPanel = searchForm.querySelector('.article-search-panel');
    const searchInput = searchPanel?.querySelector('[data-search-input]');
    const searchClose = searchForm.querySelector('.article-search-close');
    if (!searchToggle || !searchPanel || !searchInput) return;

    searchForm.dataset.searchReady = '';
    const setSearchState = (open, moveFocus = false) => {
      searchForm.classList.toggle('active', open);
      searchToggle.setAttribute('aria-expanded', String(open));
      searchToggle.setAttribute('aria-label', open ? '收起搜索' : '展开搜索');
      if (!open && moveFocus) searchToggle.focus({ preventScroll: true });
      searchPanel.inert = !open;
      if (open && moveFocus) searchInput.focus({ preventScroll: true });
    };

    searchPanel.hidden = false;
    if (!searchInput.hasAttribute('value')) searchInput.value = query.get('keyword') || '';
    setSearchState(false);

    searchToggle.addEventListener('click', () => {
      setSearchState(!searchForm.classList.contains('active'), true);
    });
    searchClose?.addEventListener('click', () => setSearchState(false, true));
    searchForm.addEventListener('keydown', (event) => {
      if (event.key === 'Escape' && searchForm.classList.contains('active')) {
        event.preventDefault();
        setSearchState(false, true);
      }
    });
    searchForm.addEventListener('focusout', (event) => {
      if (event.relatedTarget && !searchForm.contains(event.relatedTarget)) setSearchState(false);
    });
    document.addEventListener('pointerdown', (event) => {
      if (searchForm.classList.contains('active') && !searchForm.contains(event.target)) {
        setSearchState(false, searchPanel.contains(document.activeElement));
      }
    });
  });

  const updateScrollableTables = () => {
    document.querySelectorAll('#article_content table').forEach((table) => {
      const isScrollable = table.scrollWidth > table.clientWidth;
      if (isScrollable) {
        if (!table.hasAttribute('tabindex')) {
          table.tabIndex = 0;
          table.dataset.scrollTabindex = 'true';
        }
        if (!table.hasAttribute('aria-label')) {
          table.setAttribute('aria-label', '文章内容表格，可横向滚动查看');
          table.dataset.scrollLabel = 'true';
        }
        return;
      }
      if (table.dataset.scrollTabindex) {
        table.removeAttribute('tabindex');
        delete table.dataset.scrollTabindex;
      }
      if (table.dataset.scrollLabel) {
        table.removeAttribute('aria-label');
        delete table.dataset.scrollLabel;
      }
    });
  };

  updateScrollableTables();
  window.addEventListener('resize', updateScrollableTables);
});
