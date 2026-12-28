(() => {
  const TOKEN_KEY = 'arg_luna_admin_token';
  const LANG_KEY = 'arg_luna_lang';
  const THEME_KEY = 'arg_luna_theme';

  const I18N = {
    en: {
      'nav.title': 'Luna Studio',
      'nav.models': 'Models',
      'nav.usage': 'Usage',
      'nav.connect': 'Connect',
      'nav.more': 'More',
      'nav.advanced': 'Advanced',
      'nav.activity': 'Activity',
      'nav.routing': 'Routing',
      'nav.integration': 'Integration',
      'common.save_apply': 'Save & Apply',
      'common.retry': 'Retry',
      'common.copy': 'Copy',
      'common.provider': 'Provider',
      'status.connecting': 'Connecting',
      'status.connected': 'Connected',
      'status.offline': 'Offline',
      'status.gateway_offline': 'Gateway offline',
      'status.gateway_offline_desc': 'Cannot reach the local Arg-Luna gateway on 127.0.0.1. Start it with arg-luna serve.',
      'status.welcome_title': 'Welcome to Luna Studio',
      'status.welcome_text': 'Connect a preset, custom proxy, or scan local runtimes to bring custom models into Antigravity alongside Google models.',
      'status.restart_title': 'Antigravity settings updated',
      'status.restart_desc': 'Settings changed on disk. Restart Antigravity (Desktop App or IDE) once to reload the model picker.',
      'catalog.connect_btn': '+ Connect',
      'catalog.filter_all': 'All',
      'catalog.filter_enabled': 'Enabled',
      'catalog.filter_disabled': 'Disabled',
      'catalog.filter_free': 'Free',
      'catalog.enable_all': 'Enable all',
      'catalog.disable_all': 'Disable all',
      'catalog.enable_shown': 'Enable shown',
      'catalog.disable_shown': 'Disable shown',
      'catalog.add_manual': '+ Add model manually',
      'catalog.model_id': 'Model ID',
      'catalog.alias': 'Alias (optional)',
      'catalog.supports_tools': 'Supports Tools',
      'catalog.add_btn': 'Add model',
      'usage.gateway': 'Gateway',
      'usage.up': 'up',
      'usage.reset_breakers': 'Reset breakers',
      'usage.clear_metrics': 'Clear metrics',
      'usage.export_json': 'Export JSON',
      'usage.export_csv': 'Export CSV',
      'usage.kpi_requests': 'Requests',
      'usage.kpi_cache': 'Cache hit rate',
      'usage.kpi_latency': 'Average latency',
      'usage.kpi_tokens': 'Total tokens',
      'usage.traffic_title': 'Traffic & cache share',
      'usage.legend_requests': 'Requests',
      'usage.legend_cached': 'Cached',
      'usage.legend_errors': 'Errors',
      'provider.add_heading': 'Add API provider',
      'provider.add_desc': 'Pick from 19 built-in presets or scan Ollama, LM Studio, vLLM, and llama.cpp locally.',
      'provider.add_btn': 'Add provider',
      'provider.detect_local': 'Detect local',
      'provider.api_key': 'API Key (optional, stored encrypted)',
      'provider.models_opt': 'Models (comma-separated, optional)',
      'provider.preset_opts': 'Advanced preset overrides & local quick-sync',
      'provider.auto_fetch': 'Auto-fetch /models when Models field is empty',
      'provider.add_detected': 'Quick Add Detected',
      'provider.add_sync_detected': 'Add & Sync All',
      'provider.custom_heading': 'Custom Provider / Proxy',
      'provider.save_btn': 'Save Provider',
      'account.title': 'Accounts & Multi-Account Pool',
      'account.chatgpt_login': 'Sign in with ChatGPT (Web)',
      'account.chatgpt_waiting': 'Waiting for browser sign-in...',
      'account.chatgpt_done': 'Connected ChatGPT account',
      'account.reset_cooldowns': 'Reset cooldowns',
      'account.pool_options': 'Pool strategy, add account & OAuth PKCE',
      'activity.all': 'All',
      'activity.errors': 'Errors',
      'activity.stream': 'Stream',
      'routing.title': 'Smart routing & Antigravity slots',
      'routing.fallback': 'Automatic fallback on 429 / 5xx',
      'routing.role_meta': 'Inject Cloud Code role metadata',
      'routing.guardrails': 'Guardrails',
      'integration.title': 'Antigravity integration',
      'integration.target': 'Sync target',
      'integration.unlock_orch': 'Unlock Orchestrator mode (inject gemini-pro-orchestrator)',
      'integration.gateway_mode': 'Gateway Mode (custom-only ~/.gemini/config/config.json — hides native Google models)',
      'integration.preview': 'Preview Dry-Run',
      'integration.apply': 'Apply integration',
      'integration.remove': 'Remove integration',
      'integration.save_modes': 'Save modes',
      'integration.snippet': 'Generated settings.json snippet',
      'transfer.title': 'Redacted configuration transfer',
      'transfer.desc': 'Credential values are cleared in exports. Existing encrypted secrets are preserved on matching providers.',
      'transfer.export': 'Export',
      'transfer.import': 'Import & Apply',
      'update.title': 'Version & system',
      'update.notes': 'Release notes',
      'update.check': 'Check now',
      'update.reload': 'Hot Reload Config',
      'update.plugin': 'Plugin Status',
      'update.shutdown': 'Shutdown Studio',
      'shutdown.title': 'Shutdown Luna Studio & Gateway',
      'shutdown.msg': 'Stop the local Arg-Luna gateway now and clean up active Windows environment variables so Antigravity continues working normally?',
      'shutdown.confirm': 'Shutdown',
      'shutdown.done': 'Gateway is shutting down...',
      'advanced.token_diag': 'Admin token & raw diagnostic output'
    },
    vi: {
      'nav.title': 'Luna Studio',
      'nav.models': 'Mô hình',
      'nav.usage': 'Thống kê',
      'nav.connect': 'Kết nối',
      'nav.more': 'Thêm',
      'nav.advanced': 'Nâng cao',
      'nav.activity': 'Hoạt động',
      'nav.routing': 'Định tuyến',
      'nav.integration': 'Tích hợp',
      'common.save_apply': 'Lưu & Áp dụng',
      'common.retry': 'Thử lại',
      'common.copy': 'Sao chép',
      'common.provider': 'Nhà cung cấp',
      'status.connecting': 'Đang kết nối',
      'status.connected': 'Đã kết nối',
      'status.offline': 'Ngoại tuyến',
      'status.gateway_offline': 'Gateway ngoại tuyến',
      'status.gateway_offline_desc': 'Không kết nối được Arg-Luna gateway trên 127.0.0.1. Hãy chạy arg-luna serve.',
      'status.welcome_title': 'Chào mừng tới Luna Studio',
      'status.welcome_text': 'Thêm nhà cung cấp, custom proxy hoặc quét runtime cục bộ để dùng song song với model Google trong Antigravity.',
      'status.restart_title': 'Đã cập nhật cấu hình Antigravity',
      'status.restart_desc': 'File settings đã thay đổi trên đĩa. Hãy khởi động lại Antigravity (Desktop App hoặc IDE) một lần để tải danh sách model.',
      'catalog.connect_btn': '+ Kết nối',
      'catalog.filter_all': 'Tất cả',
      'catalog.filter_enabled': 'Đang bật',
      'catalog.filter_disabled': 'Đang tắt',
      'catalog.filter_free': 'Miễn phí',
      'catalog.enable_all': 'Bật hết',
      'catalog.disable_all': 'Tắt hết',
      'catalog.enable_shown': 'Bật đang lọc',
      'catalog.disable_shown': 'Tắt đang lọc',
      'catalog.add_manual': '+ Thêm model thủ công',
      'catalog.model_id': 'ID Model',
      'catalog.alias': 'Bí danh (tuỳ chọn)',
      'catalog.supports_tools': 'Hỗ trợ Tools',
      'catalog.add_btn': 'Thêm model',
      'usage.gateway': 'Gateway',
      'usage.up': 'chạy',
      'usage.reset_breakers': 'Reset breaker',
      'usage.clear_metrics': 'Xoá metrics',
      'usage.export_json': 'Xuất JSON',
      'usage.export_csv': 'Xuất CSV',
      'usage.kpi_requests': 'Tổng request',
      'usage.kpi_cache': 'Tỉ lệ cache hit',
      'usage.kpi_latency': 'Độ trễ TB',
      'usage.kpi_tokens': 'Tổng token',
      'usage.traffic_title': 'Lưu lượng & tỉ lệ cache',
      'usage.legend_requests': 'Request',
      'usage.legend_cached': 'Cached',
      'usage.legend_errors': 'Lỗi',
      'provider.add_heading': 'Thêm nhà cung cấp API',
      'provider.add_desc': 'Chọn từ 19 preset dựng sẵn hoặc quét Ollama, LM Studio, vLLM, llama.cpp trên máy.',
      'provider.add_btn': 'Thêm provider',
      'provider.detect_local': 'Quét local',
      'provider.api_key': 'API Key (tuỳ chọn, lưu mã hoá)',
      'provider.models_opt': 'Models (cách nhau dấu phẩy, tuỳ chọn)',
      'provider.preset_opts': 'Tuỳ chỉnh nâng cao & đồng bộ nhanh local',
      'provider.auto_fetch': 'Tự động tải /models nếu bỏ trống Models',
      'provider.add_detected': 'Thêm nhanh đã quét',
      'provider.add_sync_detected': 'Thêm & Đồng bộ tất cả',
      'provider.custom_heading': 'Custom Provider / Proxy',
      'provider.save_btn': 'Lưu Provider',
      'account.title': 'Tài khoản & Multi-Account Pool',
      'account.chatgpt_login': 'Đăng nhập ChatGPT (Web)',
      'account.chatgpt_waiting': 'Đang chờ đăng nhập trên trình duyệt...',
      'account.chatgpt_done': 'Đã kết nối tài khoản ChatGPT',
      'account.reset_cooldowns': 'Reset cooldown',
      'account.pool_options': 'Chiến lược xoay vòng, thêm tài khoản & OAuth PKCE',
      'activity.all': 'Tất cả',
      'activity.errors': 'Lỗi',
      'activity.stream': 'Stream',
      'routing.title': 'Định tuyến thông minh & slot Antigravity',
      'routing.fallback': 'Tự động dự phòng khi gặp 429 / 5xx',
      'routing.role_meta': 'Chèn metadata vai trò Cloud Code',
      'routing.guardrails': 'Giới hạn & An toàn',
      'integration.title': 'Tích hợp Antigravity',
      'integration.target': 'Đích đồng bộ',
      'integration.unlock_orch': 'Mở khoá Orchestrator (bơm gemini-pro-orchestrator)',
      'integration.gateway_mode': 'Chế độ Gateway (chỉ custom model — ẩn model Google gốc)',
      'integration.preview': 'Xem trước Dry-Run',
      'integration.apply': 'Áp dụng tích hợp',
      'integration.remove': 'Gỡ tích hợp',
      'integration.save_modes': 'Lưu chế độ',
      'integration.snippet': 'Đoạn settings.json được tạo',
      'transfer.title': 'Xuất / Nhập cấu hình (đã ẩn key)',
      'transfer.desc': 'Key được xoá khỏi bản xuất. Khi nhập lại cùng provider, key mã hoá hiện có vẫn được giữ nguyên.',
      'transfer.export': 'Xuất file',
      'transfer.import': 'Nhập & Áp dụng',
      'update.title': 'Phiên bản & Hệ thống',
      'update.notes': 'Ghi chú phát hành',
      'update.check': 'Kiểm tra cập nhật',
      'update.reload': 'Nạp lại Config',
      'update.plugin': 'Trạng thái Plugin',
      'update.shutdown': 'Tắt Studio',
      'shutdown.title': 'Tắt Luna Studio & Gateway',
      'shutdown.msg': 'Dừng tiến trình Arg-Luna trên máy và dọn biến môi trường Windows đang bật để Antigravity vẫn hoạt động bình thường?',
      'shutdown.confirm': 'Tắt ngay',
      'shutdown.done': 'Đang tắt gateway...',
      'advanced.token_diag': 'Admin token & nhật ký chẩn đoán thô'
    }
  };

  let state = {
    lang: localStorage.getItem(LANG_KEY) || 'en',
    theme: localStorage.getItem(THEME_KEY) || 'auto',
    chartRange: 'hourly',
    feedFilter: '',
    modelFilter: 'all',
    presetCategory: 'all',
    config: null,
    overview: null,
    stats: null,
    series: [],
    presets: [],
    accounts: null,
    runtimes: null,
    activity: [],
    agyStatus: null,
    dirtyRouting: false
  };

  let pendingConfirm = null;

  const outEl = document.getElementById('out');
  const statusPill = document.getElementById('status-pill');
  const statusLabel = document.getElementById('status-label');
  const tokenInput = document.getElementById('tokenInput');
  const confirmBackdrop = document.getElementById('confirm-backdrop');
  const confirmTitle = document.getElementById('confirm-title');
  const confirmMsg = document.getElementById('confirm-msg');
  const confirmOk = document.getElementById('confirm-ok');

  if (tokenInput) tokenInput.value = sessionStorage.getItem(TOKEN_KEY) || '';

  function t(key) {
    const dict = I18N[state.lang] || I18N.en;
    return dict[key] || I18N.en[key] || key;
  }

  function applyLang(lang) {
    state.lang = I18N[lang] ? lang : 'en';
    localStorage.setItem(LANG_KEY, state.lang);
    document.querySelectorAll('#lang-toggle .seg-btn').forEach(btn => {
      const on = btn.getAttribute('data-lang') === state.lang;
      btn.classList.toggle('active', on);
      btn.setAttribute('aria-pressed', on ? 'true' : 'false');
    });
    document.querySelectorAll('[data-i18n]').forEach(node => {
      const k = node.getAttribute('data-i18n');
      if (k) node.textContent = t(k);
    });
  }

  function syncTheme() {
    const root = document.documentElement;
    if (state.theme === 'light' || state.theme === 'dark') {
      root.setAttribute('data-theme-override', state.theme);
      root.setAttribute('data-theme', state.theme);
    } else {
      root.removeAttribute('data-theme-override');
      const prefersDark = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches;
      const hostBg = getComputedStyle(root).getPropertyValue('--background').trim();
      const isDarkHost = hostBg && /^#([0-2]|1)/i.test(hostBg);
      root.setAttribute('data-theme', (isDarkHost || prefersDark) ? 'dark' : 'light');
    }
    const btn = document.getElementById('btn-theme');
    if (btn) btn.title = 'Theme: ' + state.theme;
  }

  function el(tag, attrs, children) {
    const node = document.createElement(tag);
    if (attrs) {
      Object.keys(attrs).forEach(k => {
        if (k === 'className') node.className = attrs[k];
        else if (k === 'text') node.textContent = attrs[k];
        else if (k === 'onclick') node.onclick = attrs[k];
        else node.setAttribute(k, attrs[k]);
      });
    }
    if (Array.isArray(children)) {
      children.forEach(c => {
        if (c !== null && c !== undefined) {
          node.appendChild(typeof c === 'string' ? document.createTextNode(c) : c);
        }
      });
    }
    return node;
  }

  function toast(msg, kind) {
    const stack = document.getElementById('toasts');
    if (!stack) return;
    const item = el('div', { className: 'toast ' + (kind || ''), text: msg });
    stack.appendChild(item);
    setTimeout(() => item.remove(), 3800);
  }

  function askConfirm(title, message, okLabel, fn) {
    pendingConfirm = fn;
    confirmTitle.textContent = title || 'Confirm action';
    confirmMsg.textContent = message;
    confirmOk.textContent = okLabel || 'Confirm';
    confirmBackdrop.classList.remove('hidden');
  }

  function closeConfirm() {
    pendingConfirm = null;
    confirmBackdrop.classList.add('hidden');
  }

  document.getElementById('confirm-cancel').onclick = closeConfirm;
  confirmOk.onclick = async () => {
    const fn = pendingConfirm;
    closeConfirm();
    if (fn) await fn();
  };
  document.addEventListener('keydown', (e) => {
    if (e.key === 'Escape' && !confirmBackdrop.classList.contains('hidden')) closeConfirm();
  });

  function headers(extra) {
    const h = Object.assign({}, extra || {});
    const tok = (sessionStorage.getItem(TOKEN_KEY) || '').trim();
    if (tok) h['Authorization'] = 'Bearer ' + tok;
    return h;
  }

  function toSidecarUrl(url) {
    if (url.startsWith('/api/v1/')) {
      return '/api/' + url.slice('/api/v1/'.length);
    }
    return url;
  }

  async function api(url, opts) {
    const o = Object.assign({ method: 'GET' }, opts || {});
    o.headers = headers(o.headers);
    try {
      const hasSidecar = Boolean(window.sidecar && typeof window.sidecar.fetch === 'function');
      const targetUrl = hasSidecar ? toSidecarUrl(url) : url;
      const fetcher = hasSidecar ? window.sidecar.fetch : window.fetch.bind(window);
      const res = await fetcher(targetUrl, o);
      const txt = await res.text();
      let data = txt;
      try { data = JSON.parse(txt); } catch (_) {}
      return { ok: res.ok, status: res.status, data };
    } catch (err) {
      return { ok: false, status: 503, data: { error: String(err && err.message || err) } };
    }
  }

  function logDiag(label, res) {
    if (!outEl) return;
    outEl.textContent = label + ' -> HTTP ' + res.status + '\n' +
      (typeof res.data === 'string' ? res.data : JSON.stringify(res.data, null, 2));
  }

  function switchTab(target) {
    document.querySelectorAll('#tabs .tab').forEach(b => {
      const on = b.getAttribute('data-tab') === target;
      b.classList.toggle('active', on);
      b.setAttribute('aria-selected', on ? 'true' : 'false');
      b.tabIndex = on ? 0 : -1;
    });
    document.querySelectorAll('.panel').forEach(p => {
      p.classList.toggle('active', p.id === 'panel-' + target);
    });
  }

  document.getElementById('tabs').onclick = (e) => {
    const btn = e.target.closest('.tab');
    if (btn) switchTab(btn.getAttribute('data-tab'));
  };

  document.getElementById('more-tabs').onclick = (e) => {
    const btn = e.target.closest('.subtab');
    if (!btn) return;
    const sub = btn.getAttribute('data-sub');
    document.querySelectorAll('#more-tabs .subtab').forEach(b => {
      const on = b === btn;
      b.classList.toggle('active', on);
      b.setAttribute('aria-selected', on ? 'true' : 'false');
      b.tabIndex = on ? 0 : -1;
    });
    document.querySelectorAll('.subview').forEach(v => {
      v.classList.toggle('active', v.id === 'sub-' + sub);
    });
  };

  document.getElementById('lang-toggle').onclick = (e) => {
    const btn = e.target.closest('.seg-btn');
    if (btn) applyLang(btn.getAttribute('data-lang'));
  };

  document.getElementById('btn-theme').onclick = () => {
    const order = ['auto', 'light', 'dark'];
    state.theme = order[(order.indexOf(state.theme) + 1) % order.length];
    localStorage.setItem(THEME_KEY, state.theme);
    syncTheme();
  };

  document.getElementById('btn-refresh').onclick = () => loadAll();
  const triggerShutdown = () => {
    askConfirm(t('shutdown.title'), t('shutdown.msg'), t('shutdown.confirm'), async () => {
      const res = await api('/api/v1/shutdown', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{}' });
      logDiag('POST /api/v1/shutdown', res);
      if (res.ok) {
        toast(t('shutdown.done'), 'warn');
        statusPill.className = 'live err';
        statusLabel.textContent = t('status.offline');
        document.getElementById('alert-offline').classList.remove('hidden');
      } else {
        toast((res.data && res.data.error) || ('HTTP ' + res.status), 'err');
      }
    });
  };
  const shutdownHeaderBtn = document.getElementById('btn-shutdown');
  if (shutdownHeaderBtn) shutdownHeaderBtn.onclick = triggerShutdown;
  const shutdownAdvBtn = document.getElementById('btn-shutdown-adv');
  if (shutdownAdvBtn) shutdownAdvBtn.onclick = triggerShutdown;
  document.getElementById('btn-retry-offline').onclick = () => loadAll();
  document.getElementById('btn-welcome-connect').onclick = () => switchTab('connect');
  document.getElementById('btn-connect-models').onclick = () => switchTab('connect');
  document.getElementById('btn-dismiss-restart').onclick = () => {
    document.getElementById('alert-restart').classList.add('hidden');
  };

  document.getElementById('saveTokenBtn').onclick = () => {
    sessionStorage.setItem(TOKEN_KEY, tokenInput.value.trim());
    loadAll();
  };
  document.getElementById('clearTokenBtn').onclick = () => {
    tokenInput.value = '';
    sessionStorage.removeItem(TOKEN_KEY);
    loadAll();
  };

  async function loadAll() {
    const [ov, cfg, st, sr, pr, ac, act, agy] = await Promise.all([
      api('/api/v1/overview'),
      api('/api/v1/config'),
      api('/api/v1/stats'),
      api('/api/v1/usage/series', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ range: state.chartRange }) }),
      api('/api/v1/presets'),
      api('/api/v1/accounts'),
      api('/api/v1/activity'),
      api('/api/v1/antigravity/status')
    ]);

    const offlineAlert = document.getElementById('alert-offline');
    if (!ov.ok && ov.status === 503) {
      statusPill.className = 'live err';
      statusLabel.textContent = t('status.offline');
      offlineAlert.classList.remove('hidden');
      return;
    }
    offlineAlert.classList.add('hidden');
    statusPill.className = ov.ok ? 'live ok' : 'live warn';
    statusLabel.textContent = ov.ok ? t('status.connected') : ('HTTP ' + ov.status);

    if (ov.ok) state.overview = ov.data;
    if (cfg.ok) state.config = cfg.data;
    if (st.ok) state.stats = st.data;
    if (sr.ok && sr.data && Array.isArray(sr.data.buckets)) state.series = sr.data.buckets;
    if (pr.ok && pr.data && Array.isArray(pr.data.presets)) state.presets = pr.data.presets;
    if (ac.ok) state.accounts = ac.data;
    if (act.ok && act.data && Array.isArray(act.data.events)) state.activity = act.data.events;
    if (agy.ok) state.agyStatus = agy.data;

    renderSummary();
    renderModelsTab();
    renderUsageTab();
    renderConnectTab();
    renderMoreTab();
    renderAdvancedTab();
    logDiag('GET /api/v1/overview', ov);
  }

  function formatDuration(sec) {
    const s = Math.max(0, Math.floor(sec || 0));
    if (s < 60) return s + 's';
    const m = Math.floor(s / 60);
    if (m < 60) return m + 'm';
    const h = Math.floor(m / 60);
    return h + 'h ' + (m % 60) + 'm';
  }

  function renderSummary() {
    const ov = state.overview || {};
    const cfg = state.config || {};
    if (ov.version) {
      document.getElementById('verBadge').textContent = 'v' + ov.version;
      document.getElementById('update-version-badge').textContent = 'v' + ov.version;
      document.getElementById('update-status-line').textContent = 'Installed version: v' + ov.version;
    }
    const provCount = Array.isArray(cfg.providers) ? cfg.providers.length : (ov.providers || 0);
    const modCount = ov.models !== undefined ? ov.models : 0;
    document.getElementById('cnt-models').textContent = modCount > 0 ? String(modCount) : '';
    document.getElementById('cnt-prov').textContent = provCount > 0 ? String(provCount) : '';
    document.getElementById('cnt-reqs').textContent = state.activity.length > 0 ? String(state.activity.length) : '';
    document.getElementById('alert-welcome').classList.toggle('hidden', provCount > 0);
  }

  function switchEl(checked, onChange) {
    const inp = el('input', { type: 'checkbox' });
    inp.checked = Boolean(checked);
    inp.onchange = onChange;
    return el('label', { className: 'switch' }, [inp, el('span', { className: 'switch-track' })]);
  }

  function renderModelsTab() {
    const box = document.getElementById('models-catalog');
    const provSel = document.getElementById('addModelProvider');
    box.textContent = '';
    provSel.textContent = '';
    const cfg = state.config;
    if (!cfg || !Array.isArray(cfg.providers) || cfg.providers.length === 0) {
      box.appendChild(el('div', { style: 'padding:16px;', className: 'mut', text: 'No providers configured yet. Open Connect to scan local runtimes or add a preset.' }));
      document.getElementById('catalog-count').textContent = '';
      return;
    }
    const q = (document.getElementById('model-search').value || '').trim().toLowerCase();
    const mf = state.modelFilter || 'all';
    const isFiltered = Boolean(q) || mf !== 'all';
    const defModel = (cfg.routing && cfg.routing.defaultModel) || '';
    let visibleCount = 0;
    let totalCount = 0;
    let totalEnabled = 0;

    cfg.providers.forEach(p => {
      provSel.appendChild(el('option', { value: p.id, text: (p.name || p.id) + ' (' + p.id + ')' }));
      const allModels = p.models || [];
      const enabledCount = allModels.filter(m => m.enabled).length;
      totalCount += allModels.length;
      totalEnabled += enabledCount;

      const models = allModels.filter(m => {
        if (q && !m.id.toLowerCase().includes(q) && !(m.alias || '').toLowerCase().includes(q) && !p.id.toLowerCase().includes(q)) {
          return false;
        }
        if (mf === 'enabled') return Boolean(m.enabled);
        if (mf === 'disabled') return !m.enabled;
        if (mf === 'free') return m.id.toLowerCase().includes(':free') || m.id.toLowerCase().includes('free');
        return true;
      });
      if (isFiltered && models.length === 0) return;

      const bulkToggle = async (enable) => {
        const body = { providerId: p.id, bulk: true, enabled: enable };
        if (isFiltered) body.modelIds = models.map(m => m.id);
        const res = await api('/api/v1/models/toggle', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(body)
        });
        logDiag('POST /api/v1/models/toggle (bulk ' + p.id + ')', res);
        if (res.ok && res.data) {
          toast((enable ? 'Enabled ' : 'Disabled ') + (res.data.updated || 0) + ' models in ' + p.id, 'ok');
          loadAll();
        } else {
          toast('Bulk update failed: ' + ((res.data && res.data.error) || ('HTTP ' + res.status)), 'err');
        }
      };

      const grp = el('div', { className: 'prov-group' });
      grp.appendChild(el('div', { className: 'prov-head' }, [
        el('div', { className: 'prov-meta' }, [
          el('span', { className: 'prov-name', text: p.name || p.id }),
          el('span', { className: 'badge b-gray', text: p.api }),
          el('span', { className: 'badge ' + (enabledCount > 0 ? 'b-ok' : 'b-gray'), text: enabledCount + '/' + allModels.length + ' on' }),
          el('span', { className: 'mut mono', text: p.baseUrl })
        ]),
        el('div', { style: 'display:flex;gap:6px;flex-wrap:wrap;align-items:center;' }, [
          allModels.length > 0 ? el('button', {
            type: 'button',
            className: 'ghost-btn sm',
            text: t(isFiltered ? 'catalog.enable_shown' : 'catalog.enable_all'),
            onclick: () => bulkToggle(true)
          }) : null,
          allModels.length > 0 ? el('button', {
            type: 'button',
            className: 'ghost-btn sm',
            text: t(isFiltered ? 'catalog.disable_shown' : 'catalog.disable_all'),
            onclick: () => bulkToggle(false)
          }) : null,
          el('button', { type: 'button', className: 'btn btn-sm', text: 'Fetch Models', onclick: async () => {
            toast('Fetching models from ' + p.id + '...');
            const res = await api('/api/v1/providers/fetch-models', {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ providerId: p.id, save: true })
            });
            logDiag('POST /api/v1/providers/fetch-models (' + p.id + ')', res);
            if (res.ok && res.data && res.data.ok) {
              toast('Fetched ' + (res.data.models || []).length + ' models from ' + p.id, 'ok');
              loadAll();
            } else {
              toast('Fetch failed: ' + ((res.data && res.data.error) || ('HTTP ' + res.status)), 'err');
            }
          }})
        ])
      ]));

      if (models.length === 0) {
        grp.appendChild(el('div', { style: 'padding:12px 14px;', className: 'mut', text: 'No models listed.' }));
      }
      models.forEach(m => {
        visibleCount++;
        const routeName = m.alias || m.id;
        const isDef = defModel === routeName;
        const row = el('div', { className: 'model-row' });
        row.appendChild(el('div', { className: 'model-info' }, [
          el('span', { className: 'model-id', text: m.id }),
          m.alias ? el('span', { className: 'badge b-gray', text: m.alias }) : null,
          isDef ? el('span', { className: 'badge b-ok', text: 'default' }) : null,
          m.supportsTools ? el('span', { className: 'badge b-primary', text: 'tools' }) : null
        ]));
        row.appendChild(el('div', { className: 'model-actions' }, [
          el('button', { type: 'button', className: 'ghost-btn sm', text: 'Default', onclick: async () => {
            const res = await api('/api/v1/models/toggle', {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ providerId: p.id, modelId: m.id, setDefault: true })
            });
            if (res.ok) { toast('Default model: ' + routeName, 'ok'); loadAll(); }
          }}),
          el('button', { type: 'button', className: 'btn btn-sm', text: 'Probe', onclick: async () => {
            toast('Probing ' + routeName + '...');
            const res = await api('/api/v1/probe', {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ model: routeName })
            });
            logDiag('POST /api/v1/probe (' + routeName + ')', res);
            if (res.ok && res.data && res.data.ok) toast('Probe OK (' + res.data.latencyMs + 'ms)', 'ok');
            else toast('Probe failed: ' + ((res.data && res.data.error) || ('HTTP ' + res.status)), 'err');
          }}),
          el('button', { type: 'button', className: 'btn btn-sm', text: 'Tool Test', onclick: async () => {
            toast('Testing tools on ' + routeName + '...');
            const res = await api('/api/v1/tool-test', {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ model: routeName })
            });
            logDiag('POST /api/v1/tool-test (' + routeName + ')', res);
            if (res.ok && res.data && res.data.supported) toast('Tool call OK', 'ok');
            else toast('Tool test failed or unsupported', 'warn');
          }}),
          el('button', { type: 'button', className: 'ghost-btn sm', text: 'Remove', onclick: () => {
            askConfirm('Remove model', 'Remove "' + m.id + '" from provider "' + p.id + '"?', 'Remove', async () => {
              const res = await api('/api/v1/models/toggle', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ providerId: p.id, modelId: m.id, delete: true })
              });
              if (res.ok) { toast('Removed ' + m.id, 'ok'); loadAll(); }
            });
          }}),
          switchEl(m.enabled, async (e) => {
            const res = await api('/api/v1/models/toggle', {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({ providerId: p.id, modelId: m.id, enabled: e.target.checked })
            });
            if (res.ok) { toast(routeName + (e.target.checked ? ' enabled' : ' disabled'), 'ok'); loadAll(); }
          })
        ]));
        grp.appendChild(row);
      });
      box.appendChild(grp);
    });
    document.getElementById('catalog-count').textContent = visibleCount + ' / ' + totalCount + ' models (' + totalEnabled + ' on)';
  }

  document.getElementById('model-search').oninput = renderModelsTab;
  document.getElementById('model-status-filter').onclick = (e) => {
    const btn = e.target.closest('.seg-btn');
    if (!btn) return;
    state.modelFilter = btn.getAttribute('data-filter') || 'all';
    document.querySelectorAll('#model-status-filter .seg-btn').forEach(b => {
      const on = b === btn;
      b.classList.toggle('active', on);
      b.setAttribute('aria-pressed', on ? 'true' : 'false');
    });
    renderModelsTab();
  };

  document.getElementById('addModelBtn').onclick = async () => {
    const providerId = document.getElementById('addModelProvider').value;
    const modelId = document.getElementById('addModelId').value.trim();
    const alias = document.getElementById('addModelAlias').value.trim();
    const supportsTools = document.getElementById('addModelTools').checked;
    if (!providerId || !modelId) return;
    const res = await api('/api/v1/models/toggle', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ providerId, modelId, alias, supportsTools, upsert: true, enabled: true })
    });
    logDiag('POST /api/v1/models/toggle', res);
    if (res.ok) {
      toast('Added model ' + modelId, 'ok');
      document.getElementById('addModelId').value = '';
      document.getElementById('addModelAlias').value = '';
      loadAll();
    } else {
      toast((res.data && res.data.error) || ('HTTP ' + res.status), 'err');
    }
  };

  function renderChart() {
    const wrap = document.getElementById('chart-wrap');
    wrap.textContent = '';
    const buckets = state.series || [];
    if (buckets.length === 0) {
      wrap.appendChild(el('div', { className: 'mut', text: 'No traffic recorded yet.' }));
      return;
    }
    const maxVal = Math.max(1, ...buckets.map(b => b.requests || 0));
    const W = 700;
    const H = 110;
    const padB = 18;
    const barArea = H - padB - 6;
    const step = W / buckets.length;
    const bw = Math.max(6, Math.min(22, step - 4));

    const svgNS = 'http://www.w3.org/2000/svg';
    const svg = document.createElementNS(svgNS, 'svg');
    svg.setAttribute('viewBox', '0 0 ' + W + ' ' + H);
    svg.setAttribute('style', 'width:100%;height:110px;display:block;overflow:visible;');

    buckets.forEach((b, idx) => {
      const cx = idx * step + (step - bw) / 2;
      const totalH = ((b.requests || 0) / maxVal) * barArea;
      const errH = Math.min(totalH, ((b.errors || 0) / maxVal) * barArea);
      const cacheH = Math.min(totalH - errH, ((b.cached || 0) / maxVal) * barArea);
      const baseH = Math.max(0, totalH - errH - cacheH);

      const bg = document.createElementNS(svgNS, 'rect');
      bg.setAttribute('x', cx);
      bg.setAttribute('y', 6);
      bg.setAttribute('width', bw);
      bg.setAttribute('height', barArea);
      bg.setAttribute('rx', 2);
      bg.setAttribute('fill', 'var(--luna-fill)');
      svg.appendChild(bg);

      let yTop = H - padB;
      if (baseH > 0) {
        yTop -= baseH;
        const r = document.createElementNS(svgNS, 'rect');
        r.setAttribute('x', cx); r.setAttribute('y', yTop);
        r.setAttribute('width', bw); r.setAttribute('height', baseH);
        r.setAttribute('rx', 2); r.setAttribute('fill', 'var(--luna-primary)');
        svg.appendChild(r);
      }
      if (cacheH > 0) {
        yTop -= cacheH;
        const r = document.createElementNS(svgNS, 'rect');
        r.setAttribute('x', cx); r.setAttribute('y', yTop);
        r.setAttribute('width', bw); r.setAttribute('height', cacheH);
        r.setAttribute('fill', 'var(--luna-success)');
        svg.appendChild(r);
      }
      if (errH > 0) {
        yTop -= errH;
        const r = document.createElementNS(svgNS, 'rect');
        r.setAttribute('x', cx); r.setAttribute('y', yTop);
        r.setAttribute('width', bw); r.setAttribute('height', errH);
        r.setAttribute('fill', 'var(--luna-error)');
        svg.appendChild(r);
      }

      if (idx === 0 || idx === buckets.length - 1 || idx % 4 === 0) {
        const tx = document.createElementNS(svgNS, 'text');
        tx.setAttribute('x', cx + bw / 2);
        tx.setAttribute('y', H - 3);
        tx.setAttribute('text-anchor', 'middle');
        tx.setAttribute('fill', 'var(--luna-fg-faint)');
        tx.setAttribute('font-size', '10');
        tx.textContent = b.label;
        svg.appendChild(tx);
      }
    });
    wrap.appendChild(svg);
  }

  function renderUsageTab() {
    const ov = state.overview || {};
    const st = state.stats || {};
    document.getElementById('meta-endpoint').textContent = ov.listen || '127.0.0.1:24180';
    document.getElementById('meta-uptime').textContent = formatDuration(ov.uptimeSec !== undefined ? ov.uptimeSec : st.uptimeSec);

    document.getElementById('k-req').textContent = st.total !== undefined ? String(st.total) : '0';
    document.getElementById('k-err').textContent = (st.errorCount || 0) + ' errors';
    document.getElementById('k-cache').textContent = (st.cacheHitRate || 0) + '%';
    document.getElementById('k-ctok').textContent = (st.totalCachedTokens || 0) + ' cached tok';
    document.getElementById('k-lat').textContent = Math.round(st.avgLatencyMs || 0) + ' ms';
    document.getElementById('k-p95').textContent = 'P50 ' + (st.p50LatencyMs || 0) + ' / P95 ' + (st.p95LatencyMs || 0);
    document.getElementById('k-tok').textContent = String(st.totalTokens || 0);
    document.getElementById('k-tok-split').textContent = (st.totalInputTokens || 0) + ' in / ' + (st.totalOutputTokens || 0) + ' out';

    const provBox = document.getElementById('usage-providers');
    provBox.textContent = '';
    const pStats = st.providerStats || {};
    const entries = Object.entries(pStats);
    entries.forEach(([name, ps]) => {
      const det = el('details', { className: 'usage-prov-item' });
      det.appendChild(el('summary', {}, [
        el('div', { style: 'display:flex;align-items:center;gap:8px;' }, [
          el('strong', { text: name }),
          el('span', { className: 'badge b-gray', text: ps.requests + ' req' }),
          ps.errors > 0 ? el('span', { className: 'badge b-err', text: ps.errors + ' err' }) : null
        ]),
        el('span', { className: 'mut mono', text: Math.round(ps.avgLatencyMs || 0) + 'ms · ' + (ps.totalTokens || 0) + ' tok' })
      ]));
      det.appendChild(el('div', { className: 'usage-prov-detail', text: 'Input: ' + (ps.inputTokens || 0) + ' · Output: ' + (ps.outputTokens || 0) + ' · Cached: ' + (ps.cachedTokens || 0) }));
      provBox.appendChild(det);
    });

    renderChart();
  }

  document.getElementById('chart-range').onclick = async (e) => {
    const btn = e.target.closest('.seg-btn');
    if (!btn) return;
    state.chartRange = btn.getAttribute('data-range');
    document.querySelectorAll('#chart-range .seg-btn').forEach(b => b.classList.toggle('active', b === btn));
    const sr = await api('/api/v1/usage/series', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ range: state.chartRange })
    });
    if (sr.ok && sr.data && Array.isArray(sr.data.buckets)) state.series = sr.data.buckets;
    renderChart();
  };

  document.getElementById('btn-reset-breakers').onclick = async () => {
    const res = await api('/api/v1/breaker/reset', { method: 'POST', body: '{}' });
    if (res.ok) { toast('Circuit breakers reset (' + (res.data.reset || 0) + ')', 'ok'); loadAll(); }
  };
  document.getElementById('btn-reset-metrics').onclick = async () => {
    const res = await api('/api/v1/metrics/reset', { method: 'POST', body: '{}' });
    if (res.ok) { toast('Metrics cleared', 'ok'); loadAll(); }
  };

  async function downloadExport(format, filename) {
    const res = await api('/api/v1/usage/export', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ format })
    });
    if (!res.ok) { toast('Export failed -> HTTP ' + res.status, 'err'); return; }
    const content = typeof res.data === 'string' ? res.data : JSON.stringify(res.data, null, 2);
    const blob = new Blob([content], { type: format === 'csv' ? 'text/csv' : 'application/json' });
    const a = document.createElement('a');
    a.href = URL.createObjectURL(blob);
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(a.href), 1000);
  }
  document.getElementById('exportJsonBtn').onclick = () => downloadExport('json', 'arg-luna-usage.json');
  document.getElementById('exportCsvBtn').onclick = () => downloadExport('csv', 'arg-luna-usage.csv');

  function updatePresetPlaceholders() {
    const id = document.getElementById('presetSelect').value;
    const p = state.presets.find(x => x.id === id);
    if (!p) return;
    document.getElementById('presetModels').placeholder = (p.sampleModels && p.sampleModels.length) ? p.sampleModels.join(', ') : (p.defaultModel || 'model id');
    document.getElementById('presetKeyEnv').placeholder = p.apiKeyEnv || 'not required for local';
    document.getElementById('presetBaseUrl').placeholder = p.baseUrl;
  }
  document.getElementById('presetSelect').onchange = updatePresetPlaceholders;

  document.getElementById('preset-cat-seg').onclick = (e) => {
    const btn = e.target.closest('.seg-btn');
    if (!btn) return;
    state.presetCategory = btn.getAttribute('data-preset-cat');
    document.querySelectorAll('#preset-cat-seg .seg-btn').forEach(b => b.classList.toggle('active', b === btn));
    renderConnectTab();
  };

  function renderConnectTab() {
    const sel = document.getElementById('presetSelect');
    const prevVal = sel.value;
    sel.textContent = '';
    const filtered = state.presets.filter(p => state.presetCategory === 'all' || p.category === state.presetCategory);
    filtered.forEach(p => {
      sel.appendChild(el('option', { value: p.id, text: p.name + ' (' + p.id + ') [' + p.category + ']' }));
    });
    if (prevVal && filtered.some(p => p.id === prevVal)) sel.value = prevVal;
    updatePresetPlaceholders();

    const rtBox = document.getElementById('localRuntimesList');
    rtBox.textContent = '';
    if (Array.isArray(state.runtimes)) {
      state.runtimes.forEach(rt => {
        rtBox.appendChild(el('div', { className: 'list-row' }, [
          el('div', { style: 'display:flex;align-items:center;gap:8px;flex-wrap:wrap;' }, [
            el('strong', { text: rt.name }),
            el('span', { className: 'badge ' + (rt.reachable ? 'b-ok' : 'b-gray'), text: rt.reachable ? ('online ' + rt.latencyMs + 'ms') : 'offline' }),
            el('span', { className: 'mut mono', text: rt.baseUrl })
          ]),
          el('span', { className: 'mut', text: (rt.models && rt.models.length) ? rt.models.join(', ') : '' })
        ]));
      });
    }

    const ac = state.accounts || {};
    if (ac.strategy) document.getElementById('acctStrategy').value = ac.strategy;
    if (ac.stickySec !== undefined) document.getElementById('acctSticky').value = String(ac.stickySec);
    if (ac.cooldownSec !== undefined) document.getElementById('acctCooldown').value = String(ac.cooldownSec);

    const acctList = document.getElementById('accountsList');
    acctList.textContent = '';
    const accts = Array.isArray(ac.accounts) ? ac.accounts : [];
    document.getElementById('acct-pool-badge').textContent = accts.length + ' configured';
    if (accts.length === 0) {
      acctList.appendChild(el('div', { className: 'mut', text: 'No pooled accounts yet. Providers use encrypted inline keys or env vars automatically.' }));
    } else {
      accts.forEach(a => {
        const cdTxt = a.cooldownUntil && !a.cooldownUntil.startsWith('0001-') ? ('cooldown until ' + a.cooldownUntil) : 'active';
        acctList.appendChild(el('div', { className: 'list-row' }, [
          el('div', { style: 'display:flex;align-items:center;gap:7px;flex-wrap:wrap;' }, [
            el('strong', { text: a.id }),
            el('span', { className: 'badge b-gray', text: a.provider || '-' }),
            a.plan ? el('span', { className: 'badge b-ok', text: a.plan }) : null,
            el('span', { className: 'mut', text: (a.email || a.label || '') + ' · ' + cdTxt })
          ]),
          el('div', { style: 'display:flex;gap:6px;' }, [
            el('button', { type: 'button', className: 'btn btn-sm', text: 'Reset', onclick: async () => {
              const res = await api('/api/v1/accounts/reset', {
                method: 'POST', headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ id: a.id })
              });
              if (res.ok) { toast('Account reset', 'ok'); loadAll(); }
            }}),
            el('button', { type: 'button', className: 'btn btn-sm btn-danger', text: 'Delete', onclick: () => {
              askConfirm('Delete account', 'Delete account "' + a.id + '" from pool?', 'Delete', async () => {
                const res = await api('/api/v1/accounts/delete', {
                  method: 'POST', headers: { 'Content-Type': 'application/json' },
                  body: JSON.stringify({ id: a.id })
                });
                if (res.ok) { toast('Account deleted', 'ok'); loadAll(); }
              });
            }})
          ])
        ]));
      });
    }

    const provBox = document.getElementById('configuredProvidersList');
    provBox.textContent = '';
    const provs = (state.config && state.config.providers) || [];
    provs.forEach(p => {
      provBox.appendChild(el('div', { className: 'card' }, [
        el('div', { className: 'ch', style: 'margin-bottom:0;' }, [
          el('div', { style: 'display:flex;align-items:center;gap:8px;flex-wrap:wrap;' }, [
            el('span', { className: 'ch-title', text: p.name || p.id }),
            el('span', { className: 'badge b-gray', text: p.api }),
            el('span', { className: 'badge b-gray', text: ((p.models && p.models.length) || 0) + ' models' }),
            p.apiKeyEnv ? el('span', { className: 'badge b-warn', text: '$' + p.apiKeyEnv }) : null,
            el('span', { className: 'mut mono', text: p.baseUrl })
          ]),
          el('div', { style: 'display:flex;gap:6px;' }, [
            el('button', { type: 'button', className: 'btn btn-sm', text: 'Fetch Models', onclick: async () => {
              const res = await api('/api/v1/providers/fetch-models', {
                method: 'POST', headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ providerId: p.id, save: true })
              });
              logDiag('POST /api/v1/providers/fetch-models (' + p.id + ')', res);
              if (res.ok && res.data && res.data.ok) { toast('Fetched models', 'ok'); loadAll(); }
              else toast('Fetch failed: ' + ((res.data && res.data.error) || ('HTTP ' + res.status)), 'err');
            }}),
            el('button', { type: 'button', className: 'btn btn-sm btn-danger', text: 'Delete', onclick: () => {
              askConfirm('Delete provider', 'Delete provider "' + p.id + '" and all its models?', 'Delete', async () => {
                const res = await api('/api/v1/providers/delete', {
                  method: 'POST', headers: { 'Content-Type': 'application/json' },
                  body: JSON.stringify({ id: p.id })
                });
                if (res.ok) { toast('Deleted ' + p.id, 'ok'); loadAll(); }
              });
            }})
          ])
        ])
      ]));
    });
  }

  document.getElementById('scanLocalBtn').onclick = async () => {
    const res = await api('/api/v1/detect-local');
    logDiag('GET /api/v1/detect-local', res);
    if (res.ok && res.data && Array.isArray(res.data.runtimes)) {
      state.runtimes = res.data.runtimes;
      renderConnectTab();
      const online = state.runtimes.filter(x => x.reachable).length;
      toast('Local scan complete (' + online + ' online)', online > 0 ? 'ok' : '');
    }
  };
  document.getElementById('addLocalBtn').onclick = async () => {
    const res = await api('/api/v1/detect-local', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ add: true })
    });
    logDiag('POST /api/v1/detect-local', res);
    if (res.ok) { toast('Added detected local runtimes', 'ok'); loadAll(); }
  };
  document.getElementById('addSyncLocalBtn').onclick = async () => {
    const res = await api('/api/v1/detect-local', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ add: true, sync: true, target: 'all' })
    });
    logDiag('POST /api/v1/detect-local', res);
    if (res.ok) {
      toast('Added local runtimes & synced Antigravity', 'ok');
      if (res.data && res.data.sync && res.data.sync.changed) {
        document.getElementById('alert-restart').classList.remove('hidden');
      }
      loadAll();
    }
  };

  document.getElementById('addPresetBtn').onclick = async () => {
    const presetId = document.getElementById('presetSelect').value;
    if (!presetId) return;
    const models = document.getElementById('presetModels').value.split(',').map(s => s.trim()).filter(Boolean);
    const apiKeyEnv = document.getElementById('presetKeyEnv').value.trim();
    const apiKey = document.getElementById('presetApiKey').value.trim();
    const baseUrl = document.getElementById('presetBaseUrl').value.trim();
    const autoFetch = document.getElementById('presetAutoFetch').checked;
    const res = await api('/api/v1/providers/from-preset', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ presetId, models, apiKeyEnv, apiKey, baseUrl, autoFetch })
    });
    logDiag('POST /api/v1/providers/from-preset', res);
    if (res.ok) {
      document.getElementById('presetApiKey').value = '';
      toast('Saved preset ' + presetId, 'ok');
      loadAll();
    } else {
      toast((res.data && res.data.error) || ('HTTP ' + res.status), 'err');
    }
  };

  document.getElementById('addCustomProvBtn').onclick = async () => {
    const id = document.getElementById('customProvId').value.trim();
    const apiFmt = document.getElementById('customProvApi').value;
    const baseUrl = document.getElementById('customProvUrl').value.trim();
    const apiKeyEnv = document.getElementById('customProvEnv').value.trim();
    const apiKey = document.getElementById('customProvKey').value.trim();
    const modelId = document.getElementById('customProvModel').value.trim();
    const autoFetch = document.getElementById('customProvAutoFetch').checked;
    if (!id || !baseUrl) { toast('Provider ID and Base URL are required', 'warn'); return; }
    const models = modelId ? [{ id: modelId, enabled: true }] : [];
    const res = await api('/api/v1/providers', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ id, api: apiFmt, baseUrl, apiKeyEnv, apiKey, autoFetch, enabled: true, models })
    });
    logDiag('POST /api/v1/providers', res);
    if (res.ok) {
      document.getElementById('customProvKey').value = '';
      if (res.data && res.data.fetchError) {
        toast('Saved ' + id + ', model fetch warning: ' + res.data.fetchError, 'warn');
      } else {
        toast('Saved provider ' + id + ' (' + ((res.data && res.data.fetchedCount) || models.length) + ' models)', 'ok');
      }
      loadAll();
    } else {
      toast((res.data && res.data.error) || ('HTTP ' + res.status), 'err');
    }
  };

  document.getElementById('saveAcctStrategyBtn').onclick = async () => {
    const strategy = document.getElementById('acctStrategy').value;
    const stickySec = parseInt(document.getElementById('acctSticky').value || '0', 10);
    const cooldownSec = parseInt(document.getElementById('acctCooldown').value || '60', 10);
    const res = await api('/api/v1/accounts/strategy', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ strategy, stickySec, cooldownSec })
    });
    if (res.ok) { toast('Account strategy saved', 'ok'); loadAll(); }
  };
  document.getElementById('resetCooldownsBtn').onclick = async () => {
    const res = await api('/api/v1/accounts/reset', { method: 'POST', body: '{}' });
    if (res.ok) { toast('Cooldowns reset', 'ok'); loadAll(); }
  };
  document.getElementById('addAcctBtn').onclick = async () => {
    const id = document.getElementById('acctId').value.trim();
    const provider = document.getElementById('acctProvider').value.trim();
    if (!id || !provider) return;
    const res = await api('/api/v1/accounts', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        id, provider,
        email: document.getElementById('acctEmail').value.trim(),
        plan: document.getElementById('acctPlan').value.trim(),
        priority: parseInt(document.getElementById('acctPriority').value || '0', 10),
        tokenEnv: document.getElementById('acctTokenEnv').value.trim(),
        accessToken: document.getElementById('acctAccessToken').value.trim(),
        refreshToken: document.getElementById('acctRefreshToken').value.trim(),
        enabled: true
      })
    });
    if (res.ok) {
      document.getElementById('acctAccessToken').value = '';
      document.getElementById('acctRefreshToken').value = '';
      toast('Saved account ' + id, 'ok');
      loadAll();
    }
  };
  let chatgptPollTimer = null;
  const stopChatGPTPoll = () => {
    if (chatgptPollTimer) { clearInterval(chatgptPollTimer); chatgptPollTimer = null; }
  };
  document.getElementById('chatgptLoginBtn').onclick = async () => {
    stopChatGPTPoll();
    const box = document.getElementById('chatgptLoginStatus');
    box.classList.remove('hidden');
    box.textContent = t('account.chatgpt_waiting');
    const res = await api('/api/v1/accounts/chatgpt/login', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ openBrowser: true })
    });
    if (!res.ok || !res.data || !res.data.authorizeUrl) {
      box.textContent = (res.data && res.data.error) || 'Failed to start ChatGPT login';
      toast(box.textContent, 'err');
      return;
    }
    box.textContent = '';
    box.appendChild(el('span', { text: t('account.chatgpt_waiting') + ' ' }));
    box.appendChild(el('a', { href: res.data.authorizeUrl, target: '_blank', rel: 'noopener noreferrer', text: 'Open Sign-In URL' }));
    let attempts = 0;
    chatgptPollTimer = setInterval(async () => {
      attempts++;
      if (attempts > 120) {
        stopChatGPTPoll();
        box.textContent = 'Sign-in timed out. Click to retry.';
        return;
      }
      const st = await api('/api/v1/accounts/chatgpt/status');
      if (!st.ok || !st.data) return;
      if (st.data.status === 'completed') {
        stopChatGPTPoll();
        box.classList.add('hidden');
        box.textContent = '';
        toast(t('account.chatgpt_done') + (st.data.email ? ': ' + st.data.email : ''), 'ok');
        loadAll();
      } else if (st.data.status === 'failed') {
        stopChatGPTPoll();
        box.textContent = st.data.error || 'ChatGPT sign-in failed';
        toast(box.textContent, 'err');
      }
    }, 1500);
  };
  document.getElementById('startOAuthBtn').onclick = async () => {
    const profile = document.getElementById('oauthProfileInput').value.trim();
    const res = await api('/api/v1/accounts/oauth/start', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ profile })
    });
    const box = document.getElementById('oauthOutput');
    box.textContent = '';
    if (res.ok && res.data && res.data.authorizeUrl) {
      box.appendChild(el('a', { href: res.data.authorizeUrl, target: '_blank', rel: 'noopener noreferrer', text: 'Open OAuth Authorize URL' }));
    } else {
      toast((res.data && res.data.error) || 'OAuth unavailable', 'warn');
    }
  };

  function renderMoreTab() {
    const fq = (document.getElementById('feed-search').value || '').trim().toLowerCase();
    const actBox = document.getElementById('activityTable');
    actBox.textContent = '';
    let items = state.activity.slice(-80).reverse();
    if (state.feedFilter === 'err') items = items.filter(ev => ev.status >= 400 || ev.error);
    if (state.feedFilter === 'stream') items = items.filter(ev => ev.stream);
    if (fq) {
      items = items.filter(ev =>
        (ev.endpoint || '').toLowerCase().includes(fq) ||
        (ev.model || '').toLowerCase().includes(fq) ||
        (ev.provider || '').toLowerCase().includes(fq) ||
        String(ev.status).includes(fq));
    }
    if (items.length === 0) {
      actBox.appendChild(el('div', { style: 'padding:12px 0;', className: 'mut', text: 'No matching operational events.' }));
    } else {
      items.forEach(ev => {
        actBox.appendChild(el('div', { className: 'list-row' }, [
          el('div', { style: 'display:flex;align-items:center;gap:7px;flex-wrap:wrap;' }, [
            el('span', { className: 'badge ' + (ev.status < 400 ? 'b-ok' : 'b-err'), text: String(ev.status) }),
            el('strong', { text: ev.endpoint || '-' }),
            el('span', { className: 'mono', text: (ev.provider || '-') + '/' + (ev.model || '-') }),
            ev.stream ? el('span', { className: 'badge b-primary', text: 'stream' }) : null
          ]),
          el('span', { className: 'mut mono', text: ev.latencyMs + 'ms · ' + (ev.totalTokens || 0) + ' tok' + (ev.error ? ' · ' + ev.error : '') })
        ]));
      });
    }

    const cfg = state.config || {};
    const rt = cfg.routing || {};
    const gr = cfg.guardrails || {};
    const agy = cfg.antigravity || {};
    if (!state.dirtyRouting) {
      document.getElementById('rtDefaultModel').value = rt.defaultModel || '';
      document.getElementById('rtFallback').checked = Boolean(rt.fallbackEnabled);
      document.getElementById('rtFallbackOrder').value = Array.isArray(rt.fallbackOrder) ? rt.fallbackOrder.join(', ') : '';
      document.getElementById('grRpm').value = String(gr.maxRequestsPerMinute ?? 120);
      document.getElementById('grConcurrent').value = String(gr.maxConcurrent ?? 16);
      document.getElementById('grRetries').value = String(gr.maxRetries ?? 1);
      document.getElementById('agyOrch').value = agy.orchestratorModel || '';
      document.getElementById('agyExec').value = agy.executorModel || '';
      document.getElementById('agySwarm').value = agy.swarmModel || '';
      document.getElementById('agyRoleMap').checked = Boolean(agy.enableRoleMapping);
      document.getElementById('agyUnlockOrch').checked = Boolean(agy.unlockOrchestrator);
      document.getElementById('agyGatewayMode').checked = Boolean(agy.gatewayMode);
    }

    const agySt = state.agyStatus || {};
    const cc = agySt.cloudCode || (state.overview && state.overview.cloudCode) || {};
    const we = agySt.winEnv || (state.overview && state.overview.winEnv) || {};
    const plug = agySt.plugin || {};
    const ccLine = cc.lastCatalogStatus
      ? ('CloudCode: HTTP ' + cc.lastCatalogStatus + ' (injected=' + (cc.injectedModels || 0) + ', native=' + (cc.nativeModels ?? '-') + ')')
      : 'CloudCode: awaiting first Antigravity catalog fetch';
    const winLine = we.supported
      ? ('WinEnv: ' + (we.active ? ('active -> ' + (we.endpoint || '')) : 'inactive'))
      : 'WinEnv: N/A';
    const plugLine = 'Plugin: ' + (plug.valid ? 'installed' : 'not installed');
    document.getElementById('sync-status-box').textContent = ccLine + ' | ' + winLine + ' | ' + plugLine;

    if (agySt.snippet) {
      document.getElementById('agy-snippet-pre').textContent = typeof agySt.snippet === 'string'
        ? agySt.snippet
        : JSON.stringify(agySt.snippet, null, 2);
    }
  }

  document.getElementById('feed-qf').onclick = (e) => {
    const btn = e.target.closest('.seg-btn');
    if (!btn) return;
    state.feedFilter = btn.getAttribute('data-q');
    document.querySelectorAll('#feed-qf .seg-btn').forEach(b => b.classList.toggle('active', b === btn));
    renderMoreTab();
  };
  document.getElementById('feed-search').oninput = renderMoreTab;

  ['rtDefaultModel', 'rtFallbackOrder', 'agyOrch', 'agyExec', 'agySwarm', 'grRpm', 'grConcurrent', 'grRetries'].forEach(id => {
    const elNode = document.getElementById(id);
    if (elNode) elNode.oninput = () => {
      state.dirtyRouting = true;
      document.getElementById('btn-save').classList.remove('hidden');
    };
  });
  ['rtFallback', 'agyRoleMap', 'agyUnlockOrch', 'agyGatewayMode'].forEach(id => {
    const elNode = document.getElementById(id);
    if (elNode) elNode.onchange = () => {
      state.dirtyRouting = true;
      document.getElementById('btn-save').classList.remove('hidden');
    };
  });

  function buildRoutingPayload() {
    const baseGr = (state.config && state.config.guardrails) || {};
    const baseAgy = (state.config && state.config.antigravity) || {};
    return {
      routing: {
        defaultModel: document.getElementById('rtDefaultModel').value.trim(),
        fallbackEnabled: document.getElementById('rtFallback').checked,
        fallbackOrder: document.getElementById('rtFallbackOrder').value.split(',').map(s => s.trim()).filter(Boolean)
      },
      guardrails: Object.assign({}, baseGr, {
        maxRequestsPerMinute: parseInt(document.getElementById('grRpm').value || '120', 10),
        maxConcurrent: parseInt(document.getElementById('grConcurrent').value || '16', 10),
        maxRetries: parseInt(document.getElementById('grRetries').value || '1', 10)
      }),
      antigravity: Object.assign({}, baseAgy, {
        orchestratorModel: document.getElementById('agyOrch').value.trim(),
        executorModel: document.getElementById('agyExec').value.trim(),
        swarmModel: document.getElementById('agySwarm').value.trim(),
        enableRoleMapping: document.getElementById('agyRoleMap').checked,
        unlockOrchestrator: document.getElementById('agyUnlockOrch').checked,
        gatewayMode: document.getElementById('agyGatewayMode').checked
      })
    };
  }

  async function saveRoutingAndModes() {
    const res = await api('/api/v1/routing', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(buildRoutingPayload())
    });
    logDiag('POST /api/v1/routing', res);
    if (res.ok) {
      state.dirtyRouting = false;
      document.getElementById('btn-save').classList.add('hidden');
      toast('Saved & reloaded routes', 'ok');
      loadAll();
    } else {
      toast((res.data && res.data.error) || ('HTTP ' + res.status), 'err');
    }
  }
  document.getElementById('saveRoutingBtn').onclick = saveRoutingAndModes;
  document.getElementById('saveSlotsBtn').onclick = saveRoutingAndModes;
  document.getElementById('btn-save').onclick = saveRoutingAndModes;

  document.getElementById('syncDryBtn').onclick = async () => {
    const target = document.getElementById('syncTarget').value;
    const res = await api('/api/v1/antigravity/sync', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ target, dryRun: true })
    });
    logDiag('POST /api/v1/antigravity/sync (dry-run)', res);
    toast(res.ok ? ('Preview: changed=' + Boolean(res.data && res.data.changed)) : ('HTTP ' + res.status), res.ok ? 'ok' : 'err');
  };
  document.getElementById('syncApplyBtn').onclick = async () => {
    if (state.dirtyRouting) await saveRoutingAndModes();
    const target = document.getElementById('syncTarget').value;
    const res = await api('/api/v1/antigravity/sync', {
      method: 'POST', headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ target, dryRun: false })
    });
    logDiag('POST /api/v1/antigravity/sync (apply)', res);
    if (res.ok) {
      toast('Synced target "' + target + '"', 'ok');
      if (res.data && res.data.changed) {
        document.getElementById('alert-restart').classList.remove('hidden');
      }
      loadAll();
    } else {
      toast((res.data && res.data.error) || ('HTTP ' + res.status), 'err');
    }
  };
  document.getElementById('syncRemoveBtn').onclick = () => {
    const target = document.getElementById('syncTarget').value;
    askConfirm('Remove Antigravity integration', 'Remove Arg-Luna owned entries for target "' + target + '"?', 'Remove', async () => {
      const res = await api('/api/v1/antigravity/sync', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ target, dryRun: false, remove: true })
      });
      logDiag('POST /api/v1/antigravity/sync (remove)', res);
      if (res.ok) {
        toast('Removed owned integration entries, plugin, and auto-start', 'ok');
        document.getElementById('alert-restart').classList.remove('hidden');
        loadAll();
      }
    });
  };
  document.getElementById('btn-copy-snippet').onclick = async () => {
    try {
      await navigator.clipboard.writeText(document.getElementById('agy-snippet-pre').textContent);
      toast('Snippet copied', 'ok');
    } catch (_) {}
  };

  function renderAdvancedTab() {}

  document.getElementById('btn-export-config').onclick = async () => {
    const fmt = document.getElementById('transfer-format').value;
    const path = fmt === 'base64' ? '/api/v1/config/export/base64' : '/api/v1/config/export';
    const res = await api(path);
    logDiag('GET ' + path, res);
    if (res.ok && res.data) {
      document.getElementById('transfer-data').value = typeof res.data.data === 'string'
        ? res.data.data
        : JSON.stringify(res.data.config || res.data, null, 2);
      toast('Exported redacted config', 'ok');
    }
  };
  document.getElementById('btn-copy-transfer').onclick = async () => {
    try {
      await navigator.clipboard.writeText(document.getElementById('transfer-data').value);
      toast('Copied to clipboard', 'ok');
    } catch (_) {}
  };
  document.getElementById('btn-import-config').onclick = () => {
    const data = document.getElementById('transfer-data').value.trim();
    const mode = document.getElementById('transfer-mode').value;
    if (!data) { toast('Paste configuration data first', 'warn'); return; }
    const doImport = async () => {
      const res = await api('/api/v1/config/import', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ data, mode })
      });
      logDiag('POST /api/v1/config/import', res);
      if (res.ok) {
        toast('Imported config (' + mode + ')', 'ok');
        if (res.data && res.data.settingsChanged) document.getElementById('alert-restart').classList.remove('hidden');
        loadAll();
      } else {
        toast((res.data && res.data.error) || ('HTTP ' + res.status), 'err');
      }
    };
    if (mode === 'replace') {
      askConfirm('Replace configuration', 'Replacing configuration overwrites current providers and routing.', 'Replace', doImport);
    } else {
      doImport();
    }
  };

  document.getElementById('reloadBtn').onclick = async () => {
    const res = await api('/api/v1/reload', { method: 'POST' });
    logDiag('POST /api/v1/reload', res);
    if (res.ok) { toast('Config reloaded', 'ok'); loadAll(); }
  };
  document.getElementById('pluginStatusBtn').onclick = async () => {
    const res = await api('/api/v1/plugin/status');
    logDiag('GET /api/v1/plugin/status', res);
    toast(res.ok ? ('Plugin valid: ' + Boolean(res.data && res.data.valid)) : ('Plugin not configured -> HTTP ' + res.status), res.ok ? 'ok' : 'warn');
  };
  document.getElementById('checkUpdateBtn').onclick = async () => {
    const res = await api('/api/v1/update/check');
    logDiag('GET /api/v1/update/check', res);
    if (res.ok && res.data) {
      const d = res.data;
      const link = document.getElementById('update-release-link');
      if (d.releaseUrl) { link.href = d.releaseUrl; link.classList.remove('hidden'); }
      toast(d.updateAvailable ? ('Update available: ' + d.latestVersion) : 'Up to date', d.updateAvailable ? 'warn' : 'ok');
    }
  };

  syncTheme();
  applyLang(state.lang);
  loadAll();
})();
