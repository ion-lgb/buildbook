(function () {
  'use strict';

  /* ========================================================================
   * 1. Verified v1.1.0 Release Baseline & Live GitHub Hydration
   * ======================================================================== */
  var REPO = 'ion-lgb/buildbook';
  var BASELINE_RELEASE = {
    tagName: 'v1.1.0',
    name: 'BuildBook v1.1.0',
    publishedAt: '2026-12-03T18:28:18Z',
    releaseUrl: 'https://github.com/ion-lgb/buildbook/releases/tag/v1.1.0',
    assets: {
      macosDmg: {
        name: 'BuildBook-v1.1.0-macOS-universal.dmg',
        url: 'https://github.com/ion-lgb/buildbook/releases/download/v1.1.0/BuildBook-v1.1.0-macOS-universal.dmg',
        size: 15973830,
        sha256: '9773c00ca2e95ea8d6e461eb2dac336f5171a8f0870a02adbf00404586f06882',
      },
      macosZip: {
        name: 'BuildBook-v1.1.0-macOS-universal.zip',
        url: 'https://github.com/ion-lgb/buildbook/releases/download/v1.1.0/BuildBook-v1.1.0-macOS-universal.zip',
        size: 14517769,
        sha256: '30155ef687c76807abd54926ae99eda7f4a188ba43818a6e2f6f01e924051c9c',
      },
      windowsExe: {
        name: 'BuildBook-v1.1.0-windows-amd64-setup.exe',
        url: 'https://github.com/ion-lgb/buildbook/releases/download/v1.1.0/BuildBook-v1.1.0-windows-amd64-setup.exe',
        size: 9764459,
        sha256: '2c0f8e76bbccc2a60025464b637d6b7b53bb7be769f9ac8cd6c5fcb218764306',
      },
      windowsZip: {
        name: 'BuildBook-v1.1.0-windows-amd64-portable.zip',
        url: 'https://github.com/ion-lgb/buildbook/releases/download/v1.1.0/BuildBook-v1.1.0-windows-amd64-portable.zip',
        size: 8058918,
        sha256: 'a39a25582918992bb27072a40f391af41abfdebd12c8e0fca97572b098f8777b',
      },
      linuxDeb: {
        name: 'BuildBook-v1.1.0-linux-amd64.deb',
        url: 'https://github.com/ion-lgb/buildbook/releases/download/v1.1.0/BuildBook-v1.1.0-linux-amd64.deb',
        size: 6509766,
        sha256: '8236c20253a6e7335e13d0c96a8336869b2e5055a814944cf73c16f1fd72e3a7',
      },
      linuxTar: {
        name: 'BuildBook-v1.1.0-linux-amd64.tar.gz',
        url: 'https://github.com/ion-lgb/buildbook/releases/download/v1.1.0/BuildBook-v1.1.0-linux-amd64.tar.gz',
        size: 7562929,
        sha256: 'fae061015c963b9245e4685cf0128f36635441f583e164a737046632532dc13c',
      },
      sha256File: {
        name: 'SHA256SUMS.txt',
        url: 'https://github.com/ion-lgb/buildbook/releases/download/v1.1.0/SHA256SUMS.txt',
        size: 624,
        sha256: 'e21d7546f154bd4c06c015f640bd53ea9634de4b6c23d486b5db1693c971c8e7',
      },
    },
  };

  var currentRelease = JSON.parse(JSON.stringify(BASELINE_RELEASE));
  var detectedOS = detectOS();
  var activeVerifyOS = detectedOS;

  function detectOS() {
    var uaDataPlatform =
      navigator.userAgentData && navigator.userAgentData.platform
        ? navigator.userAgentData.platform
        : '';
    var raw = (uaDataPlatform + ' ' + (navigator.platform || '') + ' ' + (navigator.userAgent || '')).toLowerCase();
    if (raw.indexOf('mac') !== -1 || raw.indexOf('darwin') !== -1) {
      return 'macos';
    }
    if (raw.indexOf('win') !== -1) {
      return 'windows';
    }
    if (raw.indexOf('linux') !== -1 && raw.indexOf('android') === -1) {
      return 'linux';
    }
    return 'windows';
  }

  function formatBytes(bytes) {
    var num = Number(bytes) || 0;
    if (num <= 0) return '—';
    var mb = num / (1024 * 1024);
    if (mb >= 1) {
      return mb.toFixed(2) + ' MB';
    }
    return (num / 1024).toFixed(1) + ' KB';
  }

  function formatDateYMD(isoStr) {
    if (!isoStr) return '2026-12-03';
    return String(isoStr).slice(0, 10);
  }

  function stripShaPrefix(digest) {
    if (!digest) return '';
    return String(digest).replace(/^sha256:/i, '').trim();
  }

  function applyReleaseUI() {
    var rel = currentRelease;
    var assets = rel.assets;

    // Header / Hero metadata
    setText('hero-version-tag', 'RELEASE ' + rel.tagName);
    setText('download-version-badge', rel.tagName + ' · 最新正式版');
    setText('download-release-date', '发布于 ' + formatDateYMD(rel.publishedAt));

    var relLink = document.getElementById('download-release-link');
    if (relLink) {
      relLink.href = rel.releaseUrl;
    }

    // Platform download links & file sizes
    bindAssetLink('dl-macos-dmg', 'size-macos-dmg', assets.macosDmg);
    bindAssetLink('dl-macos-zip', 'size-macos-zip', assets.macosZip);
    bindAssetLink('dl-windows-exe', 'size-windows-exe', assets.windowsExe);
    bindAssetLink('dl-windows-zip', 'size-windows-zip', assets.windowsZip);
    bindAssetLink('dl-linux-deb', 'size-linux-deb', assets.linuxDeb);
    bindAssetLink('dl-linux-tar', 'size-linux-tar', assets.linuxTar);

    var shaFileEl = document.getElementById('dl-sha256-file');
    if (shaFileEl && assets.sha256File) {
      shaFileEl.href = assets.sha256File.url;
    }

    // Highlight detected OS card & update Hero primary CTA
    var osCards = document.querySelectorAll('#platform-cards .platform-card');
    for (var i = 0; i < osCards.length; i++) {
      var card = osCards[i];
      if (card.getAttribute('data-os') === detectedOS) {
        card.classList.add('is-recommended');
      } else {
        card.classList.remove('is-recommended');
      }
    }

    var primaryAsset = assets.windowsExe;
    var heroLabel = '下载 BuildBook (Windows)';
    if (detectedOS === 'macos') {
      primaryAsset = assets.macosDmg;
      heroLabel = '下载 BuildBook (macOS)';
    } else if (detectedOS === 'linux') {
      primaryAsset = assets.linuxDeb;
      heroLabel = '下载 BuildBook (Linux .deb)';
    }

    var heroBtn = document.getElementById('hero-download-btn');
    if (heroBtn && primaryAsset) {
      heroBtn.href = primaryAsset.url;
    }
    setText('hero-download-label', heroLabel);
    if (primaryAsset) {
      setText(
        'hero-asset-summary',
        rel.tagName + ' · ' + primaryAsset.name + ' · ' + formatBytes(primaryAsset.size)
      );
    }

    renderSha256List();
    renderVerifyCommand();
  }

  function bindAssetLink(linkId, sizeId, asset) {
    if (!asset) return;
    var el = document.getElementById(linkId);
    if (el) {
      el.href = asset.url;
    }
    setText(sizeId, formatBytes(asset.size));
  }

  function hydrateLatestRelease() {
    if (typeof fetch !== 'function') return;
    var controller = typeof AbortController !== 'undefined' ? new AbortController() : null;
    var timerId = null;
    if (controller) {
      timerId = window.setTimeout(function () {
        controller.abort();
      }, 4500);
    }

    fetch('https://api.github.com/repos/' + REPO + '/releases/latest', {
      headers: { Accept: 'application/vnd.github+json' },
      signal: controller ? controller.signal : undefined,
    })
      .then(function (resp) {
        if (!resp.ok) throw new Error('HTTP ' + resp.status);
        return resp.json();
      })
      .then(function (data) {
        if (!data || !data.tag_name || !Array.isArray(data.assets) || data.assets.length === 0) {
          return;
        }
        var next = {
          tagName: data.tag_name,
          name: data.name || 'BuildBook ' + data.tag_name,
          publishedAt: data.published_at || currentRelease.publishedAt,
          releaseUrl: data.html_url || currentRelease.releaseUrl,
          assets: JSON.parse(JSON.stringify(currentRelease.assets)),
        };

        for (var i = 0; i < data.assets.length; i++) {
          var a = data.assets[i];
          var name = a.name || '';
          var item = {
            name: name,
            url: a.browser_download_url,
            size: a.size || 0,
            sha256: stripShaPrefix(a.digest) || '',
          };
          if (/macOS-universal\.dmg$/i.test(name)) {
            next.assets.macosDmg = mergeShaIfEmpty(item, currentRelease.assets.macosDmg);
          } else if (/macOS-universal\.zip$/i.test(name)) {
            next.assets.macosZip = mergeShaIfEmpty(item, currentRelease.assets.macosZip);
          } else if (/windows-amd64-setup\.exe$/i.test(name)) {
            next.assets.windowsExe = mergeShaIfEmpty(item, currentRelease.assets.windowsExe);
          } else if (/windows-amd64-portable\.zip$/i.test(name)) {
            next.assets.windowsZip = mergeShaIfEmpty(item, currentRelease.assets.windowsZip);
          } else if (/linux-amd64\.deb$/i.test(name)) {
            next.assets.linuxDeb = mergeShaIfEmpty(item, currentRelease.assets.linuxDeb);
          } else if (/linux-amd64\.tar\.gz$/i.test(name)) {
            next.assets.linuxTar = mergeShaIfEmpty(item, currentRelease.assets.linuxTar);
          } else if (name === 'SHA256SUMS.txt') {
            next.assets.sha256File = mergeShaIfEmpty(item, currentRelease.assets.sha256File);
          }
        }

        currentRelease = next;
        applyReleaseUI();
      })
      .catch(function () {
        // Silent fallback to embedded v1.1.0 baseline when offline or rate-limited
      })
      .finally(function () {
        if (timerId) window.clearTimeout(timerId);
      });
  }

  function mergeShaIfEmpty(incoming, existing) {
    if (!incoming.sha256 && existing && incoming.name === existing.name) {
      incoming.sha256 = existing.sha256;
    }
    return incoming;
  }

  function renderSha256List() {
    var container = document.getElementById('sha256-list');
    if (!container) return;

    var orderKeys = ['macosDmg', 'macosZip', 'windowsExe', 'windowsZip', 'linuxDeb', 'linuxTar'];
    container.innerHTML = '';

    for (var i = 0; i < orderKeys.length; i++) {
      var asset = currentRelease.assets[orderKeys[i]];
      if (!asset) continue;

      var row = document.createElement('div');
      row.className = 'sha-row';

      var nameEl = document.createElement('span');
      nameEl.className = 'sha-name mono';
      nameEl.textContent = asset.name;
      nameEl.title = asset.name;

      var rightEl = document.createElement('div');
      rightEl.className = 'sha-right';

      var hashEl = document.createElement('span');
      hashEl.className = 'sha-hash tabular';
      hashEl.textContent = asset.sha256
        ? asset.sha256.slice(0, 12) + '…' + asset.sha256.slice(-8)
        : '见 SHA256SUMS.txt';
      if (asset.sha256) {
        hashEl.title = asset.sha256;
      }

      var copyBtn = document.createElement('button');
      copyBtn.type = 'button';
      copyBtn.className = 'ledger-copy-btn';
      copyBtn.textContent = asset.sha256 ? '复制' : '下载';
      (function (targetAsset) {
        copyBtn.addEventListener('click', function () {
          if (targetAsset.sha256) {
            copyToClipboard(targetAsset.sha256, '已复制 ' + targetAsset.name + ' 的 SHA-256');
          } else {
            window.open(currentRelease.assets.sha256File.url, '_blank', 'noopener');
          }
        });
      })(asset);

      rightEl.appendChild(hashEl);
      rightEl.appendChild(copyBtn);
      row.appendChild(nameEl);
      row.appendChild(rightEl);
      container.appendChild(row);
    }
  }

  function getVerifyCommand(os) {
    var a = currentRelease.assets;
    if (os === 'macos') {
      return 'shasum -a 256 ~/Downloads/' + a.macosDmg.name;
    }
    if (os === 'windows') {
      return 'Get-FileHash "$HOME\\Downloads\\' + a.windowsExe.name + '" -Algorithm SHA256';
    }
    return 'sha256sum ~/Downloads/' + a.linuxDeb.name;
  }

  function renderVerifyCommand() {
    var cmdEl = document.getElementById('verify-cmd-text');
    if (cmdEl) {
      cmdEl.textContent = getVerifyCommand(activeVerifyOS);
    }
    var tabs = document.querySelectorAll('#verify-cmd-tabs .cmd-tab');
    for (var i = 0; i < tabs.length; i++) {
      var btn = tabs[i];
      if (btn.getAttribute('data-cmd-os') === activeVerifyOS) {
        btn.classList.add('is-active');
      } else {
        btn.classList.remove('is-active');
      }
    }
  }

  /* ========================================================================
   * 2. Theme Toggle & Toast Utility
   * ======================================================================== */
  var toastTimer = null;

  function showToast(msg) {
    var el = document.getElementById('toast');
    if (!el) return;
    el.textContent = msg;
    el.classList.add('is-visible');
    if (toastTimer) window.clearTimeout(toastTimer);
    toastTimer = window.setTimeout(function () {
      el.classList.remove('is-visible');
    }, 2400);
  }

  function copyToClipboard(text, successMsg) {
    if (navigator.clipboard && navigator.clipboard.writeText) {
      navigator.clipboard
        .writeText(text)
        .then(function () {
          showToast(successMsg || '已复制到剪贴板');
        })
        .catch(function () {
          legacyCopy(text, successMsg);
        });
      return;
    }
    legacyCopy(text, successMsg);
  }

  function legacyCopy(text, successMsg) {
    var ta = document.createElement('textarea');
    ta.value = text;
    ta.style.position = 'fixed';
    ta.style.opacity = '0';
    document.body.appendChild(ta);
    ta.focus();
    ta.select();
    try {
      document.execCommand('copy');
      showToast(successMsg || '已复制到剪贴板');
    } catch (e) {
      showToast('复制失败，请手动选中文本复制');
    }
    document.body.removeChild(ta);
  }

  function initThemeToggle() {
    var btn = document.getElementById('theme-toggle');
    if (!btn) return;
    btn.addEventListener('click', function () {
      var current = document.documentElement.getAttribute('data-theme');
      var next = current === 'dark' ? 'light' : 'dark';
      document.documentElement.setAttribute('data-theme', next);
      try {
        localStorage.setItem('buildbook_site_theme', next);
      } catch (e) {}
    });
  }

  /* ========================================================================
   * 3. Interactive Product Demo Data (16 Columns & Realistic Hardware)
   * ======================================================================== */
  var HARDWARE_CATEGORIES = ['CPU', '主板', '内存', '硬盘', '电源', '机箱', 'GPU', '网卡', '阵列卡', '其他'];

  var DEMO_ORDERS = [
    {
      id: 1,
      orderDate: '2026-12-03',
      salesperson: '张明',
      customer: '杭州智算中心',
      searchTokens: 'zm 张明 hzzszx 杭州智算中心 intel xeon 6430 cw 超微 x13dei sx 三星 64g ddr5 pm9a3 1t ytl 英特尔 p5520 u.2 xj 希捷 16t hdd 长城 2000w x710 9560',
      hardware: {
        CPU: 'Intel Xeon Gold 6430 ×2',
        主板: '超微 X13DEI-T',
        内存: '三星 64G DDR5 4800 ×8',
        硬盘: '三星 PM9A3 1T M.2 / 英特尔 P5520 7.68T NVMe U.2 ×2 / 希捷 16T 企业级 HDD ×4',
        电源: '长城 2000W 冗余白金',
        机箱: '超微 CSE-825 2U 8盘位',
        GPU: '',
        网卡: 'Intel X710-DA2 双口万兆',
        阵列卡: 'Broadcom 9560-8i',
        其他: '',
      },
      machineQty: 4,
      unitAmount: 150,
      totalAmount: 600,
    },
    {
      id: 2,
      orderDate: '2026-12-03',
      salesperson: '陈伟',
      customer: '深空大模型实验室',
      searchTokens: 'cw 陈伟 skdmxsys 深空大模型 amd epyc 9654 超微 h13dsg 海力士 96g ddr5 三星 pm9a3 cm7-r u.3 台达 3000w 4u gpu rtx 4090 24g cx6 100g 导轨 光模块',
      hardware: {
        CPU: 'AMD EPYC 9654 ×2',
        主板: '超微 H13DSG-O-CPU',
        内存: '海力士 96G DDR5 4800 ×12',
        硬盘: '三星 PM9A3 1.92T U.2 ×2 / 铠侠 CM7-R 7.68T U.3 ×4',
        电源: '台达 3000W 钛金冗余 ×2',
        机箱: '4U 8卡 GPU 液冷机箱',
        GPU: 'NVIDIA RTX 4090 24G 涡轮 ×4',
        网卡: 'Mellanox ConnectX-6 100G',
        阵列卡: '',
        其他: '导轨 + 100G 光模块 ×2',
      },
      machineQty: 2,
      unitAmount: 360,
      totalAmount: 720,
    },
    {
      id: 3,
      orderDate: '2026-12-02',
      salesperson: '张明',
      customer: '华东云节点',
      searchTokens: 'zm 张明 hdyjd 华东云节点 intel xeon 4410y 华硕 hs z13pe 美光 mg 32g ddr5 致态 zt tiplus7100 1t 希捷 exos 18t 振华 1300w 勤诚 2u i350 lsi 9460',
      hardware: {
        CPU: 'Intel Xeon Silver 4410Y ×2',
        主板: '华硕 Z13PE-D16',
        内存: '美光 32G DDR5 ×8',
        硬盘: '致态 TiPlus7100 1T / 希捷 Exos 18T ×6',
        电源: '振华 1300W 冗余',
        机箱: '勤诚 2U 12盘位',
        GPU: '',
        网卡: 'Intel I350-T4 四口千兆',
        阵列卡: 'LSI 9460-16i',
        其他: '',
      },
      machineQty: 5,
      unitAmount: 120,
      totalAmount: 600,
    },
    {
      id: 4,
      orderDate: '2026-12-02',
      salesperson: '林峰',
      customer: '北辰视觉科技',
      searchTokens: 'lf 林峰 bcsjkj 北辰视觉科技 intel xeon 6338 cw 超微 x12dpg sx 三星 64g ddr4 ytl 英特尔 p5520 3.84t u.2 长城 2400w 联力 4u nvidia rtx 4090 e810 25g',
      hardware: {
        CPU: 'Intel Xeon Gold 6338 ×2',
        主板: '超微 X12DPG-QT6',
        内存: '三星 64G DDR4 3200 ×8',
        硬盘: '英特尔 P5520 3.84T U.2 ×2',
        电源: '长城 2400W 钛金冗余 ×2',
        机箱: '联力 4U 机架式',
        GPU: 'NVIDIA RTX 4090 24G 涡轮 ×2',
        网卡: 'Intel E810-XXVDA2 双口25G',
        阵列卡: '',
        其他: '',
      },
      machineQty: 3,
      unitAmount: 260,
      totalAmount: 780,
    },
    {
      id: 5,
      orderDate: '2026-12-01',
      salesperson: '陈伟',
      customer: '深空大模型实验室',
      searchTokens: 'cw 陈伟 skdmxsys 深空大模型 amd epyc 9354 jj 技嘉 mz73 sx 三星 64g ddr5 pm9a3 3.84t u.2 台达 2000w 2u nvidia l40s 48g cx6 100g',
      hardware: {
        CPU: 'AMD EPYC 9354 ×2',
        主板: '技嘉 MZ73-LM0',
        内存: '三星 64G DDR5 4800 ×8',
        硬盘: '三星 PM9A3 3.84T U.2 ×4',
        电源: '台达 2000W 冗余',
        机箱: '2U 高密 GPU 机箱',
        GPU: 'NVIDIA L40S 48G ×2',
        网卡: 'Mellanox ConnectX-6 100G',
        阵列卡: '',
        其他: '',
      },
      machineQty: 2,
      unitAmount: 280,
      totalAmount: 560,
    },
    {
      id: 6,
      orderDate: '2026-12-01',
      salesperson: '林峰',
      customer: '星河数据服务',
      searchTokens: 'lf 林峰 xhsjfw 星河数据服务 intel xeon e-2388g cw 超微 x12sth jst 金士顿 32g ddr4 sx 三星 pm893 960g sata 海韵 850w 1u',
      hardware: {
        CPU: 'Intel Xeon E-2388G',
        主板: '超微 X12STH-F',
        内存: '金士顿 32G DDR4 ECC ×4',
        硬盘: '三星 PM893 960G SATA ×2',
        电源: '海韵 850W 冗余',
        机箱: '超微 CSE-813M 1U',
        GPU: '',
        网卡: '',
        阵列卡: '',
        其他: '',
      },
      machineQty: 2,
      unitAmount: 90,
      totalAmount: 180,
    },
  ];

  var demoState = {
    activeTab: 'workbench',
    keyword: '',
    salesperson: '',
    hideEmptyCols: false,
    activeSheet: 'sheet1',
  };

  function formatMoney(val) {
    return Number(val || 0).toLocaleString('zh-CN');
  }

  function getFilteredOrders() {
    var kw = demoState.keyword.trim().toLowerCase();
    var sp = demoState.salesperson.trim();
    var tokens = kw ? kw.split(/\s+/).filter(Boolean) : [];

    return DEMO_ORDERS.filter(function (o) {
      if (sp && o.salesperson !== sp) return false;
      if (tokens.length === 0) return true;
      var hay = (
        o.orderDate +
        ' ' +
        o.salesperson +
        ' ' +
        o.customer +
        ' ' +
        o.searchTokens +
        ' ' +
        HARDWARE_CATEGORIES.map(function (c) {
          return o.hardware[c] || '';
        }).join(' ')
      ).toLowerCase();

      return tokens.every(function (t) {
        return hay.indexOf(t) !== -1;
      });
    });
  }

  function formatSingleOrderText(order) {
    var lines = ['日期：' + order.orderDate, '业务：' + order.salesperson + ' ｜ 客户：' + order.customer];
    for (var i = 0; i < HARDWARE_CATEGORIES.length; i++) {
      var cat = HARDWARE_CATEGORIES[i];
      var val = (order.hardware[cat] || '').trim();
      if (val) {
        lines.push(cat + '：' + val);
      }
    }
    lines.push('台数：' + order.machineQty + '台 ｜ 单台：' + order.unitAmount + '元 ｜ 金额：' + order.totalAmount + '元');
    return lines.join('\n');
  }

  function renderWorkbenchTable() {
    var list = getFilteredOrders();
    var headEl = document.getElementById('demo-table-head');
    var bodyEl = document.getElementById('demo-table-body');
    var hideBtn = document.getElementById('demo-hide-empty');

    // Compute totals
    var totalMachines = 0;
    var totalAmount = 0;
    for (var i = 0; i < list.length; i++) {
      totalMachines += list[i].machineQty;
      totalAmount += list[i].totalAmount;
    }

    setText('demo-stat-orders', list.length + ' 单');
    setText('demo-stat-machines', totalMachines + ' 台');
    setText('demo-stat-amount', '¥ ' + formatMoney(totalAmount));
    setText('win-active-count', String(DEMO_ORDERS.length));

    // Determine visible hardware columns
    var visibleCats = HARDWARE_CATEGORIES.filter(function (cat) {
      if (!demoState.hideEmptyCols || list.length === 0) return true;
      return list.some(function (o) {
        return Boolean((o.hardware[cat] || '').trim());
      });
    });
    var hiddenCount = HARDWARE_CATEGORIES.length - visibleCats.length;

    if (hideBtn) {
      hideBtn.setAttribute('aria-pressed', demoState.hideEmptyCols ? 'true' : 'false');
      if (demoState.hideEmptyCols) {
        hideBtn.classList.add('is-active');
        hideBtn.textContent = hiddenCount > 0 ? '已隐藏 ' + hiddenCount + ' 空列' : '隐藏空列';
      } else {
        hideBtn.classList.remove('is-active');
        hideBtn.textContent = '隐藏空列';
      }
    }

    if (!headEl || !bodyEl) return;

    // Header
    var headHtml = '<tr><th>日期</th><th>业务</th><th>客户</th>';
    for (var c = 0; c < visibleCats.length; c++) {
      headHtml += '<th>' + visibleCats[c] + '</th>';
    }
    headHtml += '<th class="col-num">台数</th><th class="col-num">单台金额</th><th class="col-num">金额</th><th>操作</th></tr>';
    headEl.innerHTML = headHtml;

    // Rows
    bodyEl.innerHTML = '';
    if (list.length === 0) {
      var emptyTr = document.createElement('tr');
      var emptyTd = document.createElement('td');
      emptyTd.colSpan = visibleCats.length + 7;
      emptyTd.style.textAlign = 'center';
      emptyTd.style.padding = '28px 12px';
      emptyTd.style.color = 'var(--ink-muted)';
      emptyTd.textContent = '当前筛选条件无匹配装机单，请清空关键词或切换业务员筛选。';
      emptyTr.appendChild(emptyTd);
      bodyEl.appendChild(emptyTr);
      return;
    }

    for (var r = 0; r < list.length; r++) {
      var order = list[r];
      var tr = document.createElement('tr');

      tr.appendChild(createCell(order.orderDate, 'tabular'));
      tr.appendChild(createCell(order.salesperson, ''));
      tr.appendChild(createCell(order.customer, ''));

      for (var k = 0; k < visibleCats.length; k++) {
        var catName = visibleCats[k];
        var val = (order.hardware[catName] || '').trim();
        tr.appendChild(createCell(val || '—', val ? '' : 'cell-empty'));
      }

      tr.appendChild(createCell(String(order.machineQty), 'col-num'));
      tr.appendChild(createCell('¥ ' + formatMoney(order.unitAmount), 'col-num'));
      tr.appendChild(createCell('¥ ' + formatMoney(order.totalAmount), 'col-money'));

      var actionTd = document.createElement('td');
      var copyBtn = document.createElement('button');
      copyBtn.type = 'button';
      copyBtn.className = 'ledger-copy-btn';
      copyBtn.textContent = '复制配置';
      (function (targetOrder) {
        copyBtn.addEventListener('click', function () {
          copyToClipboard(
            formatSingleOrderText(targetOrder),
            '已复制「' + targetOrder.customer + '」单行配置到剪贴板'
          );
        });
      })(order);
      actionTd.appendChild(copyBtn);
      tr.appendChild(actionTd);

      bodyEl.appendChild(tr);
    }
  }

  function createCell(text, className) {
    var td = document.createElement('td');
    if (className) td.className = className;
    td.textContent = text;
    return td;
  }

  /* ========================================================================
   * 4. Pinyin Autocomplete Playground & Multi-Drive Hardware Composer
   * ======================================================================== */
  var DICT_ITEMS = [
    { cat: '主板', text: '超微 X13DEI-T', initials: 'cwx13deit', full: 'chaoweix13deit', count: 42 },
    { cat: '主板', text: '超微 H13DSG-O-CPU', initials: 'cwh13dsgocpu', full: 'chaoweih13dsgocpu', count: 29 },
    { cat: '机箱', text: '超微 CSE-825 2U 8盘位', initials: 'cwcse8252u8pw', full: 'chaoweicse8252u8panwei', count: 35 },
    { cat: '主板', text: '超微 X12DPG-QT6', initials: 'cwx12dpgqt6', full: 'chaoweix12dpgqt6', count: 18 },
    { cat: '硬盘', text: '三星 PM9A3 1T M.2', initials: 'sxpm9a31tm2', full: 'sanxingpm9a31tm2', count: 56 },
    { cat: '硬盘', text: '三星 PM9A3 1.92T U.2', initials: 'sxpm9a3192tu2', full: 'sanxingpm9a3192tu2', count: 38 },
    { cat: '内存', text: '三星 64G DDR5 4800', initials: 'sx64gddr54800', full: 'sanxing64gddr54800', count: 74 },
    { cat: '硬盘', text: '三星 PM893 960G SATA', initials: 'sxpm893960gsata', full: 'sanxingpm893960gsata', count: 24 },
    { cat: '硬盘', text: '英特尔 P5520 7.68T NVMe U.2', initials: 'ytlp5520768tnvmeu2', full: 'yingteerp5520768tnvmeu2', count: 49 },
    { cat: '硬盘', text: '英特尔 P5520 3.84T U.2', initials: 'ytlp5520384tu2', full: 'yingteerp5520384tu2', count: 31 },
    { cat: '硬盘', text: '希捷 16T 企业级 HDD', initials: 'xj16tqyjHdd', full: 'xijie16tqiyejihdd', count: 44 },
    { cat: '硬盘', text: '铠侠 CM7-R 7.68T U.3', initials: 'kxcm7r768tu3', full: 'kaixiacm7r768tu3', count: 21 },
    { cat: 'GPU', text: 'NVIDIA RTX 4090 24G 涡轮', initials: 'nvidiartx409024gwl', full: 'nvidiartx409024gwolun', count: 53 },
    { cat: 'GPU', text: 'NVIDIA L40S 48G', initials: 'nvidial40s48g', full: 'nvidial40s48g', count: 27 },
    { cat: 'CPU', text: 'Intel Xeon Gold 6430', initials: 'intelxeongold6430', full: 'intelxeongold6430', count: 33 },
    { cat: 'CPU', text: 'AMD EPYC 9654', initials: 'amdepyc9654', full: 'amdepyc9654', count: 25 },
    { cat: '业务', text: '张明', initials: 'zm', full: 'zhangming', count: 68 },
    { cat: '业务', text: '陈伟', initials: 'cw', full: 'chenwei', count: 51 },
  ];

  var pinyinSelectedIndex = 0;

  function scoreDictItem(item, query) {
    var q = query.trim().toLowerCase();
    if (!q) return 1;
    var lower = item.text.toLowerCase();
    var init = item.initials.toLowerCase();
    var full = item.full.toLowerCase();

    if (lower === q) return 100;
    if (lower.indexOf(q) === 0) return 90;
    if (lower.indexOf(q) !== -1) return 80;
    if (init.indexOf(q) === 0) return 75;
    if (init.indexOf(q) !== -1) return 65;
    if (full.indexOf(q) === 0) return 60;
    if (full.indexOf(q) !== -1) return 50;

    var tokens = q.split(/\s+/).filter(Boolean);
    if (tokens.length > 1) {
      var allMatch = tokens.every(function (t) {
        return lower.indexOf(t) !== -1 || init.indexOf(t) !== -1 || full.indexOf(t) !== -1;
      });
      if (allMatch) return 45;
    }
    return 0;
  }

  function getPinyinMatches(query) {
    var scored = [];
    for (var i = 0; i < DICT_ITEMS.length; i++) {
      var item = DICT_ITEMS[i];
      var s = scoreDictItem(item, query);
      if (s > 0) {
        scored.push({ item: item, score: s });
      }
    }
    scored.sort(function (a, b) {
      if (b.score !== a.score) return b.score - a.score;
      return b.item.count - a.item.count;
    });
    return scored.slice(0, 6);
  }

  function renderPinyinSuggestions() {
    var input = document.getElementById('pinyin-input');
    var listEl = document.getElementById('pinyin-suggestions');
    if (!input || !listEl) return;

    var matches = getPinyinMatches(input.value);
    if (pinyinSelectedIndex >= matches.length) {
      pinyinSelectedIndex = 0;
    }

    listEl.innerHTML = '';
    if (matches.length === 0) {
      var empty = document.createElement('div');
      empty.className = 'pg-sug-item';
      empty.style.color = 'var(--ink-muted)';
      empty.textContent = '未命中词库，保存单据后将自动沉淀该新型号至本地词库。';
      listEl.appendChild(empty);
      return;
    }

    for (var i = 0; i < matches.length; i++) {
      var m = matches[i].item;
      var btn = document.createElement('button');
      btn.type = 'button';
      btn.role = 'option';
      btn.className = 'pg-sug-item' + (i === pinyinSelectedIndex ? ' is-selected' : '');

      var labelSpan = document.createElement('span');
      labelSpan.textContent = m.text;

      var metaSpan = document.createElement('span');
      metaSpan.className = 'pg-sug-meta';

      var catTag = document.createElement('span');
      catTag.className = 'pg-cat-tag';
      catTag.textContent = m.cat;

      var freqSpan = document.createElement('span');
      freqSpan.className = 'tabular';
      freqSpan.textContent = '频次 ' + m.count;

      metaSpan.appendChild(catTag);
      metaSpan.appendChild(freqSpan);
      btn.appendChild(labelSpan);
      btn.appendChild(metaSpan);

      (function (selectedItem, idx) {
        btn.addEventListener('click', function () {
          pinyinSelectedIndex = idx;
          input.value = selectedItem.text;
          renderPinyinSuggestions();
          showToast('已选中「' + selectedItem.text + '」');
        });
      })(m, i);

      listEl.appendChild(btn);
    }
  }

  var DRIVE_PRESETS = [
    '三星 PM9A3 1T M.2',
    '英特尔 P5520 7.68T NVMe U.2',
    '希捷 16T 企业级 HDD',
    '铠侠 CM7-R 7.68T U.3',
    '致态 TiPlus7100 1T',
    '三星 PM893 960G SATA',
  ];

  var driveRows = [
    { model: '三星 PM9A3 1T M.2', qty: 1 },
    { model: '英特尔 P5520 7.68T NVMe U.2', qty: 2 },
    { model: '希捷 16T 企业级 HDD', qty: 4 },
  ];

  function renderDriveComposer() {
    var wrap = document.getElementById('drive-composer');
    var combinedEl = document.getElementById('drive-combined-output');
    var dictEl = document.getElementById('drive-dict-output');
    if (!wrap || !combinedEl || !dictEl) return;

    wrap.innerHTML = '';

    for (var i = 0; i < driveRows.length; i++) {
      var row = driveRows[i];
      var rowDiv = document.createElement('div');
      rowDiv.className = 'drive-row';

      var select = document.createElement('select');
      select.className = 'drive-select';
      select.setAttribute('aria-label', '选择硬盘型号第 ' + (i + 1) + ' 行');
      for (var p = 0; p < DRIVE_PRESETS.length; p++) {
        var opt = document.createElement('option');
        opt.value = DRIVE_PRESETS[p];
        opt.textContent = DRIVE_PRESETS[p];
        if (DRIVE_PRESETS[p] === row.model) opt.selected = true;
        select.appendChild(opt);
      }

      var qtyInput = document.createElement('input');
      qtyInput.type = 'number';
      qtyInput.min = '1';
      qtyInput.max = '64';
      qtyInput.value = String(row.qty);
      qtyInput.className = 'drive-qty';
      qtyInput.setAttribute('aria-label', '硬盘数量第 ' + (i + 1) + ' 行');

      var rmBtn = document.createElement('button');
      rmBtn.type = 'button';
      rmBtn.className = 'drive-remove';
      rmBtn.textContent = '×';
      rmBtn.title = '移除该行';
      rmBtn.disabled = driveRows.length <= 1;

      (function (idx) {
        select.addEventListener('change', function (e) {
          driveRows[idx].model = e.target.value;
          updateDriveOutputs();
        });
        qtyInput.addEventListener('input', function (e) {
          var v = parseInt(e.target.value, 10);
          driveRows[idx].qty = isNaN(v) || v < 1 ? 1 : v;
          updateDriveOutputs();
        });
        rmBtn.addEventListener('click', function () {
          if (driveRows.length > 1) {
            driveRows.splice(idx, 1);
            renderDriveComposer();
          }
        });
      })(i);

      rowDiv.appendChild(select);
      rowDiv.appendChild(qtyInput);
      rowDiv.appendChild(rmBtn);
      wrap.appendChild(rowDiv);
    }

    updateDriveOutputs();
  }

  function updateDriveOutputs() {
    var combinedEl = document.getElementById('drive-combined-output');
    var dictEl = document.getElementById('drive-dict-output');
    if (!combinedEl || !dictEl) return;

    var parts = [];
    var uniqueModels = [];
    for (var i = 0; i < driveRows.length; i++) {
      var r = driveRows[i];
      var name = (r.model || '').trim();
      if (!name) continue;
      parts.push(r.qty > 1 ? name + ' ×' + r.qty : name);
      if (uniqueModels.indexOf(name) === -1) {
        uniqueModels.push(name);
      }
    }

    combinedEl.textContent = parts.join(' / ');
    dictEl.textContent = uniqueModels
      .map(function (m) {
        return '[hw:硬盘] ' + m;
      })
      .join('   ·   ');
  }

  /* ========================================================================
   * 5. Finance Report & Dual-Sheet Excel Preview (Exact App Logic)
   * ======================================================================== */
  function computeFinanceSummary() {
    var map = {};
    var orderList = [];
    var custMap = {};
    var custList = [];
    var totalMachines = 0;
    var gpuMachines = 0;
    var totalAmount = 0;

    for (var i = 0; i < DEMO_ORDERS.length; i++) {
      var o = DEMO_ORDERS[i];
      var sp = o.salesperson || '未填写';
      var cust = o.customer || '未填写';
      var hasGpu = Boolean((o.hardware.GPU || '').trim());
      var gpuQty = hasGpu ? o.machineQty : 0;

      totalMachines += o.machineQty;
      gpuMachines += gpuQty;
      totalAmount += o.totalAmount;

      if (!map[sp]) {
        map[sp] = { name: sp, orders: 0, totalMachines: 0, gpuMachines: 0, totalAmount: 0 };
        orderList.push(map[sp]);
      }
      map[sp].orders += 1;
      map[sp].totalMachines += o.machineQty;
      map[sp].gpuMachines += gpuQty;
      map[sp].totalAmount += o.totalAmount;

      if (!custMap[cust]) {
        custMap[cust] = { name: cust, orders: 0, totalMachines: 0, totalAmount: 0 };
        custList.push(custMap[cust]);
      }
      custMap[cust].orders += 1;
      custMap[cust].totalMachines += o.machineQty;
      custMap[cust].totalAmount += o.totalAmount;
    }

    return {
      salesRows: orderList,
      custRows: custList,
      totalMachines: totalMachines,
      gpuMachines: gpuMachines,
      totalAmount: totalAmount,
    };
  }

  function buildFinanceReportText() {
    var agg = computeFinanceSummary();
    var lines = ['装机数量：', ''];
    for (var i = 0; i < agg.salesRows.length; i++) {
      var r = agg.salesRows[i];
      if (r.gpuMachines <= 0) {
        lines.push(r.name + '：' + r.totalMachines + '台');
      } else if (r.gpuMachines >= r.totalMachines) {
        lines.push(r.name + '：' + r.totalMachines + '台（GPU）');
      } else {
        lines.push(r.name + '：' + r.totalMachines + '台（' + r.gpuMachines + '台GPU）');
      }
    }
    lines.push('');
    if (agg.gpuMachines > 0) {
      lines.push('共计：' + agg.totalMachines + '台（' + agg.gpuMachines + '台GPU）');
    } else {
      lines.push('共计：' + agg.totalMachines + '台');
    }
    lines.push('金额：' + agg.totalAmount + '元');
    return lines.join('\n');
  }

  function renderFinanceAndExcel() {
    var preEl = document.getElementById('finance-report-pre');
    if (preEl) {
      preEl.textContent = buildFinanceReportText();
    }

    var tableEl = document.getElementById('excel-preview-table');
    var descEl = document.getElementById('excel-sheet-desc');
    if (!tableEl) return;

    var agg = computeFinanceSummary();

    if (demoState.activeSheet === 'sheet1') {
      if (descEl) {
        descEl.textContent = 'Sheet 1「装机统计」：含合并大表头、冻结首两行、单行实时公式 =N*O 及末行 =SUM(...) 合计公式';
      }
      var html =
        '<thead>' +
        '<tr><th colspan="8" class="excel-banner">BuildBook 服务器装机对账单（周期：2026-12 上旬）</th></tr>' +
        '<tr class="excel-col-head">' +
        '<th>A 日期</th><th>B 业务</th><th>C 客户</th><th>D–M 硬件配置摘要</th>' +
        '<th>N 台数</th><th>O 单台金额</th><th>P 金额 (公式)</th><th>Excel 单元格公式</th>' +
        '</tr></thead><tbody>';

      for (var i = 0; i < DEMO_ORDERS.length; i++) {
        var o = DEMO_ORDERS[i];
        var excelRow = i + 3;
        var summaryParts = [o.hardware.CPU, o.hardware.硬盘, o.hardware.GPU].filter(Boolean).join(' · ');
        html +=
          '<tr>' +
          '<td class="tabular">' + o.orderDate + '</td>' +
          '<td>' + o.salesperson + '</td>' +
          '<td>' + o.customer + '</td>' +
          '<td>' + summaryParts + '</td>' +
          '<td class="col-num">' + o.machineQty + '</td>' +
          '<td class="col-num">' + o.unitAmount + '</td>' +
          '<td class="col-money">' + formatMoney(o.totalAmount) + '</td>' +
          '<td class="excel-formula">=N' + excelRow + '*O' + excelRow + '</td>' +
          '</tr>';
      }

      html +=
        '<tr class="excel-sum-row">' +
        '<td colspan="4">合计（自动写入 Excel SUM 公式）</td>' +
        '<td class="col-num">' + agg.totalMachines + '</td>' +
        '<td>—</td>' +
        '<td class="col-money">¥ ' + formatMoney(agg.totalAmount) + '</td>' +
        '<td class="excel-formula">=SUM(P3:P8)</td>' +
        '</tr></tbody>';

      tableEl.innerHTML = html;
    } else {
      if (descEl) {
        descEl.textContent = 'Sheet 2「业务与客户汇总」：按业务员与按客户自动生成双维度对账表与汇总公式';
      }
      var s2 =
        '<thead>' +
        '<tr><th colspan="5" class="excel-banner">按业务员汇总（对账提成表）</th></tr>' +
        '<tr class="excel-col-head"><th>业务员</th><th>单数</th><th>总台数</th><th>含 GPU 台数</th><th>合计金额</th></tr>' +
        '</thead><tbody>';

      for (var j = 0; j < agg.salesRows.length; j++) {
        var sr = agg.salesRows[j];
        s2 +=
          '<tr><td>' +
          sr.name +
          '</td><td class="col-num">' +
          sr.orders +
          '</td><td class="col-num">' +
          sr.totalMachines +
          '</td><td class="col-num">' +
          sr.gpuMachines +
          '</td><td class="col-money">¥ ' +
          formatMoney(sr.totalAmount) +
          '</td></tr>';
      }
      s2 +=
        '<tr class="excel-sum-row"><td>=SUM(...) 合计</td><td class="col-num">' +
        DEMO_ORDERS.length +
        '</td><td class="col-num">' +
        agg.totalMachines +
        '</td><td class="col-num">' +
        agg.gpuMachines +
        '</td><td class="col-money">¥ ' +
        formatMoney(agg.totalAmount) +
        '</td></tr>' +
        '<tr><th colspan="5" class="excel-banner">按客户汇总</th></tr>' +
        '<tr class="excel-col-head"><th>客户名称</th><th>单数</th><th>装机台数</th><th>占比</th><th>合计金额</th></tr>';

      for (var c = 0; c < agg.custRows.length; c++) {
        var cr = agg.custRows[c];
        var pct = Math.round((cr.totalAmount / agg.totalAmount) * 100);
        s2 +=
          '<tr><td>' +
          cr.name +
          '</td><td class="col-num">' +
          cr.orders +
          '</td><td class="col-num">' +
          cr.totalMachines +
          '</td><td class="col-num">' +
          pct +
          '%</td><td class="col-money">¥ ' +
          formatMoney(cr.totalAmount) +
          '</td></tr>';
      }
      s2 += '</tbody>';
      tableEl.innerHTML = s2;
    }
  }

  /* ========================================================================
   * 6. Tab Switching & Event Wiring
   * ======================================================================== */
  function switchDemoTab(tabName) {
    demoState.activeTab = tabName;

    var tabBtns = document.querySelectorAll('#preview-tabs .preview-tab-btn');
    for (var i = 0; i < tabBtns.length; i++) {
      var active = tabBtns[i].getAttribute('data-tab') === tabName;
      tabBtns[i].classList.toggle('is-active', active);
      tabBtns[i].setAttribute('aria-selected', active ? 'true' : 'false');
    }

    var sideBtns = document.querySelectorAll('[data-win-nav]');
    for (var j = 0; j < sideBtns.length; j++) {
      sideBtns[j].classList.toggle('is-active', sideBtns[j].getAttribute('data-win-nav') === tabName);
    }

    var panels = ['workbench', 'pinyin', 'report'];
    for (var k = 0; k < panels.length; k++) {
      var p = document.getElementById('panel-' + panels[k]);
      if (p) p.classList.toggle('is-active', panels[k] === tabName);
    }
  }

  function wireInteractions() {
    // Top & Sidebar preview tab switches
    var previewBtns = document.querySelectorAll('#preview-tabs .preview-tab-btn');
    for (var i = 0; i < previewBtns.length; i++) {
      previewBtns[i].addEventListener('click', function () {
        switchDemoTab(this.getAttribute('data-tab'));
      });
    }

    var sideNavBtns = document.querySelectorAll('[data-win-nav]');
    for (var j = 0; j < sideNavBtns.length; j++) {
      sideNavBtns[j].addEventListener('click', function () {
        switchDemoTab(this.getAttribute('data-win-nav'));
      });
    }

    var gotoReportBtn = document.getElementById('demo-goto-report');
    if (gotoReportBtn) {
      gotoReportBtn.addEventListener('click', function () {
        switchDemoTab('report');
      });
    }

    var archiveHintBtn = document.getElementById('demo-archive-hint');
    if (archiveHintBtn) {
      archiveHintBtn.addEventListener('click', function () {
        showToast('归档时将自动备份数据库至 backups/ 并导出双工作表 Excel');
        switchDemoTab('report');
      });
    }

    // Workbench search & salesperson chips & hide empty cols
    var searchInput = document.getElementById('demo-search');
    if (searchInput) {
      searchInput.addEventListener('input', function (e) {
        demoState.keyword = e.target.value;
        renderWorkbenchTable();
      });
    }

    var salesChips = document.querySelectorAll('#demo-sales-chips .wb-chip');
    for (var s = 0; s < salesChips.length; s++) {
      salesChips[s].addEventListener('click', function () {
        demoState.salesperson = this.getAttribute('data-sales') || '';
        for (var idx = 0; idx < salesChips.length; idx++) {
          salesChips[idx].classList.toggle('is-active', salesChips[idx] === this);
        }
        renderWorkbenchTable();
      });
    }

    var hideBtn = document.getElementById('demo-hide-empty');
    if (hideBtn) {
      hideBtn.addEventListener('click', function () {
        demoState.hideEmptyCols = !demoState.hideEmptyCols;
        renderWorkbenchTable();
      });
    }

    // Pinyin playground
    var pinyinInput = document.getElementById('pinyin-input');
    if (pinyinInput) {
      pinyinInput.addEventListener('input', function () {
        pinyinSelectedIndex = 0;
        renderPinyinSuggestions();
      });
      pinyinInput.addEventListener('keydown', function (e) {
        var matches = getPinyinMatches(pinyinInput.value);
        if (matches.length === 0) return;
        if (e.key === 'ArrowDown') {
          e.preventDefault();
          pinyinSelectedIndex = (pinyinSelectedIndex + 1) % matches.length;
          renderPinyinSuggestions();
        } else if (e.key === 'ArrowUp') {
          e.preventDefault();
          pinyinSelectedIndex = (pinyinSelectedIndex - 1 + matches.length) % matches.length;
          renderPinyinSuggestions();
        } else if (e.key === 'Enter') {
          e.preventDefault();
          var picked = matches[pinyinSelectedIndex];
          if (picked) {
            pinyinInput.value = picked.item.text;
            renderPinyinSuggestions();
            showToast('已回车选中「' + picked.item.text + '」');
          }
        }
      });
    }

    var quickChips = document.querySelectorAll('#pinyin-quick-chips .wb-chip');
    for (var q = 0; q < quickChips.length; q++) {
      quickChips[q].addEventListener('click', function () {
        var val = this.getAttribute('data-query') || '';
        if (pinyinInput) {
          pinyinInput.value = val;
          pinyinSelectedIndex = 0;
          renderPinyinSuggestions();
          pinyinInput.focus();
        }
      });
    }

    // Drive composer add button
    var addDriveBtn = document.getElementById('drive-add-btn');
    if (addDriveBtn) {
      addDriveBtn.addEventListener('click', function () {
        var nextPreset = DRIVE_PRESETS[driveRows.length % DRIVE_PRESETS.length];
        driveRows.push({ model: nextPreset, qty: 1 });
        renderDriveComposer();
      });
    }

    // Finance report copy & Excel sheet tabs
    var copyReportBtn = document.getElementById('copy-finance-report');
    if (copyReportBtn) {
      copyReportBtn.addEventListener('click', function () {
        copyToClipboard(buildFinanceReportText(), '已复制财务汇报文本，可直接粘贴到工作群');
      });
    }

    var sheetTabs = document.querySelectorAll('#excel-sheet-tabs .excel-sheet-tab');
    for (var t = 0; t < sheetTabs.length; t++) {
      sheetTabs[t].addEventListener('click', function () {
        demoState.activeSheet = this.getAttribute('data-sheet') || 'sheet1';
        for (var idx = 0; idx < sheetTabs.length; idx++) {
          sheetTabs[idx].classList.toggle('is-active', sheetTabs[idx] === this);
        }
        renderFinanceAndExcel();
      });
    }

    // Verify command tabs & copy
    var cmdTabs = document.querySelectorAll('#verify-cmd-tabs .cmd-tab');
    for (var m = 0; m < cmdTabs.length; m++) {
      cmdTabs[m].addEventListener('click', function () {
        activeVerifyOS = this.getAttribute('data-cmd-os') || 'macos';
        renderVerifyCommand();
      });
    }

    var copyCmdBtn = document.getElementById('verify-cmd-copy');
    if (copyCmdBtn) {
      copyCmdBtn.addEventListener('click', function () {
        copyToClipboard(getVerifyCommand(activeVerifyOS), '已复制 SHA-256 校验命令');
      });
    }
  }

  function setText(id, text) {
    var el = document.getElementById(id);
    if (el) el.textContent = text;
  }

  /* ========================================================================
   * Boot
   * ======================================================================== */
  function init() {
    initThemeToggle();
    applyReleaseUI();
    renderWorkbenchTable();
    renderPinyinSuggestions();
    renderDriveComposer();
    renderFinanceAndExcel();
    wireInteractions();
    hydrateLatestRelease();
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
