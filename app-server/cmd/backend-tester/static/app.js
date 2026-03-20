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
    populateAllRfqMarketDropdowns();
    populateAllSlateMarketDropdowns();
  } catch (e) { el.textContent = 'Error: ' + e.message; }
}

// ---------------------------------------------------------------------------
// Submit Order — dynamic leg management
// ---------------------------------------------------------------------------
let legCounter = 0;
let clientOrderIdCounter = 0;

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
    <div style="flex: 0 0 auto; text-align: center; min-width: 60px;">
      <label style="display: block; font-size: 13px; margin-bottom: 4px; color: #a0a0b0;">Over</label>
      <input type="checkbox" id="isOver-${legCounter}" checked style="width: 22px; height: 22px; display: block; margin: 0 auto 8px; cursor: pointer;">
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
// Request for Quote — dynamic leg management
// ---------------------------------------------------------------------------
let rfqLegCounter = 0;

function addRfqLeg() {
  rfqLegCounter++;
  const container = document.getElementById('rfqLegContainer');
  const row = document.createElement('div');
  row.className = 'row mt';
  row.id = 'rfq-leg-row-' + rfqLegCounter;
  row.innerHTML = `
    <div>
      <select id="rfqMarketSelect-${rfqLegCounter}">
        <option value="">-- No data (call markets first) --</option>
      </select>
    </div>
    <div>
      <input id="rfqMarketId-${rfqLegCounter}" placeholder="market_id (uuid)">
    </div>
    <div style="flex: 0 0 auto; text-align: center; min-width: 60px;">
      <label style="display: block; font-size: 13px; margin-bottom: 4px; color: #a0a0b0;">Over</label>
      <input type="checkbox" id="rfqIsOver-${rfqLegCounter}" checked style="width: 22px; height: 22px; display: block; margin: 0 auto 8px; cursor: pointer;">
    </div>
    <button class="btn-danger" onclick="removeRfqLeg(${rfqLegCounter})" style="flex: 0 0 auto;">✕</button>
  `;
  container.appendChild(row);
  populateLinkedDropdown('rfqMarketSelect-' + rfqLegCounter, 'markets', 'rfqMarketId-' + rfqLegCounter);
}

function removeRfqLeg(id) {
  const row = document.getElementById('rfq-leg-row-' + id);
  if (row) row.remove();
}

// Refresh all existing RFQ market dropdowns when new market data arrives.
function populateAllRfqMarketDropdowns() {
  const container = document.getElementById('rfqLegContainer');
  if (!container) return;
  const selects = container.querySelectorAll('select[id^="rfqMarketSelect-"]');
  for (const sel of selects) {
    const num = sel.id.replace('rfqMarketSelect-', '');
    populateLinkedDropdown(sel.id, 'markets', 'rfqMarketId-' + num);
  }
}

// ---------------------------------------------------------------------------
// Slates — dynamic leg management
// ---------------------------------------------------------------------------
let slateLegCounter = 0;

function addSlateLeg() {
  slateLegCounter++;
  const container = document.getElementById('slateLegContainer');
  const row = document.createElement('div');
  row.className = 'row mt';
  row.id = 'slate-leg-row-' + slateLegCounter;
  row.innerHTML = `
    <div>
      <select id="slateMarketSelect-${slateLegCounter}">
        <option value="">-- No data (call markets first) --</option>
      </select>
    </div>
    <div>
      <input id="slateMarketId-${slateLegCounter}" placeholder="market_id (uuid)">
    </div>
    <button class="btn-danger" onclick="removeSlateLeg(${slateLegCounter})" style="flex: 0 0 auto;">✕</button>
  `;
  container.appendChild(row);
  populateLinkedDropdown('slateMarketSelect-' + slateLegCounter, 'markets', 'slateMarketId-' + slateLegCounter);
}

function removeSlateLeg(id) {
  const row = document.getElementById('slate-leg-row-' + id);
  if (row) row.remove();
}

// Refresh all existing slate market dropdowns when new market data arrives.
function populateAllSlateMarketDropdowns() {
  const container = document.getElementById('slateLegContainer');
  if (!container) return;
  const selects = container.querySelectorAll('select[id^="slateMarketSelect-"]');
  for (const sel of selects) {
    const num = sel.id.replace('slateMarketSelect-', '');
    populateLinkedDropdown(sel.id, 'markets', 'slateMarketId-' + num);
  }
}

async function callGetSlateInfo() {
  const el = document.getElementById('slateResult');

  const container = document.getElementById('slateLegContainer');
  const rows = container.querySelectorAll('[id^="slate-leg-row-"]');
  const marketIds = [];
  for (const row of rows) {
    const num = row.id.replace('slate-leg-row-', '');
    const marketId = document.getElementById('slateMarketId-' + num).value;
    if (marketId) marketIds.push(marketId);
  }

  if (marketIds.length === 0) {
    el.textContent = 'Add at least one market leg';
    return;
  }

  const body = { market_ids: marketIds };
  el.textContent = 'Sending...\n' + JSON.stringify(body, null, 2);

  try {
    const resp = await fetch(appServer() + '/api/v1/slates', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    });
    const data = await resp.json();
    let text = JSON.stringify(data, null, 2);
    if (data.slate_id) {
      text += '\n\n// WebSocket channel: order_pool_snapshot:slate-' + data.slate_id;
      // Build a descriptive label from the market legs used to create this slate.
      const markets = linkedData['markets'] || [];
      const mktById = {};
      for (const m of markets) mktById[m.value] = m.label;
      const legLabels = marketIds.map(id => mktById[id] || id.substring(0, 8) + '...').join(' | ');
      const slateLabel = legLabels || 'Slate ' + data.slate_id.substring(0, 8) + '...';
      mergeLinkedData('slates', [
        { label: slateLabel, value: data.slate_id },
      ]);
      refreshChannelArgDropdowns();
    }
    el.textContent = text;
  } catch (e) { el.textContent = 'Error: ' + e.message; }
}

// ---------------------------------------------------------------------------
// Private endpoints
// ---------------------------------------------------------------------------
function authHeaders() {
  return { 'Authorization': 'Bearer ' + jwt, 'Content-Type': 'application/json' };
}

async function callOrderHistory() {
  const el = document.getElementById('orderHistoryResult');
  try {
    const resp = await fetch(appServer() + '/api/v1/order-history', {
      headers: authHeaders(),
    });
    el.textContent = JSON.stringify(await resp.json(), null, 2);
  } catch (e) { el.textContent = 'Error: ' + e.message; }
}

async function callSubmitOrder() {
  const el = document.getElementById('submitOrderResult');

  const quantity = Number(document.getElementById('orderQuantity').value);
  const portion = Number(document.getElementById('orderPortion').value);
  const orderType = document.getElementById('orderType').value;
  const clientOrderIdRaw = document.getElementById('clientOrderId').value;
  const clientOrderIdNum = Number(clientOrderIdRaw);
  const clientOrderId = clientOrderIdRaw !== '' && Number.isInteger(clientOrderIdNum)
    ? clientOrderIdNum
    : clientOrderIdRaw;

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

  const body = { quantity, portion, order_type: orderType, client_order_id: clientOrderId, lineup_legs: lineupLegs };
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

  // Auto-increment clientOrderId if it's still numeric after the send.
  const afterRaw = document.getElementById('clientOrderId').value;
  const afterNum = Number(afterRaw);
  if (afterRaw !== '' && Number.isInteger(afterNum)) {
    clientOrderIdCounter = afterNum + 1;
    document.getElementById('clientOrderId').value = clientOrderIdCounter;
  }
}

async function callRequestForQuote() {
  const el = document.getElementById('rfqResult');

  const container = document.getElementById('rfqLegContainer');
  const rows = container.querySelectorAll('[id^="rfq-leg-row-"]');
  const lineupLegs = [];
  for (const row of rows) {
    const num = row.id.replace('rfq-leg-row-', '');
    const marketId = document.getElementById('rfqMarketId-' + num).value;
    const isOver = document.getElementById('rfqIsOver-' + num).checked;
    lineupLegs.push({ market_id: marketId, is_over: isOver });
  }

  const body = { lineup_legs: lineupLegs };
  el.textContent = 'Sending...\n' + JSON.stringify(body, null, 2);

  try {
    const resp = await fetch(appServer() + '/api/v1/request-for-quote', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(body),
    });
    el.textContent = resp.status === 202
      ? '202 Accepted'
      : JSON.stringify(await resp.json(), null, 2);
  } catch (e) { el.textContent = 'Error: ' + e.message; }
}

// ---------------------------------------------------------------------------
// Cancel Order
// ---------------------------------------------------------------------------
async function callCancelOrder() {
  const el = document.getElementById('cancelOrderResult');
  const orderId = document.getElementById('cancelOrderId').value;
  if (!orderId) { el.textContent = 'Enter an order ID'; return; }

  const body = { order_id: orderId };
  el.textContent = 'Cancelling...\n' + JSON.stringify(body, null, 2);

  try {
    const resp = await fetch(appServer() + '/api/v1/cancel-order', {
      method: 'POST',
      headers: authHeaders(),
      body: JSON.stringify(body),
    });
    el.textContent = JSON.stringify(await resp.json(), null, 2);
  } catch (e) { el.textContent = 'Error: ' + e.message; }
}

// ---------------------------------------------------------------------------
// WebSocket message handler registry
// ---------------------------------------------------------------------------
// Register handlers by message type. Each handler receives the parsed
// ServerMessage object. Add new entries to handle additional message types.
const wsMessageHandlers = {
  new_order_acknowledgement(msg) {
    const data = msg.data;
    if (!data || !data.order_id) return;
    mergeLinkedData('orders', [
      { label: 'Order ' + data.order_id + ' (coid ' + data.client_order_id + ')', value: data.order_id },
    ]);
    populateLinkedDropdown('cancelOrderSelect', 'orders', 'cancelOrderId');
  },
};

function dispatchWsMessage(msg) {
  const handler = wsMessageHandlers[msg.type];
  if (handler) handler(msg);
}

// ---------------------------------------------------------------------------
// WebSocket — channel argument definitions
// ---------------------------------------------------------------------------
// Channels with parameterized args. Each entry maps a channel template string
// to an array of arg definitions. When a parameterized channel is selected,
// input fields (and optional linked dropdowns) are rendered below the channel
// dropdown. The resolved channel string replaces {argName} placeholders with
// user-supplied values.
const channelArgDefs = {
  'order_pool_snapshot:slate-{slate_id}': [
    { name: 'slate_id', label: 'Slate ID', placeholder: 'slate_id (uuid)', linkedDataKey: 'slates' },
  ],
};

// Render argument inputs for the selected channel template.
function renderChannelArgs(channelTemplate) {
  const container = document.getElementById('wsChannelArgs');
  container.innerHTML = '';
  const argDefs = channelArgDefs[channelTemplate];
  if (!argDefs || argDefs.length === 0) return;

  for (const arg of argDefs) {
    const wrapper = document.createElement('div');
    wrapper.className = 'row mt';

    if (arg.linkedDataKey) {
      const selectDiv = document.createElement('div');
      const selectLabel = document.createElement('label');
      selectLabel.textContent = arg.label;
      const select = document.createElement('select');
      select.id = 'wsArg-select-' + arg.name;
      selectDiv.appendChild(selectLabel);
      selectDiv.appendChild(select);
      wrapper.appendChild(selectDiv);
    }

    const inputDiv = document.createElement('div');
    const inputLabel = document.createElement('label');
    inputLabel.textContent = arg.label + (arg.linkedDataKey ? ' (manual)' : '');
    const input = document.createElement('input');
    input.id = 'wsArg-' + arg.name;
    input.placeholder = arg.placeholder || '';
    inputDiv.appendChild(inputLabel);
    inputDiv.appendChild(input);
    wrapper.appendChild(inputDiv);

    container.appendChild(wrapper);

    if (arg.linkedDataKey) {
      populateLinkedDropdown('wsArg-select-' + arg.name, arg.linkedDataKey, 'wsArg-' + arg.name);
    }
  }
}

// Refresh linked dropdowns within the current channel args (preserves manual input).
function refreshChannelArgDropdowns() {
  const channelTemplate = document.getElementById('wsChannel').value;
  const argDefs = channelArgDefs[channelTemplate];
  if (!argDefs) return;
  for (const arg of argDefs) {
    if (arg.linkedDataKey) {
      populateLinkedDropdown('wsArg-select-' + arg.name, arg.linkedDataKey, 'wsArg-' + arg.name);
    }
  }
}

// ---------------------------------------------------------------------------
// WebSocket
// ---------------------------------------------------------------------------
function wsConnect() {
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
      const parsed = JSON.parse(e.data);
      msgEl.textContent += '[' + new Date().toLocaleTimeString() + '] ' + JSON.stringify(parsed, null, 2) + '\n';
      dispatchWsMessage(parsed);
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

function wsActiveChannel() {
  let channel = document.getElementById('wsChannel').value;
  const argDefs = channelArgDefs[channel];
  if (argDefs) {
    for (const arg of argDefs) {
      const input = document.getElementById('wsArg-' + arg.name);
      if (input) {
        channel = channel.replace('{' + arg.name + '}', input.value);
      }
    }
  }
  return channel;
}

function wsSubscribe() {
  if (!ws) return;
  ws.send(JSON.stringify({ action: 'subscribe', channel: wsActiveChannel() }));
}

function wsUnsubscribe() {
  if (!ws) return;
  ws.send(JSON.stringify({ action: 'unsubscribe', channel: wsActiveChannel() }));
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
  document.getElementById('clientOrderId').value = clientOrderIdCounter;
  document.getElementById('orderTypeSelect').onchange = () => {
    const sel = document.getElementById('orderTypeSelect');
    if (sel.value) document.getElementById('orderType').value = sel.value;
  };
  document.getElementById('wsChannel').onchange = () => {
    renderChannelArgs(document.getElementById('wsChannel').value);
  };
});
