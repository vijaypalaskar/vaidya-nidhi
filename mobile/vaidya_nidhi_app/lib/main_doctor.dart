import 'package:flutter/material.dart';
import 'core/api_client.dart';
import 'core/app_theme.dart';
import 'core/change_password_dialog.dart';
import 'core/fcm_service.dart';
import 'core/fire_safety_sheet.dart';
import 'core/my_space_tab.dart';
import 'core/shared_login.dart';
import 'core/voice_service.dart';

void main() => runApp(const DoctorCompanionApp());

class DoctorCompanionApp extends StatefulWidget {
  const DoctorCompanionApp({super.key});

  @override
  State<DoctorCompanionApp> createState() => _DoctorCompanionAppState();
}

class _DoctorCompanionAppState extends State<DoctorCompanionApp> {
  final _api = ApiClient();
  Session? _session;

  @override
  Widget build(BuildContext context) {
    return ValueListenableBuilder<ThemeMode>(
      valueListenable: AppTheme.mode,
      builder: (_, mode, __) => MaterialApp(
        title: 'Vaidya Nidhi Doctor',
        debugShowCheckedModeBanner: false,
        theme: AppTheme.light(),
        darkTheme: AppTheme.dark(),
        themeMode: mode,
        home: _session == null
            ? SharedLoginScreen(
                appTitle: 'Vaidya Nidhi — Doctor',
                subtitle: 'Live OPD Queue, Patient 360°, Voice SOAP & My Space',
                defaultUsername: 'dr.deshmukh',
                demoUsers: const ['dr.deshmukh', 'rmo.ewh', 'anesth.ewh'],
                demoAccounts: const [
                  {'label': 'One-Time Hospital', 'slug': 'siddharth', 'user': 'siddharth.admin'},
                  {'label': 'Lease Hospital', 'slug': 'citylife', 'user': 'citylife.admin'},
                ],
                api: _api,
                onSignedIn: (s) => setState(() => _session = s),
              )
            : _DoctorHome(
                session: _session!,
                api: _api,
                onSignOut: () => setState(() => _session = null),
              ),
      ),
    );
  }
}

class _DoctorHome extends StatefulWidget {
  const _DoctorHome({required this.session, required this.api, required this.onSignOut});
  final Session session;
  final ApiClient api;
  final VoidCallback onSignOut;

  @override
  State<_DoctorHome> createState() => _DoctorHomeState();
}

class _DoctorHomeState extends State<_DoctorHome> {
  int _tab = 0;
  final _voice = VoiceNoteService();
  bool _listening = false;
  String _voiceLocale = 'mr_IN';
  Map<String, dynamic> _summary = {};
  List<dynamic> _pendingLabs = [];
  List<dynamic> _patients = [];
  List<dynamic> _fireAlarms = [];
  Map<String, dynamic>? _plan;
  String _patientSearch = '';
  final _noteCtrl = TextEditingController();
  String _soap = '';

  @override
  void initState() {
    super.initState();
    _load();
    FcmService.initAndRegister(api: widget.api, token: widget.session.token, appFlavor: 'doctor');
  }

  @override
  void dispose() {
    _noteCtrl.dispose();
    super.dispose();
  }

  Future<void> _load() async {
    try {
      final data = await widget.api.get('/api/mobile/doctor/summary', token: widget.session.token);
      if (mounted) setState(() => _summary = Map<String, dynamic>.from(data as Map));
    } catch (_) {}
    try {
      final labs = await widget.api.get('/api/clinical/diagnostics', token: widget.session.token) as List<dynamic>;
      if (mounted) {
        setState(() => _pendingLabs = labs.where((l) => l['status'] != 'Approved').toList());
      }
    } catch (_) {}
    try {
      final pts = await widget.api.get('/api/clinical/patients', token: widget.session.token) as List<dynamic>;
      if (mounted) setState(() => _patients = pts);
    } catch (_) {}
    try {
      final fs = await widget.api.get('/api/ops/fire-safety/summary', token: widget.session.token);
      if (fs is Map && mounted) setState(() => _fireAlarms = (fs['active_alarms'] as List<dynamic>?) ?? []);
    } catch (_) {}
    try {
      final p = await widget.api.get('/api/plans/my-usage', token: widget.session.token);
      if (p is Map && mounted) setState(() => _plan = Map<String, dynamic>.from(p));
    } catch (_) {}
  }

  Future<void> _openPatient360(Map<String, dynamic> pt) async {
    List<dynamic> timeline = [];
    try {
      final res = await widget.api.get('/api/clinical/patients/${pt['id']}/timeline', token: widget.session.token);
      if (res is List) timeline = res;
    } catch (_) {}
    if (!mounted) return;
    showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      builder: (ctx) => DraggableScrollableSheet(
        expand: false,
        initialChildSize: 0.65,
        maxChildSize: 0.92,
        builder: (_, ctrl) => ListView(
          controller: ctrl,
          padding: const EdgeInsets.all(18),
          children: [
            Row(
              children: [
                const CircleAvatar(backgroundColor: AppTheme.teal, child: Icon(Icons.person, color: Colors.white)),
                const SizedBox(width: 12),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(pt['full_name']?.toString() ?? 'Patient', style: const TextStyle(fontSize: 17, fontWeight: FontWeight.w800)),
                      Text('${pt['uhid'] ?? ''} · ${pt['gender'] ?? ''} · ${pt['age_years'] ?? ''}y · ${pt['blood_group'] ?? '—'}', style: const TextStyle(fontSize: 12)),
                    ],
                  ),
                ),
              ],
            ),
            const SizedBox(height: 12),
            if ((pt['allergies'] ?? 'None').toString() != 'None' && (pt['allergies'] ?? '').toString().isNotEmpty)
              Card(
                color: AppTheme.danger.withValues(alpha: 0.1),
                child: ListTile(
                  leading: const Icon(Icons.warning_amber, color: AppTheme.danger),
                  title: Text('Allergy Alert: ${pt['allergies']}', style: const TextStyle(fontWeight: FontWeight.w700, color: AppTheme.danger)),
                ),
              ),
            const SizedBox(height: 8),
            const Text('Clinical Timeline (OPD / IPD / Labs)', style: TextStyle(fontWeight: FontWeight.bold, fontSize: 14)),
            const SizedBox(height: 6),
            if (timeline.isEmpty)
              const Card(child: Padding(padding: EdgeInsets.all(14), child: Text('No clinical events recorded yet.'))),
            for (final ev in timeline)
              Card(
                child: ListTile(
                  leading: Icon(
                    ev['kind'] == 'IPD'
                        ? Icons.bed
                        : ev['kind'] == 'OPD'
                            ? Icons.medical_services_outlined
                            : Icons.biotech_outlined,
                    color: AppTheme.teal,
                  ),
                  title: Text(ev['title']?.toString() ?? ev['kind']?.toString() ?? 'Event'),
                  subtitle: Text('${ev['date'] ?? ''} ${ev['detail'] ?? ''}'.trim()),
                  trailing: Text(ev['status']?.toString() ?? '', style: const TextStyle(fontSize: 11.5, fontWeight: FontWeight.w600)),
                ),
              ),
          ],
        ),
      ),
    );
  }

  Future<void> _toggleMic() async {
    if (_listening) {
      await _voice.stop();
      if (mounted) setState(() => _listening = false);
      return;
    }
    setState(() => _listening = true);
    await _voice.listen(
      localeId: _voiceLocale,
      onResult: (text) {
        if (mounted) _noteCtrl.text = text;
      },
    );
  }

  Future<void> _approveLab(dynamic id) async {
    try {
      await widget.api.patch('/api/clinical/diagnostics/$id', {'status': 'Approved'}, token: widget.session.token);
      if (mounted) ScaffoldMessenger.of(context).showSnackBar(const SnackBar(content: Text('Lab report remotely approved')));
      _load();
    } catch (_) {}
  }

  Future<void> _generateSOAP() async {
    try {
      final res = await widget.api.post(
        '/api/ai/soap-from-voice',
        {'transcript': _noteCtrl.text.trim(), 'language': 'mr-IN'},
        token: widget.session.token,
      ) as Map<String, dynamic>;
      if (mounted) {
        setState(() => _soap = res['soap_text']?.toString() ?? res['soap'].toString());
      }
    } catch (e) {
      if (mounted) setState(() => _soap = 'Error: $e');
    }
  }

  @override
  Widget build(BuildContext context) {
    final filteredPts = _patients.where((pt) {
      if (_patientSearch.trim().isEmpty) return true;
      final hay = '${pt['full_name']} ${pt['uhid']} ${pt['phone']}'.toLowerCase();
      return hay.contains(_patientSearch.trim().toLowerCase());
    }).toList();

    final licType = _plan?['license_type']?.toString() ?? widget.session.licenseType;
    final planName = _plan?['plan_name']?.toString() ?? widget.session.planName;
    final licLabel = licType == 'OneTime'
        ? 'One-Time + AMC'
        : licType == 'Lease'
            ? 'Lease'
            : 'SaaS';
    final pillText = planName.isNotEmpty ? '$planName · $licLabel' : licLabel;

    final pages = [
      // Tab 0: Home
      RefreshIndicator(
        onRefresh: _load,
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            Card(
              margin: const EdgeInsets.only(bottom: 12),
              child: Padding(
                padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 12),
                child: Row(
                  children: [
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            'Welcome, ${widget.session.fullName}',
                            style: const TextStyle(fontSize: 15, fontWeight: FontWeight.w700),
                            overflow: TextOverflow.ellipsis,
                          ),
                          const SizedBox(height: 2),
                          Text(
                            '${widget.session.role} · ${widget.session.tenantName}',
                            style: const TextStyle(fontSize: 12),
                            overflow: TextOverflow.ellipsis,
                          ),
                        ],
                      ),
                    ),
                    Chip(
                      visualDensity: VisualDensity.compact,
                      label: Text(pillText, style: const TextStyle(fontSize: 10.5, fontWeight: FontWeight.w700)),
                    ),
                  ],
                ),
              ),
            ),
            LayoutBuilder(
              builder: (context, constraints) {
                final cols = constraints.maxWidth >= 600 ? 4 : 2;
                final items = [
                  ('OPD Waiting', '${_summary['opd_waiting'] ?? 0}', Icons.queue),
                  ('IPD Ward Rounds', '${_summary['ipd_rounds'] ?? 0}', Icons.bed),
                  ('Scheduled OT', '${_summary['scheduled_ot'] ?? 0}', Icons.medical_services),
                  ('Lab Approvals', '${_summary['pending_approvals'] ?? 0}', Icons.biotech),
                ];
                return GridView.builder(
                  itemCount: 4,
                  shrinkWrap: true,
                  physics: const NeverScrollableScrollPhysics(),
                  gridDelegate: SliverGridDelegateWithFixedCrossAxisCount(
                    crossAxisCount: cols,
                    mainAxisExtent: 108,
                    crossAxisSpacing: 10,
                    mainAxisSpacing: 10,
                  ),
                  itemBuilder: (_, i) => _kpi(items[i].$1, items[i].$2, items[i].$3),
                );
              },
            ),
            const SizedBox(height: 12),
            Card(
              child: ListTile(
                leading: const Icon(Icons.account_balance_wallet, color: AppTheme.teal),
                title: const Text('Revenue / Payout Dashboard'),
                trailing: Text('₹${_summary['payout_inr'] ?? 0}', style: const TextStyle(fontSize: 18, fontWeight: FontWeight.bold)),
              ),
            ),
            const SizedBox(height: 8),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Row(
                      mainAxisAlignment: MainAxisAlignment.spaceBetween,
                      children: [
                        const Expanded(child: Text('IPD Ward Round Voice Note (MR / HI / EN)', style: TextStyle(fontWeight: FontWeight.bold))),
                        DropdownButton<String>(
                          value: _voiceLocale,
                          items: const [
                            DropdownMenuItem(value: 'mr_IN', child: Text('MR')),
                            DropdownMenuItem(value: 'hi_IN', child: Text('HI')),
                            DropdownMenuItem(value: 'en_IN', child: Text('EN')),
                          ],
                          onChanged: (v) => setState(() => _voiceLocale = v ?? 'mr_IN'),
                        ),
                      ],
                    ),
                    const SizedBox(height: 8),
                    TextField(controller: _noteCtrl, maxLines: 3, decoration: const InputDecoration(hintText: 'Dictate or type ward round note...')),
                    const SizedBox(height: 8),
                    Row(
                      children: [
                        OutlinedButton.icon(
                          onPressed: _toggleMic,
                          icon: Icon(_listening ? Icons.stop_circle : Icons.mic),
                          label: Text(_listening ? 'Stop' : 'Dictate'),
                        ),
                        const SizedBox(width: 8),
                        Expanded(
                          child: FilledButton.icon(onPressed: _generateSOAP, icon: const Icon(Icons.auto_awesome), label: const Text('Structure SOAP via AI')),
                        ),
                      ],
                    ),
                    if (_soap.isNotEmpty) ...[const SizedBox(height: 8), Text(_soap, style: const TextStyle(fontSize: 12))],
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
      // Tab 1: Patients & Patient 360°
      RefreshIndicator(
        onRefresh: _load,
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            TextField(
              decoration: const InputDecoration(
                hintText: 'Search patient by name, UHID or phone...',
                prefixIcon: Icon(Icons.search),
              ),
              onChanged: (v) => setState(() => _patientSearch = v),
            ),
            const SizedBox(height: 12),
            if (filteredPts.isEmpty)
              const Card(child: Padding(padding: EdgeInsets.all(16), child: Text('No matching patients found.'))),
            for (final pt in filteredPts)
              Card(
                child: ListTile(
                  leading: const CircleAvatar(backgroundColor: AppTheme.teal, child: Icon(Icons.person_outline, color: Colors.white, size: 20)),
                  title: Text(pt['full_name']?.toString() ?? 'Patient'),
                  subtitle: Text('${pt['uhid'] ?? ''} · ${pt['phone'] ?? ''} · ${pt['gender'] ?? ''} ${pt['age_years'] ?? ''}y'),
                  trailing: const Icon(Icons.chevron_right),
                  onTap: () => _openPatient360(Map<String, dynamic>.from(pt as Map)),
                ),
              ),
          ],
        ),
      ),
      // Tab 2: Pending Lab & Radiology Approvals
      RefreshIndicator(
        onRefresh: _load,
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            if (_pendingLabs.isEmpty)
              const Card(child: Padding(padding: EdgeInsets.all(16), child: Text('All lab & radiology reports are approved!'))),
            for (final lab in _pendingLabs)
              Card(
                child: ListTile(
                  leading: const Icon(Icons.biotech, color: AppTheme.teal),
                  title: Text('${lab['test_name']} (${lab['order_kind']})'),
                  subtitle: Text('${lab['patient_name']} · ${lab['status']}'),
                  trailing: FilledButton(
                    onPressed: () => _approveLab(lab['id']),
                    child: const Text('Approve'),
                  ),
                ),
              ),
          ],
        ),
      ),
      // Tab 3: My Space (Attendance, Slips, Leaves)
      MySpaceTab(session: widget.session, api: widget.api),
    ];

    return Scaffold(
      appBar: AppBar(
        title: Text(widget.session.fullName, overflow: TextOverflow.ellipsis),
        actions: [
          IconButton(
            tooltip: 'Fire Safety Alarm (Code Red)',
            onPressed: () => showFireSafetySheet(
              context,
              api: widget.api,
              session: widget.session,
              onAlarmsChanged: (a) => setState(() => _fireAlarms = a),
            ),
            icon: Icon(
              Icons.local_fire_department,
              color: _fireAlarms.isNotEmpty ? AppTheme.danger : null,
            ),
          ),
          IconButton(
            tooltip: 'Change password',
            onPressed: () => showChangePasswordDialog(context, api: widget.api, token: widget.session.token),
            icon: const Icon(Icons.key_outlined),
          ),
          IconButton(tooltip: 'Switch theme', onPressed: AppTheme.toggle, icon: const Icon(Icons.brightness_6_outlined)),
          IconButton(tooltip: 'Refresh', onPressed: _load, icon: const Icon(Icons.refresh)),
          IconButton(tooltip: 'Sign out', onPressed: widget.onSignOut, icon: const Icon(Icons.logout)),
        ],
      ),
      body: SafeArea(
        child: Column(
          children: [
            FireSafetyBanner(
              activeAlarms: _fireAlarms,
              onTap: () => showFireSafetySheet(
                context,
                api: widget.api,
                session: widget.session,
                onAlarmsChanged: (a) => setState(() => _fireAlarms = a),
              ),
            ),
            Expanded(child: pages[_tab]),
          ],
        ),
      ),
      bottomNavigationBar: NavigationBar(
        selectedIndex: _tab,
        onDestinationSelected: (i) => setState(() => _tab = i),
        destinations: const [
          NavigationDestination(icon: Icon(Icons.dashboard_outlined), label: 'Home'),
          NavigationDestination(icon: Icon(Icons.people_outline), label: 'Patients'),
          NavigationDestination(icon: Icon(Icons.biotech_outlined), label: 'Labs'),
          NavigationDestination(icon: Icon(Icons.badge_outlined), label: 'My Space'),
        ],
      ),
    );
  }

  Widget _kpi(String label, String val, IconData icon) => Card(
        margin: EdgeInsets.zero,
        child: Padding(
          padding: const EdgeInsets.all(12),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Icon(icon, color: AppTheme.teal, size: 20),
              const SizedBox(height: 6),
              Text(val, style: const TextStyle(fontSize: 22, fontWeight: FontWeight.w800), maxLines: 1, overflow: TextOverflow.ellipsis),
              const SizedBox(height: 2),
              Text(label, style: const TextStyle(fontSize: 11.5), maxLines: 1, overflow: TextOverflow.ellipsis),
            ],
          ),
        ),
      );
}
