/* Native Wails frontend. Go responses are the sole authority for persisted state. */
(() => {
  'use strict';

  const THEMES = Object.freeze(['red', 'green', 'blue', 'purple']);
  const THEME_NAMES = Object.freeze({ red: 'Rot', green: 'Grün', blue: 'Blau', purple: 'Violett' });
  const METHODS = Object.freeze(['Snapshot', 'SetTheme', 'SubmitSignal', 'RunChecks', 'FindEvents', 'MeasureCode', 'SetTarget', 'VerifyChain', 'ExportHead']);
  const METRICS = Object.freeze({ signals_in: 'Signale · Eingang', signals_ok: 'Signale · Ausgabe OK', signals_error: 'Signale · abgewiesen', errors: 'Fehler gesamt', app_starts: 'App-Starts', checks_passed: 'Checks · bestanden', files_scanned: 'Dateien · gelesen', code_changes: 'Codeänderungen' });
  const EVENT_LIMIT = 200;
  const PLOT_LIMIT = 120;
  const SVG_NS = 'http://www.w3.org/2000/svg';
  const BINDING_WAIT_MS = 5000;
  const BINDING_RETRY_MS = 50;
  let core = null;
  let snapshot = null;
  let busy = false;
  let selectedMetric = 'signals_in';
  let signalDraft = '';
  let rootDraft = '';
  let targetDraft = { metric: 'signals_in', operator: 'gte', target: '' };
  let queryDraft = { status: '', correlation_id: '', limit: EVENT_LIMIT };
  let confirmedQuery = null;
  let eventPage = null;
  let lastSignal = null;
  let chainReport = null;
  let headExport = null;
  const content = document.getElementById('station-content');
  const toast = document.getElementById('toast');

  function append(node, children) {
    children.flat(Infinity).forEach(child => {
      if (child !== null && child !== undefined && child !== false) node.append(child instanceof Node ? child : document.createTextNode(String(child)));
    });
    return node;
  }
  function el(tag, attributes = {}, ...children) {
    const node = document.createElement(tag);
    Object.entries(attributes).forEach(([key, value]) => {
      if (value === undefined || value === null || value === false) return;
      if (key === 'class') node.className = value;
      else if (key === 'value') node.value = value;
      else if (key === 'disabled') node.disabled = Boolean(value);
      else node.setAttribute(key, String(value));
    });
    return append(node, children);
  }
  function svg(tag, attributes = {}, ...children) {
    const node = document.createElementNS(SVG_NS, tag);
    Object.entries(attributes).forEach(([key, value]) => node.setAttribute(key, String(value)));
    return append(node, children);
  }
  function text(id, value) { document.getElementById(id).textContent = String(value); }
  function display(value) { return value === null || value === undefined || value === '' ? '—' : String(value); }
  function number(value) { return Number.isSafeInteger(value) ? new Intl.NumberFormat('de-DE').format(value) : 'UNKNOWN'; }
  function timestamp(value) {
    if (!value) return '—';
    const date = new Date(value);
    return Number.isNaN(date.getTime()) ? String(value) : date.toISOString().replace('T', ' ').replace('Z', ' UTC');
  }
  function time(value) { return value ? el('time', { datetime: value, title: value }, timestamp(value)) : '—'; }
  function secondary(value, detail) { return el('span', {}, display(value), detail ? el('span', { class: 'cell-secondary' }, detail) : null); }
  function badge(value) {
    const status = display(value);
    const style = ['FAIL', 'ERROR', 'REJECTED'].includes(status) ? ' status-critical' : ['OPEN', 'UNKNOWN'].includes(status) ? ' status-unknown' : ['PLATZHALTER', 'INACTIVE', 'PLANNED', 'NOT_ACTIVE'].includes(status) ? ' status-inactive' : '';
    return el('span', { class: `status${style}` }, status);
  }
  function button(label, action, id) { return el('button', { class: 'button', type: 'button', 'data-action': action, 'data-core-control': '', id }, label); }
  // Panels fold open/closed; the choice is a UI preference kept in localStorage, not Core state.
  const FOLDED_KEY = 'lykos.cockpit.folded';
  const folded = new Set((() => { try { return JSON.parse(localStorage.getItem(FOLDED_KEY) || '[]'); } catch { return []; } })());
  function foldable(key, className, header, ...children) {
    const node = el('details', { class: className }, el('summary', { class: 'panel-header' }, header), children);
    node.open = !folded.has(key);
    node.addEventListener('toggle', () => {
      if (node.open) folded.delete(key); else folded.add(key);
      localStorage.setItem(FOLDED_KEY, JSON.stringify([...folded]));
    });
    return node;
  }
  function panel(title, meta, ...children) {
    return foldable(title, 'panel', [el('h2', {}, title), el('span', { class: 'panel-meta' }, meta)], children);
  }
  function table(columns, rows, label, className = '', empty = 'Keine bestätigten Datensätze vorhanden.') {
    return el('div', {}, el('div', { class: 'table-wrap', tabindex: '0', 'aria-label': label }, el('table', { class: className },
      el('caption', { class: 'visually-hidden' }, label), el('thead', {}, el('tr', {}, columns.map(column => el('th', { scope: 'col' }, column)))),
      el('tbody', {}, rows.length ? rows.map(row => el('tr', {}, row.map(cell => el('td', {}, cell)))) : el('tr', {}, el('td', { colspan: columns.length, class: 'empty-cell' }, '—'))))),
    !rows.length ? el('p', { class: 'empty-message' }, empty) : null);
  }
  function keyValues(entries) { return el('dl', { class: 'key-values' }, entries.map(([key, value]) => [el('dt', {}, key), el('dd', {}, value)])); }
  function field(label, id, control) { return el('div', { class: 'field' }, el('label', { for: id, class: 'field-label' }, label), control); }
  function metricLabel(key) {
    if (key === 'maturity') return 'Kriterienabdeckung · keine Intelligenzreife';
    if (key.startsWith('goal_gap.')) return `Zielabstand · ${METRICS[key.slice(9)] || key.slice(9)}`;
    return METRICS[key] || key;
  }
  function metricKeys(plot) {
    if (!plot) return Object.keys(METRICS);
    return [...new Set([...Object.keys(METRICS), ...snapshot.history.map(item => item.metric).filter(metric => !metric.startsWith('target.') && !metric.startsWith('goal_target.'))])];
  }
  function metricSelect(id, value, plot = false) {
    const select = el('select', { id, 'data-core-control': '' }, metricKeys(plot).map(key => el('option', { value: key }, `${metricLabel(key)} · ${key}`)));
    select.value = value;
    return select;
  }
  function series(metric) {
    // Stable sorting retains the Core's ledger order when timestamps are equal; IDs are strings.
    return snapshot.history.filter(item => item.metric === metric).slice().sort((a, b) => Date.parse(a.timestamp) - Date.parse(b.timestamp));
  }
  function actualMetric(metric) {
    // Snapshot history is merged by SQLite sequence; wall-clock corrections must not choose an older value.
    const points = snapshot.history.filter(item => item.metric === metric);
    const latest = points.length ? points[points.length - 1] : null;
    const scope = metric === 'checks_passed' ? 'letzter tatsächlicher Checklauf' : metric === 'files_scanned' ? 'letzter freigegebener Scan' : 'kumulativ';
    if (Number.isSafeInteger(snapshot.metrics[metric])) return { value: snapshot.metrics[metric], unit: latest ? latest.unit : 'Anzahl', source: `Snapshot · ${scope}` };
    return latest ? { value: latest.value, unit: latest.unit, source: `Messhistorie · ${timestamp(latest.timestamp)}` } : { value: null, unit: 'Anzahl', source: 'Noch kein bestätigter Messwert' };
  }

  function validateSnapshot(next) {
    if (!next || typeof next !== 'object' || !THEMES.includes(next.theme) || !next.metrics) throw new Error('Ungültiger Core-Snapshot oder Farbzustand.');
    ['stations', 'events', 'sessions', 'checks', 'boundaries', 'activity', 'history', 'targets', 'code_changes'].forEach(key => {
      if (!Array.isArray(next[key])) throw new Error(`Im Core-Snapshot fehlt die Liste „${key}“.`);
    });
    if (!next.chain_head || !Number.isSafeInteger(next.chain_head.sequence) || typeof next.chain_head.hash !== 'string') throw new Error('Der Core hat keinen gültigen Kettenkopf geliefert.');
    if (!next.history.every(item => typeof item.metric === 'string' && Number.isSafeInteger(item.value) && Number.isFinite(Date.parse(item.timestamp)))) throw new Error('Messhistorie enthält ungültige Zeitstempel oder nicht exakt darstellbare Ganzzahlen.');
    if (!next.targets.every(item => ['gte', 'lte'].includes(item.operator) && Number.isSafeInteger(item.target) && (item.actual === null || Number.isSafeInteger(item.actual)) && ['OPEN', 'PASS', 'FAIL'].includes(item.status))) throw new Error('Ungültiger SOLL–IST-Vertrag im Core-Snapshot.');
    const live = next.stations.filter(station => station.kind === 'live');
    const planned = next.stations.filter(station => station.kind === 'planned');
    if (live.length !== 1 || live[0].id !== 'cockpit' || planned.length !== 12 || new Set(planned.map(station => station.ticket)).size !== 12 || !planned.every(station => /^PH-(0[1-9]|1[0-2])$/.test(station.ticket))) throw new Error('Das Manifest muss genau ein Live-Cockpit und zwölf eindeutige PH-01–PH-12-Platzhalter enthalten.');
    return next;
  }

  function metricsPanel() {
    return foldable('Kennzahlen', 'panel metrics-panel', [el('h2', {}, 'Kennzahlen'), el('span', { class: 'panel-meta' }, 'SNAPSHOT · KUMULATIV')], el('div', { class: 'metrics-grid' }, Object.entries(METRICS).map(([key, label]) => {
      const value = actualMetric(key);
      return el('section', { class: 'metric', 'aria-label': label }, el('h2', { class: 'metric-label' }, label), el('span', { class: 'metric-value' }, number(value.value)), el('p', { class: 'metric-note' }, `${value.unit} · ${key}`), el('p', { class: 'metric-note' }, value.source));
    })));
  }

  function chartPanel() {
    const select = metricSelect('plot-metric', selectedMetric, true);
    select.addEventListener('change', () => {
      const requested = select.value;
      perform(async () => {
        const next = validateSnapshot(await core.Snapshot());
        selectedMetric = requested;
        commit(next);
      }, 'Messreihe nach Core-Snapshot angezeigt.');
    });
    const all = series(selectedMetric);
    const points = all.slice(-PLOT_LIMIT);
    const currentTarget = snapshot.targets.find(item => item.metric === selectedMetric);
    const isGap = selectedMetric.startsWith('goal_gap.');
    const historicalTargets = points.length ? series(`goal_target.${selectedMetric}`).filter(item => Date.parse(item.timestamp) >= Date.parse(points[0].timestamp)).slice(-PLOT_LIMIT) : [];
    const body = el('div', { class: 'chart-wrap' }, field('Messreihe · Auswahl wird vom Core bestätigt', 'plot-metric', select));
    if (!points.length) {
      body.append(el('p', { class: 'empty-chart' }, 'UNKNOWN · Für diese Messreihe liegen noch keine Werte vor. Keine synthetischen Punkte.'));
    } else {
      const units = [...new Set(points.map(item => item.unit))];
      const compatible = units.length === 1;
      if (!compatible) {
        body.append(el('p', { class: 'empty-chart' }, 'Unterschiedliche Einheiten: keine gemeinsame Kurve. Die bestätigten Werte stehen in der Tabelle.'));
      } else {
        const chart = svg('svg', { viewBox: '0 0 940 250', class: 'measurement-chart', role: 'img', 'aria-label': `${metricLabel(selectedMetric)}; tatsächliche Zeitstempel in UTC; Einheit ${units[0]}` });
        const values = [...points.map(item => item.value), ...historicalTargets.map(item => item.value)];
        if (isGap) values.push(0);
        let low = Math.min(...values);
        let high = Math.max(...values);
        if (low === high) { low -= 1; high += 1; }
        const left = 90, right = 910, top = 24, bottom = 196;
        const firstTime = Date.parse(points[0].timestamp);
        const lastStamp = historicalTargets.length && Date.parse(historicalTargets[historicalTargets.length - 1].timestamp) > Date.parse(points[points.length - 1].timestamp) ? historicalTargets[historicalTargets.length - 1].timestamp : points[points.length - 1].timestamp;
        const lastTime = Date.parse(lastStamp);
        const x = item => firstTime === lastTime ? (left + right) / 2 : left + ((Date.parse(item.timestamp) - firstTime) / (lastTime - firstTime)) * (right - left);
        const y = value => bottom - ((value - low) / (high - low)) * (bottom - top);
        chart.append(svg('title', {}, `Messreihe ${selectedMetric} · ${units[0]}`), svg('desc', {}, `${points.length} echte IST-Messpunkte, zeitproportionale X-Achse. ${historicalTargets.length} tatsächlich gespeicherte SOLL-Messpunkte als gestrichelte Stufenkurve. Kein heutiger Zielwert wird rückwirkend eingetragen.`));
        [low, (low + high) / 2, high].forEach(value => chart.append(svg('line', { x1: left, y1: y(value), x2: right, y2: y(value), class: 'chart-grid' }), svg('text', { x: left - 10, y: y(value) + 4, 'text-anchor': 'end', class: 'chart-label' }, new Intl.NumberFormat('de-DE', { maximumFractionDigits: 2 }).format(value))));
        if (historicalTargets.length) {
          // Each step begins at a real stored goal sample; there is no backfill or extension beyond the last sample.
          const steps = historicalTargets.map((item, index) => index ? `${x(item)},${y(historicalTargets[index - 1].value)} ${x(item)},${y(item.value)}` : `${x(item)},${y(item.value)}`).join(' ');
          chart.append(svg('polyline', { points: steps, class: 'chart-target' }));
          historicalTargets.forEach(item => chart.append(svg('rect', { x: x(item) - 3, y: y(item.value) - 3, width: 6, height: 6, class: 'chart-target-point' }, svg('title', {}, `Gespeichertes SOLL · ${timestamp(item.timestamp)} · ${number(item.value)} ${item.unit} · ${item.detail}`))));
        }
        if (isGap) chart.append(svg('line', { x1: left, y1: y(0), x2: right, y2: y(0), class: 'chart-target' }));
        chart.append(svg('polyline', { points: points.map(item => `${x(item)},${y(item.value)}`).join(' '), class: 'chart-series' }));
        points.forEach(item => chart.append(svg('circle', { cx: x(item), cy: y(item.value), r: 2.8, class: 'chart-point' }, svg('title', {}, `${timestamp(item.timestamp)} · ${number(item.value)} ${item.unit} · ${item.source} · ${item.detail}`))));
        chart.append(svg('text', { x: left, y: 222, class: 'chart-label' }, timestamp(points[0].timestamp)), svg('text', { x: right, y: 239, 'text-anchor': 'end', class: 'chart-label' }, timestamp(lastStamp)), svg('text', { x: left, y: 13, class: 'chart-label' }, units[0]));
        body.append(chart);
      }
      body.append(el('p', { class: 'form-help' }, `${points.length} von ${all.length} gelieferten Punkten · bis zu ${PLOT_LIMIT} zuletzt gemessene Werte · Verbindungslinien sind keine Zwischenmessungen.`));
    }
    body.append(el('p', { class: 'form-help' }, isGap ? 'Gespeicherter Zielabstand: positiv = Fehlbetrag / Zielverfehlung; negativ = Überschuss / Reserve; 0 = Zielgrenze. Keine Messung bedeutet OPEN, nicht Abstand 0.' : 'Durchgezogen / Punkte: gemessenes IST. Gestrichelt / Quadrate: gespeichertes SOLL zum Messzeitpunkt, stufenweise verbunden. Fehlende SOLL-Historie bleibt leer; Zielabstände stehen als eigene Messreihe zur Auswahl.'));
    if (currentTarget) body.append(el('p', { class: 'form-help' }, `Aktuell konfiguriertes SOLL: ${currentTarget.operator === 'gte' ? '≥' : '≤'} ${number(currentTarget.target)}. Nur als Text, nicht rückwirkend in die Kurve eingetragen.`));
    const recent = points.slice(-12).reverse();
    return panel('Messhistorie · tatsächliche Zeit und Werte', 'SQLITE → SNAPSHOT · KEIN POLLING', body,
      table(['Zeit · UTC', isGap ? 'Zielabstand' : 'IST', 'Einheit', 'Quelle / Detail'], recent.map(item => [time(item.timestamp), number(item.value), display(item.unit), secondary(item.source, item.detail)]), 'Letzte zwölf Werte der ausgewählten Messreihe'));
  }

  function targetsPanel() {
    const metric = metricSelect('target-metric', targetDraft.metric);
    const operator = el('select', { id: 'target-operator', 'data-core-control': '' }, el('option', { value: 'gte' }, '≥ mindestens'), el('option', { value: 'lte' }, '≤ höchstens'));
    operator.value = targetDraft.operator;
    const target = el('input', { id: 'target-value', type: 'number', step: '1', min: '0', max: '1000000000000', value: targetDraft.target, placeholder: 'Ganzzahliges SOLL · 0–10¹²', required: true, 'data-core-control': '' });
    metric.addEventListener('change', () => { targetDraft.metric = metric.value; });
    operator.addEventListener('change', () => { targetDraft.operator = operator.value; });
    target.addEventListener('input', () => { targetDraft.target = target.value; });
    const form = el('form', { class: 'target-form' }, field('Metrik', 'target-metric', metric), field('Vergleich', 'target-operator', operator), field('SOLL · Ganzzahl', 'target-value', target), el('button', { type: 'submit', class: 'button', 'data-core-control': '' }, 'SOLL speichern'));
    form.addEventListener('submit', event => {
      event.preventDefault();
      const value = Number(target.value);
      if (!target.value.trim() || !Number.isSafeInteger(value)) { notify('SOLL muss eine exakt darstellbare Ganzzahl sein.', 'error'); return; }
      const input = { metric: metric.value, target: value, operator: operator.value };
      perform(async () => { commit(await core.SetTarget(input)); }, 'SOLL vom Core gespeichert; IST stammt ausschließlich aus Messungen.');
    });
    const targets = snapshot.targets;
    const passed = targets.filter(item => item.status === 'PASS').length;
    const measured = targets.filter(item => item.actual !== null).length;
    return panel('SOLL–IST · Kriterienabdeckung', 'API · SetTarget → GO → SQLITE',
      el('div', { class: 'panel-body' }, el('p', { class: 'coverage' }, targets.length ? `${number(passed)} / ${number(targets.length)} Kriterien erfüllt` : 'UNKNOWN · Keine Zielkriterien konfiguriert'), el('p', { class: 'form-help' }, targets.length ? `${number(measured)} Kriterien mit Messwert. Keine Aussage über Intelligenz oder allgemeine Systemreife.` : 'Ohne Kriterien gibt es keinen abgeleiteten Reifegrad. Unvermessene Kriterien bleiben OPEN; fehlendes IST wird nicht als 0 ausgegeben.')),
      form, table(['Metrik', 'Aktuelles SOLL', 'IST', 'Status', 'Gemessen · UTC'], targets.map(item => [secondary(METRICS[item.metric] || item.metric, item.metric), `${item.operator === 'gte' ? '≥' : '≤'} ${number(item.target)}`, item.actual === null ? '— · nicht gemessen' : number(item.actual), badge(item.status), time(item.measured_at)]), 'Tatsächlich konfigurierte Zielkriterien', '', 'Noch keine Zielkriterien. Ein SOLL kann ausdrücklich über den Core angelegt werden.'));
  }

  function signalPanel() {
    const input = el('textarea', { id: 'signal-text', rows: '5', placeholder: 'Textsignal eingeben …', 'aria-describedby': 'signal-help', 'data-core-control': '' });
    input.value = signalDraft;
    input.addEventListener('input', () => { signalDraft = input.value; });
    const form = el('form', { class: 'signal-form', novalidate: '' }, field('Eingehendes Textsignal', 'signal-text', input), el('p', { id: 'signal-help', class: 'form-help' }, 'Maximal 500 Unicode-Zeichen. Der Go-Core validiert, normalisiert, klassifiziert, zählt und bildet den Digest. Kein Code wird ausgeführt. Auch ungültige Eingaben werden im Core geprüft.'), el('div', { class: 'form-actions' }, el('span', { class: 'api-badge' }, 'API · SubmitSignal({text})'), el('button', { type: 'submit', class: 'button', 'data-core-control': '' }, 'Signal verarbeiten')));
    form.addEventListener('submit', event => {
      event.preventDefault();
      perform(async () => {
        const response = await core.SubmitSignal({ text: input.value });
        if (!response || !response.signal || typeof response.signal.normalized !== 'string' || typeof response.signal.digest !== 'string' || !Number.isSafeInteger(response.signal.word_count) || !Number.isSafeInteger(response.signal.character_count)) throw new Error('Ungültige Signalantwort des Go-Core.');
        validateSnapshot(response.snapshot);
        lastSignal = response.signal;
        commit(response.snapshot);
      }, 'Signal deterministisch verarbeitet. Keine Ausführung.', () => { lastSignal = null; });
    });
    const result = lastSignal ? el('div', { class: 'signal-result' }, keyValues([
      ['Klassifikation', display(lastSignal.classification)], ['Wörter', number(lastSignal.word_count)], ['Unicode-Zeichen', number(lastSignal.character_count)]
    ]), el('p', { class: 'result-section-label' }, 'DIGEST · BESTÄTIGTE ANTWORT'), el('code', { class: 'digest' }, lastSignal.digest), el('p', { class: 'result-section-label' }, 'VOLLSTÄNDIGER NORMALISIERTER OUTPUT'), el('pre', { class: 'normalized-output' }, lastSignal.normalized), el('p', { class: 'form-help' }, 'Nur letzte bestätigte Antwort im Frontend-Arbeitsspeicher; keine Ausführung, kein LLM.')) : el('div', { class: 'signal-empty' }, el('p', { class: 'muted small' }, '— · Noch keine bestätigte Signalantwort in dieser Sitzung.'));
    return el('div', { class: 'two-columns equal-columns' }, panel('Signal · Eingang', 'API · REIN DETERMINISTISCH', form), panel('Signal · tatsächlicher Output', 'KEINE BEFEHLSAUSFÜHRUNG', result));
  }

  function codePanel() {
    const root = el('input', { id: 'code-root', value: rootDraft, type: 'text', autocomplete: 'off', placeholder: 'Explizit freigegebener absoluter Projektpfad', 'data-core-control': '' });
    root.addEventListener('input', () => { rootDraft = root.value; });
    const form = el('form', { class: 'code-form', novalidate: '' }, field('Freigegebene Codewurzel · opt-in', 'code-root', root), el('button', { class: 'button', type: 'submit', 'data-core-control': '' }, 'Code jetzt messen'));
    form.addEventListener('submit', event => {
      event.preventDefault();
      perform(async () => { commit(await core.MeasureCode({ root: root.value })); }, 'Manuelle Dateimessung abgeschlossen. Bestätigte SHA-Befunde aktualisiert.');
    });
    return panel('Codezustand · manuelle SHA-Baseline / Diffs', 'API / DATEI · MeasureCode · NUR LESEN', form,
      el('p', { class: 'inline-note' }, 'Nur der ausdrücklich freigegebene Pfad wird gelesen. Erster Bestand = BASELINE, kein Änderungsnachweis. Danach ADDED / CHANGED / DELETED. Kein Watcher, kein Text-Diff-Editor, keine Dateiänderung.'),
      table(['Pfad / Quellordner', 'Befund', 'SHA vorher', 'SHA nachher', 'Zeit · UTC'], snapshot.code_changes.map(item => [secondary(item.path, item.root), badge(item.change), el('code', { class: 'hash-cell' }, display(item.before_hash)), el('code', { class: 'hash-cell' }, display(item.after_hash)), time(item.timestamp)]), 'Tatsächliche manuelle Dateivergleiche', 'code-table', 'Noch kein bestätigter Dateibefund. Erst ein manueller Scan erzeugt eine Baseline.'));
  }

  function checksPanel() {
    return panel('Lokale Checks · tatsächliche Befunde', 'API / SQL · RunChecks', el('div', { class: 'panel-body' }, el('div', { class: 'action-line' }, el('p', { class: 'small muted' }, 'SQLite-Integrität und lokale Core-Verträge. Kein Malware- oder Netzwerkscan.'), button('Checks ausführen', 'checks', 'checks-button'))), table(['Prüfung', 'Status', 'Befund'], snapshot.checks.map(check => [secondary(check.name, check.id), badge(check.status), display(check.message)]), 'Bestätigte lokale Checks', '', 'Noch keine bestätigten Checks.'));
  }

  function eventsPanel() {
    const status = el('select', { id: 'event-status', 'data-core-control': '' }, el('option', { value: '' }, 'Alle Zustände'), [...new Set(['OK', 'ERROR', ...snapshot.events.map(event => event.status), queryDraft.status].filter(Boolean))].map(value => el('option', { value }, value)));
    status.value = queryDraft.status;
    const correlation = el('input', { id: 'event-correlation', value: queryDraft.correlation_id, placeholder: 'Exakte Korrelations-ID', autocomplete: 'off', 'data-core-control': '' });
    const limit = el('select', { id: 'event-limit', 'data-core-control': '' }, [25, 50, 100, EVENT_LIMIT].map(value => el('option', { value }, String(value))));
    limit.value = String(queryDraft.limit);
    status.addEventListener('change', () => { queryDraft.status = status.value; });
    correlation.addEventListener('input', () => { queryDraft.correlation_id = correlation.value; });
    limit.addEventListener('change', () => { queryDraft.limit = Number(limit.value); });
    const form = el('form', { class: 'filter-form' }, field('Status', 'event-status', status), field('Korrelation', 'event-correlation', correlation), field('Max. Zeilen', 'event-limit', limit), el('button', { class: 'button', type: 'submit', 'data-core-control': '' }, 'Im Core filtern'));
    form.addEventListener('submit', event => {
      event.preventDefault();
      const query = { status: status.value, correlation_id: correlation.value.trim(), limit: Number(limit.value) };
      perform(async () => {
        const response = await core.FindEvents(query);
        if (!response || !Array.isArray(response.events) || !Number.isSafeInteger(response.total)) throw new Error('Ungültige Ereignisseite des Core.');
        eventPage = response;
        confirmedQuery = query;
        render();
      }, 'Ereignisfilter vom Core bestätigt.');
    });
    const events = (eventPage ? eventPage.events : snapshot.events).slice(0, EVENT_LIMIT);
    const total = eventPage ? eventPage.total : snapshot.metrics.events_total;
    const rows = events.map(event => [time(event.timestamp), secondary(event.source, `Session · ${display(event.session_id)}`), secondary(event.event_type, `ID · ${display(event.id)}${event.duration_ms === undefined || event.duration_ms === null ? '' : ` · ${event.duration_ms} ms`}`), badge(event.status), el('code', {}, display(event.correlation_id)), display(event.message)]);
    return panel('Ereignisse · begrenzter Audit-Ausschnitt', `${events.length} ZEILEN · GESAMT ${number(total)} · API / SQL`, form,
      el('p', { class: 'inline-note' }, confirmedQuery ? `Bestätigter Filter: ${confirmedQuery.status || 'alle Status'} · Korrelation ${confirmedQuery.correlation_id || 'alle'} · Limit ${confirmedQuery.limit}.` : `Snapshot-Ausschnitt, höchstens ${EVENT_LIMIT} Zeilen. „Aktualisieren“ lädt neu und hebt den bestätigten Filter auf.`),
      table(['Zeit · UTC', 'Quelle / Session', 'Vorgang / ID', 'Status', 'Korrelation', 'Nachricht'], rows, 'Persistierte Ereignisse', 'event-table'));
  }

  function chainPanel() {
    const head = snapshot.chain_head;
    const report = chainReport ? el('div', { class: 'chain-report' }, el('p', {}, badge(chainReport.intact ? 'INTAKT' : 'GEBROCHEN')), keyValues([
      ['Geprüfter Präfix', `${number(chainReport.checked)} Einträge · Kopfsequenz ${number(chainReport.head.sequence)}`], ['Geprüfter Hash', el('code', { class: 'hash-cell' }, chainReport.head.hash)], ['Erster Bruch', chainReport.first_broken === null ? '—' : number(chainReport.first_broken)], ['Grund', display(chainReport.reason)]
    ]), el('p', { class: 'form-help' }, 'Dieser Befund gilt nur für den oben geprüften Präfix. Die Prüfaktion selbst und weitere Aktionen können den aktuellen Kopf bereits fortgeschrieben haben.')) : el('p', { class: 'muted small' }, 'UNKNOWN · Kette in dieser Sitzung noch nicht ausdrücklich geprüft.');
    const exported = headExport ? el('div', { class: 'chain-export' }, el('p', { class: 'small accent' }, 'Exportpfad vom Core bestätigt'), el('code', { class: 'hash-cell' }, headExport.path), el('p', { class: 'form-help' }, `Exportierte Sequenz ${number(headExport.sequence)} · Hash ${headExport.hash}`)) : el('p', { class: 'form-help' }, 'Noch kein bestätigter Kopfexport.');
    return panel('Lokale Hashkette · prüfen und Kopf exportieren', 'API / SQL / DATEI · SHA-256', el('div', { class: 'panel-body stack' }, keyValues([
      ['Aktueller Kopf', `Sequenz ${number(head.sequence)}`], ['Aktueller Hash', el('code', { class: 'hash-cell' }, display(head.hash))]
    ]), el('div', { class: 'action-line' }, button('Kette prüfen', 'chain', 'chain-button'), button('Kopf als Text exportieren', 'export', 'export-button')), report, exported,
    el('p', { class: 'small muted' }, 'Lokale append-only Hashverkettung: erkennt Inkonsistenzen innerhalb der geprüften Kette. Ohne externen Vertrauensanker kein unabhängiger Manipulations- oder Wahrheitsnachweis. Ed25519-Signaturen: ausschließlich PH-12 · PLATZHALTER.')));
  }

  function boundariesPanel() {
    const rows = snapshot.boundaries.map(item => [secondary(item.name, `${display(item.kind)} · ${display(item.id)}`), display(item.direction), badge(item.status), secondary(item.protection, `Restrisiko: ${display(item.risk)}${item.ticket ? ` · ${item.ticket}` : ''}`)]);
    return panel('Sichtbare Grenzen · APIs / Dateien / SQL', 'TATSÄCHLICHER CORE-BEFUND',
      el('p', { class: 'inline-note' }, 'WebView → lokale Go-API → SQLite. Dateizugriff nur für ausdrückliche Messung und Kopfexport. Keine universelle Eindringlingserkennung. Sockets und externe API-Proxys sind nicht aktiv.'),
      table(['Grenze / Typ', 'Richtung', 'Status', 'Schutz / Restrisiko'], rows, 'Tatsächliche lokale Schnittstellengrenzen', 'boundary-table'));
  }

  function corePanel() {
    return panel('Core · lokale Identität und Nutzung', 'GO · SQLITE · KEIN LLM', el('div', { class: 'panel-body' }, keyValues([
      ['App / EXE', display(snapshot.app_name)], ['Anker / Wirt', `${display(snapshot.anchor)} / ${display(snapshot.owner)}`], ['Session', el('code', {}, display(snapshot.session_id))], ['Start · UTC', time(snapshot.started_at)], ['Laufzeit', `${number(snapshot.uptime_seconds)} s · zum Snapshot`], ['SQL / Datenpfad', el('code', { class: 'hash-cell' }, display(snapshot.data_path))]
    ])), table(['Session', 'Start · UTC', 'Ende · UTC', 'Status'], snapshot.sessions.slice(0, 8).map(item => [el('code', {}, item.session_id), time(item.started_at), time(item.ended_at), badge(item.status)]), 'Bis zu acht tatsächliche App-Sessions', '', 'Keine bestätigten Sessions.'));
  }

  function render() {
    if (!snapshot) return;
    const scroll = content.scrollTop;
    const focused = document.activeElement ? document.activeElement.id : '';
    content.replaceChildren(el('header', { class: 'station-header' }, el('div', {}, el('p', { class: 'eyebrow' }, 'LYKOS-OS · EIN COCKPIT · BESTÄTIGTER CORE-ZUSTAND'), el('h1', {}, 'Messen über Zeit'), el('p', { class: 'station-description' }, 'Ein- und Ausgaben. Messhistorie. SOLL–IST. Codebestand. Checks. Nachweise.')), el('span', { class: 'header-label' }, 'MANUELL · KEIN WATCHER')),
      el('div', { class: 'stack' }, el('div', { class: 'notice leitmotif' }, el('p', {}, 'Vision ohne Prüfung ist Illusion. Logik ohne Vision ist Stillstand. Wahrheit verbindet beide.'), el('p', {}, 'Ein gespeicherter Wahrheitsanspruch ist noch kein kryptografischer Wahrheitsnachweis.')), metricsPanel(), chartPanel(), targetsPanel(), signalPanel(), codePanel(), el('div', { class: 'two-columns equal-columns' }, checksPanel(), chainPanel()), eventsPanel(), boundariesPanel(), corePanel()));
    content.scrollTop = scroll;
    setBusy(busy);
    const restore = focused && document.getElementById(focused);
    if (restore && !restore.disabled) restore.focus({ preventScroll: true });
  }

  function commit(next) {
    snapshot = validateSnapshot(next);
    eventPage = null;
    confirmedQuery = null;
    document.documentElement.dataset.theme = snapshot.theme;
    text('sidebar-core', `CORE · ${display(snapshot.core_status)}`);
    text('topbar-core', `CORE · ${display(snapshot.core_status)}`);
    text('sidebar-owner', `${display(snapshot.anchor)} / ${display(snapshot.owner)}`);
    text('sidebar-version', `v${display(snapshot.version)}`);
    text('footer-session', `SESSION · ${display(snapshot.session_id)}`);
    document.getElementById('footer-session').title = snapshot.session_id;
    text('footer-snapshot', 'SNAPSHOT · NUR AUF ANFORDERUNG');
    const nextTheme = THEMES[(THEMES.indexOf(snapshot.theme) + 1) % THEMES.length];
    const themeButton = document.getElementById('theme-button');
    themeButton.title = `Aktuell: ${THEME_NAMES[snapshot.theme]} · Wechsel zu ${THEME_NAMES[nextTheme]}`;
    themeButton.setAttribute('aria-label', `Akzentfarbe: ${THEME_NAMES[snapshot.theme]}. Zu ${THEME_NAMES[nextTheme]} wechseln.`);
    render();
  }
  function setBusy(value) {
    busy = value;
    content.setAttribute('aria-busy', String(value));
    document.querySelectorAll('[data-core-control], #refresh-button, #theme-button').forEach(control => { control.disabled = value || !snapshot; });
  }
  function errorText(error) { return error instanceof Error ? error.message : typeof error === 'string' ? error : 'Keine lesbare Fehlermeldung vom Core.'; }
  function notify(message, kind = 'success') { toast.dataset.kind = kind; toast.textContent = message; toast.hidden = false; }
  async function perform(operation, message, onFailure = null) {
    if (busy || !snapshot || !core) return;
    const focusID = document.activeElement ? document.activeElement.id : '';
    setBusy(true);
    toast.hidden = true;
    try {
      await operation();
      notify(message);
    } catch (error) {
      if (onFailure) onFailure();
      let detail = `Core-Aktion fehlgeschlagen: ${errorText(error)}`;
      // A recovery read belongs to this explicit action, never to a timer or poll.
      try { commit(await core.Snapshot()); }
      catch (refreshError) { render(); detail += ` Snapshot ebenfalls fehlgeschlagen: ${errorText(refreshError)} Letzter bestätigter Zustand bleibt angezeigt.`; }
      notify(detail, 'error');
    } finally {
      setBusy(false);
      const control = focusID && document.getElementById(focusID);
      if (control && !control.disabled) control.focus({ preventScroll: true });
    }
  }

  document.addEventListener('click', event => {
    const control = event.target.closest('button[data-action]');
    if (!control || control.disabled) return;
    const action = control.dataset.action;
    if (action === 'reconnect') { initialize(); return; }
    if (!snapshot) return;
    if (action === 'refresh') perform(async () => { commit(await core.Snapshot()); }, 'Snapshot ausdrücklich aktualisiert.');
    if (action === 'theme') perform(async () => { commit(await core.SetTheme(THEMES[(THEMES.indexOf(snapshot.theme) + 1) % THEMES.length])); }, 'Akzentfarbe vom Core bestätigt und gespeichert.');
    if (action === 'checks') perform(async () => { commit(await core.RunChecks()); }, 'Lokale Checks abgeschlossen; tatsächliche Befunde aktualisiert.');
    if (action === 'chain') perform(async () => {
      const report = await core.VerifyChain();
      if (!report || typeof report.intact !== 'boolean' || !Number.isSafeInteger(report.checked) || !report.head || !Number.isSafeInteger(report.head.sequence) || typeof report.head.hash !== 'string') throw new Error('Ungültiger Kettenprüfbericht.');
      chainReport = report;
      // Verification can append an event; show its checked head separately from the refreshed head.
      commit(await core.Snapshot());
    }, 'Kettenprüfung abgeschlossen. Geprüfter Präfix und aktueller Kopf werden getrennt angezeigt.');
    if (action === 'export') perform(async () => {
      const result = await core.ExportHead();
      if (!result || typeof result.path !== 'string' || !result.path || !Number.isSafeInteger(result.sequence) || typeof result.hash !== 'string') throw new Error('Kein bestätigter Kopfexport vom Core.');
      headExport = result;
      commit(await core.Snapshot());
    }, 'Kopfexport vom Core bestätigt; der tatsächliche Pfad wird angezeigt.');
  });

  function renderWordmark() {
    // Preserve the existing offline pixel treatment and supplied wolf asset.
    const glyphs = {
      L: ['10000','10000','10000','10000','10000','10000','11111'], Y: ['10001','10001','01010','00100','00100','00100','00100'],
      K: ['10001','10010','10100','11000','10100','10010','10001'], O: ['01110','10001','10001','10001','10001','10001','01110'],
      S: ['01111','10000','10000','01110','00001','00001','11110'], '-': ['00000','00000','00000','11111','00000','00000','00000'],
      P: ['11110','10001','10001','11110','10000','10000','10000'], R: ['11110','10001','10001','11110','10100','10010','10001'],
      '5': ['11111','10000','10000','11110','00001','00001','11110']
    };
    const mark = document.getElementById('pixel-wordmark');
    mark.replaceChildren();
    Array.from('LYKOS-OS').forEach((character, index) => glyphs[character].forEach((row, y) => Array.from(row).forEach((pixel, x) => { if (pixel === '1') mark.append(svg('rect', { x: index * 6 + x, y, width: 1, height: 1 })); })));
  }
  async function waitForBindings() {
    // Bounded bootstrap discovery checks availability only, without calling the Core.
    const deadline = performance.now() + BINDING_WAIT_MS;
    while (true) {
      const binding = window.go && window.go.main && window.go.main.App;
      if (binding && METHODS.every(method => typeof binding[method] === 'function')) return binding;
      if (performance.now() >= deadline) throw new Error(`Erforderliche Bindings fehlen: ${METHODS.join(', ')}. Native Wails-Anwendung starten.`);
      await new Promise(resolve => setTimeout(resolve, BINDING_RETRY_MS));
    }
  }
  async function initialize() {
    renderWordmark();
    setBusy(true);
    try {
      core = await waitForBindings();
      commit(await core.Snapshot());
    } catch (error) {
      snapshot = null;
      text('sidebar-core', 'CORE · NICHT VERBUNDEN');
      text('topbar-core', 'CORE · NICHT VERBUNDEN');
      content.replaceChildren(el('section', { class: 'connection-state', role: 'alert' }, el('p', { class: 'eyebrow' }, 'LYKOS-OS · NATIVE CORE-VERBINDUNG'), el('h1', {}, 'Core nicht erreichbar'), el('p', {}, 'Dieses Cockpit benötigt die lokale Go-/SQLite-Anwendung. Es gibt keinen Browser-Ersatz, keine simulierten Messwerte und keine Frontend-Datenbank.'), el('p', { class: 'failure-detail' }, errorText(error)), el('div', { class: 'form-actions' }, button('Verbindung erneut anfordern', 'reconnect', 'reconnect-button'))));
      document.getElementById('reconnect-button').removeAttribute('data-core-control');
      notify('Core-Verbindung fehlgeschlagen. Messaktionen sind gesperrt.', 'error');
    } finally { setBusy(false); }
  }
  initialize();
})();
