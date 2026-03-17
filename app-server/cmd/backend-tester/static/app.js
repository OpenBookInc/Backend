// ---------------------------------------------------------------------------
// Global state
// ---------------------------------------------------------------------------
let jwt = '';
let refreshToken = '';
let supabaseUrl = '';
let anonKey = '';
let ws = null;

// ---------------------------------------------------------------------------
// Linked data store — cross-endpoint dropdown data
// Each key maps to an array of {label, value} objects.
// ---------------------------------------------------------------------------
const linkedData = {};

// Populate a <select> dropdown from a linkedData key.
// When the user picks an option, its value is written into targetInputId.
function populateLinkedDropdown(selectId, storeKey, targetInputId) {
  const sel = document.getElementById(selectId);
  if (!sel) return;

  const items = linkedData[storeKey] || [];

  // Clear existing options
  sel.innerHTML = '';

  // Placeholder
  const placeholder = document.createElement('option');
  placeholder.value = '';
  placeholder.textContent = items.length
    ? '-- Select --'
    : '-- No data (call endpoint first) --';
  sel.appendChild(placeholder);

  for (const item of items) {
    const opt = document.createElement('option');
    opt.value = item.value;
    opt.textContent = item.label;
    sel.appendChild(opt);
  }

  // Wire up change handler (remove old one first to avoid duplicates)
  sel.onchange = () => {
    if (sel.value && targetInputId) {
      document.getElementById(targetInputId).value = sel.value;
    }
  };
}

// Merge new items into a linkedData key, deduplicating by value.
function mergeLinkedData(storeKey, newItems) {
  if (!linkedData[storeKey]) {
    linkedData[storeKey] = [];
  }
  const existing = new Set(linkedData[storeKey].map(item => item.value));
  for (const item of newItems) {
    if (!existing.has(item.value)) {
      linkedData[storeKey].push(item);
      existing.add(item.value);
    }
  }
}

// Clear a linked dropdown back to its empty state.
function clearLinkedDropdown(selectId) {
  const sel = document.getElementById(selectId);
  if (!sel) return;
  sel.innerHTML = '';
  const placeholder = document.createElement('option');
  placeholder.value = '';
  placeholder.textContent = '-- No data (call endpoint first) --';
  sel.appendChild(placeholder);
}

function appServer() {
  return document.getElementById('appServerUrl').value.replace(/\/+$/, '');
}

// ---------------------------------------------------------------------------
// Tab navigation
// ---------------------------------------------------------------------------
function switchTab(tabId) {
  document.querySelectorAll('.tab-btn').forEach(b => b.classList.remove('active'));
  document.querySelectorAll('.tab-content').forEach(c => c.classList.remove('active'));
  document.querySelector(`[data-tab="${tabId}"]`).classList.add('active');
  document.getElementById(tabId).classList.add('active');
}

// ---------------------------------------------------------------------------
// Bootstrap — fetch Supabase config on load
// ---------------------------------------------------------------------------
async function fetchConfig() {
  const el = document.getElementById('configResult');
  try {
    const resp = await fetch(appServer() + '/api/v1/config');
    const data = await resp.json();
    supabaseUrl = data.supabaseUrl || '';
    anonKey = data.supabasePublishableKey || '';
    el.textContent = JSON.stringify(data, null, 2);
    updateAuthUI();
  } catch (e) {
    el.textContent = 'Error: ' + e.message;
  }
}

// ---------------------------------------------------------------------------
// Auth helpers
// ---------------------------------------------------------------------------
function updateAuthUI() {
  const statusEl = document.getElementById('authStatus');
  if (jwt) {
    statusEl.innerHTML = '<span class="status status-ok">Authenticated</span>';
    document.getElementById('logoutBtn').disabled = false;
    // Decode JWT payload for display
    try {
      const payload = JSON.parse(atob(jwt.split('.')[1]));
      document.getElementById('tokenInfo').textContent = JSON.stringify(payload, null, 2);
    } catch {
      document.getElementById('tokenInfo').textContent = jwt;
    }
  } else {
    statusEl.innerHTML = '<span class="status status-err">Not authenticated</span>';
    document.getElementById('logoutBtn').disabled = true;
    document.getElementById('tokenInfo').textContent = 'No token';
  }
}

// ---------------------------------------------------------------------------
// Signup
// ---------------------------------------------------------------------------
async function signup() {
  const el = document.getElementById('signupResult');
  const email = document.getElementById('signupEmail').value;
  const password = document.getElementById('signupPassword').value;

  if (!supabaseUrl || !anonKey) {
    el.textContent = 'Fetch config first (go to the config section above)';
    return;
  }
  if (!email || !password) {
    el.textContent = 'Enter email and password';
    return;
  }

  el.textContent = 'Signing up...';
  try {
    const resp = await fetch('/api/supabase-auth', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        supabaseUrl,
        anonKey,
        endpoint: '/auth/v1/signup',
        body: { email, password },
      }),
    });
    const data = await resp.json();
    el.textContent = JSON.stringify(data, null, 2);
    if (data.access_token) {
      jwt = data.access_token;
      refreshToken = data.refresh_token || '';
      updateAuthUI();
    }
  } catch (e) {
    el.textContent = 'Error: ' + e.message;
  }
}

// ---------------------------------------------------------------------------
// Login
// ---------------------------------------------------------------------------
async function login() {
  const el = document.getElementById('loginResult');
  const email = document.getElementById('loginEmail').value;
  const password = document.getElementById('loginPassword').value;

  if (!supabaseUrl || !anonKey) {
    el.textContent = 'Fetch config first (go to the config section above)';
    return;
  }
  if (!email || !password) {
    el.textContent = 'Enter email and password';
    return;
  }

  el.textContent = 'Logging in...';
  try {
    const resp = await fetch('/api/supabase-auth', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        supabaseUrl,
        anonKey,
        endpoint: '/auth/v1/token?grant_type=password',
        body: { email, password },
      }),
    });
    const data = await resp.json();
    el.textContent = JSON.stringify(data, null, 2);
    if (data.access_token) {
      jwt = data.access_token;
      refreshToken = data.refresh_token || '';
      updateAuthUI();
    }
  } catch (e) {
    el.textContent = 'Error: ' + e.message;
  }
}

// ---------------------------------------------------------------------------
// Logout
// ---------------------------------------------------------------------------
async function logout() {
  const el = document.getElementById('logoutResult');
  if (!jwt) {
    el.textContent = 'Not logged in';
    return;
  }

  el.textContent = 'Logging out...';
  try {
    const resp = await fetch('/api/supabase-auth', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        supabaseUrl,
        anonKey,
        endpoint: '/auth/v1/logout',
        bearerToken: jwt,
        body: {},
      }),
    });

    if (resp.ok || resp.status === 204) {
      el.textContent = 'Logged out successfully';
    } else {
      const data = await resp.json().catch(() => ({}));
      el.textContent = 'Logout response: ' + JSON.stringify(data, null, 2);
    }
  } catch (e) {
    el.textContent = 'Error: ' + e.message;
  }

  // Always clear local state
  jwt = '';
  refreshToken = '';
  updateAuthUI();
  // Disconnect WebSocket if open
  if (ws) wsDisconnect();
}

// ---------------------------------------------------------------------------
// Public endpoints
// ---------------------------------------------------------------------------
async function callHealth() {
  const el = document.getElementById('healthResult');
  try {
    const resp = await fetch(appServer() + '/health');
    el.textContent = JSON.stringify(await resp.json(), null, 2);
  } catch (e) { el.textContent = 'Error: ' + e.message; }
}

async function callReferenceData() {
  const el = document.getElementById('refDataResult');
  const league = document.getElementById('league').value;
  try {
    const resp = await fetch(appServer() + '/api/v1/reference-data?league=' + league);
    const data = await resp.json();
    el.textContent = JSON.stringify(data, null, 2);

    // Build games linked data: cross-reference teams for human-readable labels
    if (data.games && data.teams) {
      const teamsById = {};
      for (const t of data.teams) {
        teamsById[t.id] = t;
      }
      const newGames = data.games.map(g => {
        const away = teamsById[g.contender_id_b];
        const home = teamsById[g.contender_id_a];
        const awayAlias = away ? away.alias : '??';
        const homeAlias = home ? home.alias : '??';
        const date = g.scheduled_start_time
          ? g.scheduled_start_time.substring(0, 10)
          : '';
        return { label: `${awayAlias} @ ${homeAlias} ${date}`, value: g.id };
      });
      mergeLinkedData('games', newGames);
    }
    // Store individuals keyed by ID for market label lookups
    if (data.individuals) {
      const newIndividuals = data.individuals.map(ind => ({
        label: ind.display_name,
        value: ind.id,
      }));
      mergeLinkedData('individuals', newIndividuals);
    }

    populateLinkedDropdown('gameSelect', 'games', 'gameId');
  } catch (e) { el.textContent = 'Error: ' + e.message; }
}

async function callMarkets() {
  const el = document.getElementById('marketsResult');
  const gameId = document.getElementById('gameId').value;
  if (!gameId) { el.textContent = 'Enter a game ID'; return; }
  try {
    const resp = await fetch(appServer() + '/api/v1/games/' + gameId + '/markets');
    const data = await resp.json();
    el.textContent = JSON.stringify(data, null, 2);

    // Build markets linkedData only if individuals are available
    const individuals = linkedData['individuals'] || [];
    if (data.markets && individuals.length > 0) {
      const indById = {};
      for (const ind of individuals) {
        indById[ind.value] = ind.label;
      }
      const newMarkets = data.markets.map(m => {
        const playerName = indById[m.individualId] || '??';
        const line = m.marketLine != null ? m.marketLine : '';
        const mtype = m.marketType || '';
        return { label: `${playerName} ${line} ${mtype}`, value: m.id };
      });
      mergeLinkedData('markets', newMarkets);
    }
    populateAllMarketDropdowns();
  } catch (e) { el.textContent = 'Error: ' + e.message; }
}

// ---------------------------------------------------------------------------
// Submit Order — dynamic leg management
// ---------------------------------------------------------------------------
let legCounter = 0;

function addLeg() {
  legCounter++;
  const container = document.getElementById('legContainer');
  const row = document.createElement('div');
  row.className = 'row mt';
  row.id = 'leg-row-' + legCounter;
  row.innerHTML = `
    <div>
      <select id="marketSelect-${legCounter}">
        <option value="">-- No data (call markets first) --</option>
      </select>
    </div>
    <div>
      <input id="marketId-${legCounter}" placeholder="market_id (uuid)">
    </div>
    <div style="flex: 0 0 auto; display: flex; align-items: center; gap: 6px; padding-bottom: 8px;">
      <input type="checkbox" id="isOver-${legCounter}" checked>
      <label for="isOver-${legCounter}" style="margin: 0; cursor: pointer;">Over</label>
    </div>
    <button class="btn-danger" onclick="removeLeg(${legCounter})" style="flex: 0 0 auto;">✕</button>
  `;
  container.appendChild(row);
  populateLinkedDropdown('marketSelect-' + legCounter, 'markets', 'marketId-' + legCounter);
}

function removeLeg(id) {
  const row = document.getElementById('leg-row-' + id);
  if (row) row.remove();
}

// Refresh all existing market dropdowns when new market data arrives.
function populateAllMarketDropdowns() {
  const container = document.getElementById('legContainer');
  if (!container) return;
  const selects = container.querySelectorAll('select[id^="marketSelect-"]');
  for (const sel of selects) {
    const num = sel.id.replace('marketSelect-', '');
    populateLinkedDropdown(sel.id, 'markets', 'marketId-' + num);
  }
}

// ---------------------------------------------------------------------------
// Private endpoints
// ---------------------------------------------------------------------------
function authHeaders() {
  return { 'Authorization': 'Bearer ' + jwt, 'Content-Type': 'application/json' };
}

async function callOrderHistory() {
  const el = document.getElementById('orderHistoryResult');
  if (!jwt) { el.textContent = 'Login first'; return; }
  try {
    const resp = await fetch(appServer() + '/api/v1/order-history', {
      headers: authHeaders(),
    });
    el.textContent = JSON.stringify(await resp.json(), null, 2);
  } catch (e) { el.textContent = 'Error: ' + e.message; }
}

async function callSubmitOrder() {
  const el = document.getElementById('submitOrderResult');
  if (!jwt) { el.textContent = 'Login first'; return; }

  const quantity = document.getElementById('orderQuantity').value;
  const portion = document.getElementById('orderPortion').value;

  // Collect legs from dynamic rows
  const container = document.getElementById('legContainer');
  const rows = container.querySelectorAll('[id^="leg-row-"]');
  const lineupLegs = [];
  for (const row of rows) {
    const num = row.id.replace('leg-row-', '');
    const marketId = document.getElementById('marketId-' + num).value;
    const isOver = document.getElementById('isOver-' + num).checked;
    lineupLegs.push({ market_id: marketId, is_over: isOver });
  }

  const body = { quantity, portion, lineup_legs: lineupLegs };
  el.textContent = 'Submitting...\n' + JSON.stringify(body, null, 2);

  try {
    const resp = await fetch(appServer() + '/api/v1/submit-order', {
      method: 'POST',
      headers: authHeaders(),
      body: JSON.stringify(body),
    });
    const data = await resp.json();
    el.textContent = JSON.stringify(data, null, 2);
  } catch (e) { el.textContent = 'Error: ' + e.message; }
}

// ---------------------------------------------------------------------------
// WebSocket
// ---------------------------------------------------------------------------
function wsConnect() {
  if (!jwt) { document.getElementById('wsMessages').textContent = 'Login first to get a JWT'; return; }
  const url = appServer().replace(/^http/, 'ws') + '/ws?token=' + jwt;
  ws = new WebSocket(url);
  const msgEl = document.getElementById('wsMessages');

  ws.onopen = () => {
    document.getElementById('wsStatus').className = 'status status-ok';
    document.getElementById('wsStatus').textContent = 'Connected';
    document.getElementById('wsConnectBtn').disabled = true;
    document.getElementById('wsDisconnectBtn').disabled = false;
    document.getElementById('wsSubBtn').disabled = false;
    document.getElementById('wsUnsubBtn').disabled = false;
    msgEl.textContent = 'Connected at ' + new Date().toLocaleTimeString() + '\n';
  };
  ws.onmessage = (e) => {
    try {
      const data = JSON.parse(e.data);
      msgEl.textContent += '[' + new Date().toLocaleTimeString() + '] ' + JSON.stringify(data, null, 2) + '\n';
    } catch {
      msgEl.textContent += '[' + new Date().toLocaleTimeString() + '] ' + e.data + '\n';
    }
    msgEl.scrollTop = msgEl.scrollHeight;
  };
  ws.onclose = () => {
    document.getElementById('wsStatus').className = 'status status-err';
    document.getElementById('wsStatus').textContent = 'Disconnected';
    document.getElementById('wsConnectBtn').disabled = false;
    document.getElementById('wsDisconnectBtn').disabled = true;
    document.getElementById('wsSubBtn').disabled = true;
    document.getElementById('wsUnsubBtn').disabled = true;
    msgEl.textContent += '[' + new Date().toLocaleTimeString() + '] Connection closed\n';
    ws = null;
  };
  ws.onerror = (e) => {
    msgEl.textContent += '[' + new Date().toLocaleTimeString() + '] Error: ' + e.type + '\n';
  };
}

function wsDisconnect() {
  if (ws) ws.close();
}

function wsSubscribe() {
  if (!ws) return;
  const channel = document.getElementById('wsChannel').value;
  ws.send(JSON.stringify({ action: 'subscribe', channel }));
}

function wsUnsubscribe() {
  if (!ws) return;
  const channel = document.getElementById('wsChannel').value;
  ws.send(JSON.stringify({ action: 'unsubscribe', channel }));
}

// ---------------------------------------------------------------------------
// Init
// ---------------------------------------------------------------------------
document.addEventListener('DOMContentLoaded', () => {
  // Wire up tab buttons
  document.querySelectorAll('.tab-btn').forEach(btn => {
    btn.addEventListener('click', () => switchTab(btn.dataset.tab));
  });
  updateAuthUI();
});
