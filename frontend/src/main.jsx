import { useCallback, useEffect, useMemo, useState } from 'react';
import { createRoot } from 'react-dom/client';
import './style.css';

const API = import.meta.env.VITE_API_URL || 'http://localhost:8080';
const sections = [
  ['dashboard', '▦', 'Dashboard'],
  ['assets', '⚓', 'Aset'],
  ['maintenance', '▤', 'Maintenance'],
  ['notifications', '♧', 'Notifikasi'],
];

async function api(path, { token, ...options } = {}) {
  const response = await fetch(`${API}${path}`, {
    ...options,
    headers: {
      ...(options.body ? { 'Content-Type': 'application/json' } : {}),
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...options.headers,
    },
  });
  const body = response.status === 204 ? null : await response.json().catch(() => null);
  if (!response.ok) throw new Error(body?.error || `Permintaan gagal (${response.status})`);
  return body;
}

function App() {
  const [token, setToken] = useState(() => localStorage.getItem('portops_token') || '');
  const [user, setUser] = useState(null);
  const [section, setSection] = useState('dashboard');
  const [assets, setAssets] = useState([]);
  const [reports, setReports] = useState([]);
  const [workOrders, setWorkOrders] = useState([]);
  const [notifications, setNotifications] = useState([]);
  const [options, setOptions] = useState({ categories: [], locations: [] });
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');

  const refresh = useCallback(async (activeToken = token) => {
    if (!activeToken) return;
    setBusy(true);
    try {
      const [assetData, reportData, woData, notificationData, optionData] = await Promise.all([
        api('/api/v1/assets', { token: activeToken }),
        api('/api/v1/reports', { token: activeToken }),
        api('/api/v1/work-orders', { token: activeToken }),
        api('/api/v1/notifications', { token: activeToken }),
        api('/api/v1/assets/options', { token: activeToken }),
      ]);
      setAssets(assetData);
      setReports(reportData);
      setWorkOrders(woData);
      setNotifications(notificationData);
      setOptions(optionData);
      setError('');
    } catch (err) {
      setError(err.message);
      if (/sesi|token/i.test(err.message)) signOut();
    } finally {
      setBusy(false);
    }
  }, [token]);

  useEffect(() => {
    if (!token) return;
    api('/api/v1/auth/me', { token })
      .then((result) => setUser(result.user))
      .catch(() => signOut());
    refresh(token);
  }, [token, refresh]);

  function signOut() {
    localStorage.removeItem('portops_token');
    setToken('');
    setUser(null);
  }

  async function perform(action, successMessage) {
    setError('');
    try {
      await action();
      setNotice(successMessage);
      window.setTimeout(() => setNotice(''), 2800);
      await refresh();
    } catch (err) {
      setError(err.message);
    }
  }

  async function login(email, password) {
    setBusy(true);
    setError('');
    try {
      const result = await api('/api/v1/auth/login', { method: 'POST', body: JSON.stringify({ email, password }) });
      localStorage.setItem('portops_token', result.access_token);
      setUser(result.user);
      setToken(result.access_token);
    } catch (err) {
      setError(err.message);
    } finally {
      setBusy(false);
    }
  }

  async function logout() {
    try { await api('/api/v1/auth/logout', { method: 'POST', token }); } catch { /* local sign-out still clears the session */ }
    signOut();
  }

  const unread = notifications.filter((item) => !item.is_read).length;
  if (!token || !user) return <Login onLogin={login} busy={busy} error={error} />;

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand"><span className="brand-mark">P</span><div><b>PortOps</b><small>PORT OPERATIONS</small></div></div>
        <div className="nav-caption">MENU UTAMA</div>
        <nav>{sections.map(([key, icon, label]) => <button key={key} className={`nav-item ${section === key ? 'active' : ''}`} onClick={() => setSection(key)}><span>{icon}</span>{label}{key === 'notifications' && unread > 0 && <em>{unread}</em>}</button>)}</nav>
        <div className="sidebar-bottom"><div className="status-dot" /> Semua sistem siap</div>
      </aside>
      <main className="main-area">
        <header className="topbar"><div><span className="eyebrow">PORT OPERATIONS &amp; ASSET MANAGEMENT</span><h1>{sections.find(([key]) => key === section)?.[2]}</h1></div><div className="profile"><div className="avatar">{user.full_name?.slice(0, 1).toUpperCase()}</div><div className="profile-copy"><b>{user.full_name}</b><small>{user.role?.replace('_', ' ')}</small></div><button className="text-button" onClick={logout}>Keluar</button></div></header>
        {error && <div className="alert error">{error}<button onClick={() => setError('')}>×</button></div>}
        {notice && <div className="alert success">{notice}</div>}
        {busy && <div className="loading-line" />}
        {section === 'dashboard' && <Dashboard assets={assets} reports={reports} workOrders={workOrders} notifications={notifications} />}
        {section === 'assets' && <AssetsPage assets={assets} options={options} user={user} run={perform} />}
        {section === 'maintenance' && <MaintenancePage assets={assets} reports={reports} workOrders={workOrders} user={user} token={token} run={perform} />}
        {section === 'notifications' && <NotificationsPage notifications={notifications} />}
      </main>
    </div>
  );
}

function Login({ onLogin, busy, error }) {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  function submit(event) { event.preventDefault(); onLogin(email, password); }
  return <div className="login-page"><div className="login-art"><div className="brand light"><span className="brand-mark">P</span><div><b>PortOps</b><small>PORT OPERATIONS</small></div></div><div className="login-message"><span className="eyebrow">PORT FACILITY MANAGEMENT</span><h1>Operasi pelabuhan,<br />dalam satu kendali.</h1><p>Pantau aset, tangani laporan, dan kelola pemeliharaan fasilitas pelabuhan.</p><div className="wave-lines">〰　〰　〰</div></div><small className="login-foot">SISTEM MANAJEMEN OPERASIONAL</small></div><div className="login-form-wrap"><form className="login-form" onSubmit={submit}><span className="eyebrow teal">SELAMAT DATANG KEMBALI</span><h2>Masuk ke PortOps</h2><p>Gunakan akun yang diberikan administrator.</p>{error && <div className="form-error">{error}</div>}<label>Email<input type="email" value={email} onChange={(e) => setEmail(e.target.value)} autoComplete="username" required /></label><label>Password<input type="password" value={password} onChange={(e) => setPassword(e.target.value)} autoComplete="current-password" required /></label><button className="primary-button full" disabled={busy}>{busy ? 'Memeriksa…' : 'Masuk'} <span>→</span></button><small className="login-note">Akses Anda dilindungi dengan autentikasi PortOps.</small></form></div></div>;
}

function Dashboard({ assets, reports, workOrders, notifications }) {
  const good = assets.filter((x) => x.condition_status === 'good').length;
  const needsAttention = assets.filter((x) => x.condition_status !== 'good').length;
  const activeReports = reports.filter((x) => !['completed', 'rejected'].includes(x.status)).length;
  const activeWO = workOrders.filter((x) => !['completed', 'cancelled'].includes(x.status)).length;
  return <div className="page-content"><div className="welcome-row"><div><h2>Ringkasan operasional</h2><p>Pantau kondisi fasilitas dan pekerjaan yang sedang berjalan.</p></div><span className="date-chip">● LIVE · DATA TERKINI</span></div><div className="stat-grid"><Stat label="Total aset aktif" value={assets.length} icon="⚓" tone="blue" sub="Terdaftar di sistem" /><Stat label="Kondisi baik" value={good} icon="✓" tone="green" sub={`${needsAttention} perlu perhatian`} /><Stat label="Laporan terbuka" value={activeReports} icon="!" tone="orange" sub="Menunggu tindak lanjut" /><Stat label="Work order aktif" value={activeWO} icon="↻" tone="purple" sub="Sedang dikerjakan" /></div><div className="dashboard-grid"><section className="panel"><div className="panel-heading"><div><h3>Aktivitas maintenance</h3><p>Laporan dan pekerjaan terbaru</p></div><span className="subtle-count">{reports.length + workOrders.length} aktivitas</span></div>{reports.length === 0 && workOrders.length === 0 ? <Empty text="Belum ada aktivitas maintenance." /> : <div className="activity-list">{[...reports.map((x) => ({ ...x, kind: 'Laporan kerusakan', time: x.reported_at })), ...workOrders.map((x) => ({ ...x, kind: 'Work Order', time: x.created_at }))].sort((a, b) => new Date(b.time) - new Date(a.time)).slice(0, 6).map((x) => <div className="activity-item" key={`${x.kind}-${x.id}`}><span className="activity-icon">{x.kind === 'Work Order' ? '↻' : '!'}</span><div className="activity-copy"><b>{x.title}</b><small>{x.kind} · {x.asset_name}</small></div><Status value={x.status} /></div>)}</div>}</section><section className="panel condition-panel"><div className="panel-heading"><div><h3>Kondisi aset</h3><p>Ringkasan inventaris aktif</p></div></div><div className="condition-number">{assets.length}<small>total aset</small></div><div className="condition-bar"><span style={{ width: `${assets.length ? (good / assets.length) * 100 : 0}%` }} /></div><div className="legend"><span><i className="green-dot" /> Baik <b>{good}</b></span><span><i className="orange-dot" /> Perlu perhatian <b>{needsAttention}</b></span></div><div className="notification-mini"><b>Notifikasi terbaru</b><span>{notifications[0]?.title || 'Belum ada notifikasi'}</span></div></section></div></div>;
}

function Stat({ label, value, icon, tone, sub }) { return <div className="stat-card"><div className={`stat-icon ${tone}`}>{icon}</div><span className="stat-label">{label}</span><strong>{value}</strong><small>{sub}</small></div>; }

function AssetsPage({ assets, options, user, run }) {
  const [query, setQuery] = useState('');
  const [showForm, setShowForm] = useState(false);
  const [editing, setEditing] = useState(null);
  const [filter, setFilter] = useState('all');
  const canEdit = ['administrator', 'maintenance_staff'].includes(user.role);
  const filtered = useMemo(() => assets.filter((x) => (filter === 'all' || x.condition_status === filter) && `${x.asset_code} ${x.name} ${x.category_name} ${x.location_name}`.toLowerCase().includes(query.toLowerCase())), [assets, filter, query]);
  async function save(event) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    const body = Object.fromEntries(form.entries());
    body.category_id = Number(body.category_id); body.location_id = Number(body.location_id);
    await run(() => api(editing ? `/api/v1/assets/${editing.id}` : '/api/v1/assets', { method: editing ? 'PUT' : 'POST', token: localStorage.getItem('portops_token'), body: JSON.stringify(body) }), editing ? 'Perubahan aset disimpan.' : 'Aset berhasil ditambahkan.');
    setShowForm(false);
    setEditing(null);
  }
  async function remove(asset) {
    if (!window.confirm(`Hapus aset ${asset.asset_code}?`)) return;
    await run(() => api(`/api/v1/assets/${asset.id}`, { method: 'DELETE', token: localStorage.getItem('portops_token') }), 'Aset dinonaktifkan.');
  }
  return <div className="page-content"><div className="section-toolbar"><div><h2>Daftar aset</h2><p>Kelola inventaris fasilitas dan peralatan pelabuhan.</p></div>{canEdit && <button className="primary-button" onClick={() => { setEditing(null); setShowForm(!showForm); }}>＋ Tambah aset</button>}</div>{showForm && <form className="panel asset-form" onSubmit={save}><div className="form-title"><div><h3>{editing ? 'Edit aset' : 'Tambah aset baru'}</h3><p>Isi informasi dasar aset dan lokasi penempatan.</p></div><button type="button" className="icon-button" onClick={() => { setShowForm(false); setEditing(null); }}>×</button></div><div className="form-grid"><label>Kode aset<input name="asset_code" defaultValue={editing?.asset_code || ''} placeholder="AST-CRN-002" required maxLength="60" /></label><label>Nama aset<input name="name" defaultValue={editing?.name || ''} placeholder="Harbor Crane 02" required maxLength="150" /></label><label>Kategori<select name="category_id" required defaultValue={editing?.category_id || ''}><option value="" disabled>Pilih kategori</option>{options.categories.map((x) => <option key={x.id} value={x.id}>{x.name}</option>)}</select></label><label>Lokasi<select name="location_id" required defaultValue={editing?.location_id || ''}><option value="" disabled>Pilih lokasi</option>{options.locations.map((x) => <option key={x.id} value={x.id}>{x.name}</option>)}</select></label><label>Kondisi<select name="condition_status" defaultValue={editing?.condition_status || 'good'}><option value="good">Baik</option><option value="needs_attention">Perlu perhatian</option><option value="damaged">Rusak</option><option value="out_of_service">Tidak beroperasi</option></select></label><label>Produsen<input name="manufacturer" defaultValue={editing?.manufacturer || ''} maxLength="120" /></label><label>Model<input name="model" defaultValue={editing?.model || ''} maxLength="120" /></label><label>Nomor seri<input name="serial_number" defaultValue={editing?.serial_number || ''} maxLength="120" /></label></div><label>Deskripsi<textarea name="description" defaultValue={editing?.description || ''} rows="2" /></label><button className="primary-button" type="submit">Simpan aset</button></form>}<div className="panel table-panel"><div className="table-tools"><div className="searchbox"><span>⌕</span><input placeholder="Cari kode, nama, lokasi…" value={query} onChange={(e) => setQuery(e.target.value)} /></div><select value={filter} onChange={(e) => setFilter(e.target.value)}><option value="all">Semua kondisi</option><option value="good">Baik</option><option value="needs_attention">Perlu perhatian</option><option value="damaged">Rusak</option><option value="out_of_service">Tidak beroperasi</option></select><span className="subtle-count">{filtered.length} aset</span></div><div className="table-scroll"><table><thead><tr><th>KODE ASET</th><th>NAMA ASET</th><th>KATEGORI</th><th>LOKASI</th><th>KONDISI</th>{canEdit && <th />}</tr></thead><tbody>{filtered.map((x) => <tr key={x.id}><td><b className="code-text">{x.asset_code}</b></td><td><b>{x.name}</b><small>{x.manufacturer || '—'} {x.model || ''}</small></td><td>{x.category_name}</td><td>{x.location_name}</td><td><Status value={x.condition_status} /></td>{canEdit && <td>{user.role === 'administrator' && <button className="danger-link" onClick={() => remove(x)}>Nonaktifkan</button>}<button className="danger-link" onClick={() => { setEditing(x); setShowForm(true); }}>Edit</button></td>}</tr>)}</tbody></table>{filtered.length === 0 && <Empty text="Tidak ada aset yang cocok." />}</div></div></div>;
}

function MaintenancePage({ assets, reports, workOrders, user, token, run }) {
  const [reportForm, setReportForm] = useState(false);
  const [woForm, setWoForm] = useState(null);
  const canWork = ['administrator', 'maintenance_staff'].includes(user.role);
  async function submitReport(event) {
    event.preventDefault(); const body = Object.fromEntries(new FormData(event.currentTarget).entries()); body.asset_id = Number(body.asset_id);
    await run(() => api('/api/v1/reports', { method: 'POST', token, body: JSON.stringify(body) }), 'Laporan kerusakan berhasil dibuat.'); setReportForm(false);
  }
  async function changeReport(id, status) { await run(() => api(`/api/v1/reports/${id}/status`, { method: 'PATCH', token, body: JSON.stringify({ status }) }), 'Status laporan diperbarui.'); }
  async function createWO(event) { event.preventDefault(); const body = Object.fromEntries(new FormData(event.currentTarget).entries()); body.damage_report_id = Number(body.damage_report_id); await run(() => api('/api/v1/work-orders', { method: 'POST', token, body: JSON.stringify(body) }), 'Work Order berhasil dibuat.'); setWoForm(null); }
  async function changeWO(id, status) { await run(() => api(`/api/v1/work-orders/${id}/status`, { method: 'PATCH', token, body: JSON.stringify({ status }) }), 'Status Work Order diperbarui.'); }
  return <div className="page-content"><div className="section-toolbar"><div><h2>Pemeliharaan &amp; perbaikan</h2><p>Ikuti laporan kerusakan sampai pekerjaan selesai.</p></div>{<button className="primary-button" onClick={() => setReportForm(!reportForm)}>＋ Buat laporan</button>}</div>{reportForm && <form className="panel asset-form" onSubmit={submitReport}><div className="form-title"><div><h3>Laporan kerusakan baru</h3><p>Pilih aset dan jelaskan kondisi yang ditemukan.</p></div><button type="button" className="icon-button" onClick={() => setReportForm(false)}>×</button></div><div className="form-grid"><label>Aset<select name="asset_id" required defaultValue=""><option value="" disabled>Pilih aset</option>{assets.map((x) => <option key={x.id} value={x.id}>{x.asset_code} — {x.name}</option>)}</select></label><label>Tingkat keparahan<select name="severity" defaultValue="medium"><option value="low">Rendah</option><option value="medium">Sedang</option><option value="high">Tinggi</option><option value="critical">Kritis</option></select></label><label className="span-2">Judul<input name="title" required maxLength="180" placeholder="Contoh: Kebocoran hidrolik" /></label><label className="span-2">Deskripsi<textarea name="description" required rows="3" /></label></div><button className="primary-button">Kirim laporan</button></form>}<div className="maintenance-grid"><section className="panel"><div className="panel-heading"><div><h3>Laporan kerusakan</h3><p>{reports.length} laporan tercatat</p></div></div>{reports.length === 0 ? <Empty text="Belum ada laporan." /> : <div className="stack-list">{reports.map((r) => <article className="work-card" key={r.id}><div className="work-card-head"><div><span className="code-text">{r.report_code}</span><h4>{r.title}</h4></div><Status value={r.status} /></div><p>{r.asset_code} · {r.asset_name} · {r.severity}</p><small>{r.description}</small>{canWork && <div className="card-actions">{r.status === 'reported' && <><button className="small-button" onClick={() => changeReport(r.id, 'verified')}>Verifikasi</button><button className="small-button quiet" onClick={() => changeReport(r.id, 'rejected')}>Tolak</button></>}{r.status === 'verified' && !workOrders.some((w) => w.damage_report_id?.Valid ? w.damage_report_id.Int64 === r.id : w.damage_report_id === r.id) && <button className="small-button" onClick={() => setWoForm(r.id)}>Buat Work Order</button>}</div>}</article>)}</div>}</section><section className="panel"><div className="panel-heading"><div><h3>Work Orders</h3><p>{workOrders.length} pekerjaan tercatat</p></div></div>{woForm && <form className="inline-form" onSubmit={createWO}><label>Judul<input name="title" required defaultValue="Tindak lanjut laporan" /></label><label>Detail<textarea name="work_description" rows="2" required /></label><label>Prioritas<select name="priority" defaultValue="medium"><option value="low">Rendah</option><option value="medium">Sedang</option><option value="high">Tinggi</option><option value="critical">Kritis</option></select></label><input type="hidden" name="damage_report_id" value={woForm} /><button className="primary-button">Buat WO</button><button type="button" className="text-button" onClick={() => setWoForm(null)}>Batal</button></form>}{workOrders.length === 0 ? <Empty text="Belum ada Work Order." /> : <div className="stack-list">{workOrders.map((w) => <article className="work-card" key={w.id}><div className="work-card-head"><div><span className="code-text">{w.wo_code}</span><h4>{w.title}</h4></div><Status value={w.status} /></div><p>{w.asset_code} · Prioritas {w.priority}</p><small>{w.work_description}</small>{canWork && <div className="card-actions">{w.status === 'open' && <button className="small-button" onClick={() => changeWO(w.id, 'in_progress')}>Mulai pekerjaan</button>}{w.status === 'in_progress' && <button className="small-button" onClick={() => changeWO(w.id, 'completed')}>Tandai selesai</button>}</div>}</article>)}</div>}</section></div></div>;
}

function NotificationsPage({ notifications }) { return <div className="page-content"><div className="section-toolbar"><div><h2>Pusat notifikasi</h2><p>Event laporan dan Work Order terbaru.</p></div></div><section className="panel">{notifications.length === 0 ? <Empty text="Belum ada notifikasi." /> : <div className="stack-list">{notifications.map((n) => <article className="notification-card" key={n.id}><span className="activity-icon">{n.event_type?.startsWith('work_order') ? '↻' : '!'}</span><div><h4>{n.title}</h4><p>{n.message}</p><small>{new Date(n.created_at).toLocaleString('id-ID')} · {n.event_type}</small></div></article>)}</div>}</section></div>; }

function Status({ value }) { const labels = { good: 'Baik', needs_attention: 'Perlu perhatian', damaged: 'Rusak', out_of_service: 'Tidak beroperasi', reported: 'Dilaporkan', verified: 'Terverifikasi', in_progress: 'Berjalan', completed: 'Selesai', rejected: 'Ditolak', open: 'Terbuka', cancelled: 'Dibatalkan' }; return <span className={`status-pill ${value}`}>{labels[value] || value}</span>; }
function Empty({ text }) { return <div className="empty-state"><span>◌</span><p>{text}</p></div>; }

createRoot(document.getElementById('root')).render(<App />);
