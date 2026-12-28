import 'package:flutter/material.dart';
import 'package:mobile_scanner/mobile_scanner.dart';
import 'core/api_client.dart';
import 'core/app_theme.dart';
import 'core/change_password_dialog.dart';
import 'core/fcm_service.dart';
import 'core/fire_safety_sheet.dart';
import 'core/my_space_tab.dart';
import 'core/offline_queue.dart';
import 'core/shared_login.dart';

void main() => runApp(const FieldOpsApp());

/// Role-Adaptive RBAC Internal Android App:
/// Dynamically renders Security Guard, Housekeeping, Canteen/Dietary, or Lab Phlebotomist UI,
/// plus Live Camera QR Scanner, Porter Dispatch Tasks, and Staff My Space.
class FieldOpsApp extends StatefulWidget {
  const FieldOpsApp({super.key});

  @override
  State<FieldOpsApp> createState() => _FieldOpsAppState();
}

class _FieldOpsAppState extends State<FieldOpsApp> {
  final _api = ApiClient();
  Session? _session;

  @override
  Widget build(BuildContext context) {
    return ValueListenableBuilder<ThemeMode>(
      valueListenable: AppTheme.mode,
      builder: (_, mode, __) => MaterialApp(
        title: 'Vaidya Nidhi Field Ops',
        debugShowCheckedModeBanner: false,
        theme: AppTheme.light(),
        darkTheme: AppTheme.dark(),
        themeMode: mode,
        home: _session == null
            ? SharedLoginScreen(
                appTitle: 'Vaidya Nidhi — Field Ops',
                subtitle: 'Role-Adaptive Mobile Workspace for On-Floor Staff',
                defaultUsername: 'guard.ewh',
                demoUsers: const ['guard.ewh', 'hk.ewh', 'canteen.ewh', 'phleb.ewh'],
                demoAccounts: const [
                  {'label': 'One-Time Medical', 'slug': 'caremed', 'user': 'caremed.admin'},
                  {'label': 'Lease Pharmacy', 'slug': 'leasemed', 'user': 'leasemed.admin'},
                ],
                api: _api,
                onSignedIn: (s) => setState(() => _session = s),
              )
            : _FieldOpsHome(
                session: _session!,
                api: _api,
                onSignOut: () => setState(() => _session = null),
              ),
      ),
    );
  }
}

class _FieldOpsHome extends StatefulWidget {
  const _FieldOpsHome({required this.session, required this.api, required this.onSignOut});
  final Session session;
  final ApiClient api;
  final VoidCallback onSignOut;

  @override
  State<_FieldOpsHome> createState() => _FieldOpsHomeState();
}

class _FieldOpsHomeState extends State<_FieldOpsHome> {
  int _tab = 0;
  final _queue = OfflineOpsQueue();
  List<dynamic> _events = [];
  List<dynamic> _porters = [];
  List<dynamic> _fireAlarms = [];
  Map<String, dynamic>? _plan;

  @override
  void initState() {
    super.initState();
    _load();
    _syncOffline(silent: true);
    FcmService.initAndRegister(api: widget.api, token: widget.session.token, appFlavor: 'field_ops');
  }

  Future<void> _load() async {
    await _syncOffline(silent: true);
    try {
      final data = await widget.api.get('/api/mobile/field/tasks', token: widget.session.token) as Map<String, dynamic>;
      if (mounted) setState(() => _events = data['events'] as List<dynamic>? ?? []);
    } catch (_) {}
    try {
      final porters = await widget.api.get('/api/ops/porters', token: widget.session.token);
      if (mounted && porters is List) setState(() => _porters = porters);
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

  Future<void> _openQrScanAndLog(String category, String location) async {
    final code = await showModalBottomSheet<String>(
      context: context,
      isScrollControlled: true,
      builder: (ctx) => SizedBox(
        height: 420,
        child: Column(
          children: [
            ListTile(
              title: Text('Scan QR for $category'),
              subtitle: const Text('Point camera at wristband, pass, or room QR'),
              trailing: IconButton(icon: const Icon(Icons.close), onPressed: () => Navigator.pop(ctx)),
            ),
            Expanded(
              child: MobileScanner(
                onDetect: (capture) {
                  final raw = capture.barcodes.firstOrNull?.rawValue;
                  if (raw != null && raw.isNotEmpty) Navigator.pop(ctx, raw);
                },
              ),
            ),
          ],
        ),
      ),
    );
    if (code != null && code.isNotEmpty) {
      await _logEvent(category, location, 'QR scanned: $code');
    }
  }

  Future<void> _updatePorter(dynamic id, String status) async {
    try {
      await widget.api.patch('/api/ops/porters/$id', {'status': status}, token: widget.session.token);
      if (mounted) ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text('Porter task marked $status')));
      _load();
    } catch (_) {}
  }

  Future<void> _logEvent(String category, String location, String notes) async {
    try {
      await widget.api.post(
        '/api/mobile/field/events',
        {'category': category, 'location': location, 'notes': notes},
        token: widget.session.token,
      );
      if (mounted) ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text('Logged: $category')));
      _load();
    } catch (_) {
      await _queue.enqueue(QueuedFieldAction(
        id: DateTime.now().millisecondsSinceEpoch.toString(),
        category: category,
        location: location,
        notes: notes,
        queuedAt: DateTime.now().toIso8601String(),
      ));
      if (mounted) ScaffoldMessenger.of(context).showSnackBar(const SnackBar(content: Text('Saved offline — will sync automatically')));
    }
  }

  Future<void> _triggerSOS() async {
    final confirm = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Trigger Code Violet SOS?'),
        content: const Text('This will immediately alert Hospital Security & Admin teams.'),
        actions: [
          TextButton(onPressed: () => Navigator.pop(ctx, false), child: const Text('Cancel')),
          FilledButton(
            style: FilledButton.styleFrom(backgroundColor: AppTheme.danger),
            onPressed: () => Navigator.pop(ctx, true),
            child: const Text('Send SOS Alert'),
          ),
        ],
      ),
    );
    if (confirm != true) return;
    await widget.api.post('/api/mobile/field/sos', {'location': 'Main Gate / Casualty', 'notes': 'Code Violet triggered'}, token: widget.session.token);
    if (mounted) {
      ScaffoldMessenger.of(context).showSnackBar(const SnackBar(backgroundColor: AppTheme.danger, content: Text('CODE VIOLET SOS dispatched to Security & Admin!')));
    }
    _load();
  }

  Future<void> _syncOffline({bool silent = false}) async {
    final pending = await _queue.list();
    if (pending.isEmpty) {
      if (!silent && mounted) ScaffoldMessenger.of(context).showSnackBar(const SnackBar(content: Text('Offline queue is empty')));
      return;
    }
    var synced = 0;
    for (final a in pending) {
      try {
        await widget.api.post(
          '/api/mobile/field/events',
          {'category': a.category, 'location': a.location, 'notes': a.notes},
          token: widget.session.token,
        );
        synced++;
      } catch (_) {}
    }
    if (synced == pending.length) await _queue.clear();
    if (synced > 0 && mounted) {
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text('Auto-synced $synced / ${pending.length} offline event(s)')));
    } else if (!silent && mounted) {
      ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text('Synced $synced / ${pending.length} offline event(s)')));
    }
    if (!silent) _load();
  }

  @override
  Widget build(BuildContext context) {
    final role = widget.session.role;
    final roleActions = <Widget>[
      FilledButton.tonalIcon(
        onPressed: () => _openQrScanAndLog(
          role == 'Housekeeping'
              ? 'HygieneQR'
              : role == 'CanteenStaff'
                  ? 'MealTrayQR'
                  : role == 'Phlebotomist'
                      ? 'HomeSampleScan'
                      : 'GatePassScan',
          role == 'Security' ? 'Main Gate' : 'Hospital Floor',
        ),
        icon: const Icon(Icons.qr_code_scanner),
        label: const Text('Open Live Camera QR / Barcode Scanner'),
      ),
      const SizedBox(height: 10),
    ];

    if (role == 'Security') {
      roleActions.addAll([
        _actionTile('QR Attendant / Visitor Pass', Icons.badge, () => _logEvent('VisitorPass', 'Main Gate', 'Visitor QR verified')),
        _actionTile('Discharge Clearance Gate-Pass', Icons.qr_code_scanner, () => _logEvent('GatePassScan', 'Exit Gate', 'Clearance verified')),
        _actionTile('Infant & NICU Barcode Match', Icons.child_care, () => _logEvent('NICUMatch', 'NICU Wing', 'Mother-baby barcode matched')),
        _actionTile('Night Patrol QR Checkpoint', Icons.shield_outlined, () => _logEvent('PatrolCheckpoint', 'Floor 2', 'Checkpoint scanned')),
        _actionTile('Ambulance Entry / Exit Log', Icons.local_shipping_outlined, () => _logEvent('AmbulanceLog', 'Emergency Bay', 'Ambulance logged')),
        const SizedBox(height: 8),
        FilledButton.icon(
          style: FilledButton.styleFrom(backgroundColor: AppTheme.danger, foregroundColor: Colors.white),
          onPressed: _triggerSOS,
          icon: const Icon(Icons.warning_amber_rounded),
          label: const Text('TRIGGER CODE VIOLET SOS'),
        ),
      ]);
    } else if (role == 'Housekeeping') {
      roleActions.addAll([
        _actionTile('Mark Discharged Bed Cleaned & Ready', Icons.cleaning_services, () => _logEvent('BedCleaned', 'Ward A', 'Sanitized & ready')),
        _actionTile('ICU / Washroom Hygiene QR Log', Icons.qr_code, () => _logEvent('HygieneQR', 'ICU-1', 'Hygiene checklist completed')),
      ]);
    } else if (role == 'CanteenStaff') {
      roleActions.addAll([
        _actionTile('Confirm Bedside Meal Tray QR', Icons.restaurant, () => _logEvent('MealTrayQR', 'Private 301', 'Diabetic tray delivered')),
      ]);
    } else if (role == 'Phlebotomist') {
      roleActions.addAll([
        _actionTile('Home-Collection Sample Barcode Scan', Icons.biotech, () => _logEvent('HomeSampleScan', 'CIDCO N-5', 'EDTA tube scanned')),
      ]);
    } else {
      roleActions.addAll([
        _actionTile('Shift Check-In Log', Icons.schedule, () => _logEvent('ShiftCheckIn', 'Main Hospital', 'Checked in via Field Ops')),
        _actionTile('Safety / Maintenance Alert', Icons.build_outlined, () => _logEvent('OpsNote', 'Ward Area', 'General field update logged')),
      ]);
    }

    final pages = [
      // Tab 0: Role-adaptive tasks
      RefreshIndicator(
        onRefresh: _load,
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            Container(
              padding: const EdgeInsets.all(16),
              margin: const EdgeInsets.only(bottom: 12),
              decoration: BoxDecoration(
                gradient: const LinearGradient(
                  colors: [AppTheme.slate, AppTheme.teal],
                  begin: Alignment.topLeft,
                  end: Alignment.bottomRight,
                ),
                borderRadius: BorderRadius.circular(16),
              ),
              child: Row(
                children: [
                  CircleAvatar(
                    radius: 22,
                    backgroundColor: Colors.white.withValues(alpha: 0.16),
                    child: const Icon(Icons.person_pin, color: Colors.white),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(widget.session.fullName, style: const TextStyle(color: Colors.white, fontSize: 16, fontWeight: FontWeight.w700)),
                        const SizedBox(height: 2),
                        Text('$role · ${widget.session.tenantName}', style: const TextStyle(color: Colors.white70, fontSize: 12.5)),
                        if (_plan != null) ...[
                          const SizedBox(height: 6),
                          Container(
                            padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
                            decoration: BoxDecoration(
                              color: Colors.white.withValues(alpha: 0.18),
                              borderRadius: BorderRadius.circular(999),
                            ),
                            child: Text(
                              '${_plan!['plan_name'] ?? ''} · ${_plan!['license_type'] == 'OneTime' ? 'One-Time + AMC' : _plan!['license_type'] == 'Lease' ? 'Lease' : 'SaaS'}',
                              style: const TextStyle(color: Colors.white, fontSize: 10.5, fontWeight: FontWeight.w700),
                            ),
                          ),
                        ],
                      ],
                    ),
                  ),
                ],
              ),
            ),
            ...roleActions,
            _actionTile(
              'Fire Safety Alarm (Code Red)',
              Icons.local_fire_department,
              () => showFireSafetySheet(
                context,
                api: widget.api,
                session: widget.session,
                onAlarmsChanged: (a) => setState(() => _fireAlarms = a),
              ),
            ),
            const SizedBox(height: 16),
            const Text('Recent Field Events', style: TextStyle(fontWeight: FontWeight.bold, fontSize: 14)),
            const SizedBox(height: 6),
            if (_events.isEmpty)
              const Card(
                child: Padding(
                  padding: EdgeInsets.all(16),
                  child: Text('No recent field events yet. Tap any quick action above to log an update.'),
                ),
              ),
            for (final ev in _events)
              Card(child: ListTile(title: Text(ev['category']?.toString() ?? ''), subtitle: Text('${ev['location']} · ${ev['notes']}'), trailing: Text(ev['status']?.toString() ?? ''))),
          ],
        ),
      ),
      // Tab 1: Porter Dispatch Queue
      RefreshIndicator(
        onRefresh: _load,
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            const Text('Porter & Wheelchair Dispatch', style: TextStyle(fontWeight: FontWeight.bold, fontSize: 15)),
            const SizedBox(height: 8),
            if (_porters.isEmpty)
              const Card(child: Padding(padding: EdgeInsets.all(16), child: Text('No active porter requests right now.'))),
            for (final pt in _porters)
              Card(
                child: ListTile(
                  leading: const Icon(Icons.accessible_forward, color: AppTheme.teal),
                  title: Text('${pt['patient_name'] ?? 'Patient'} (${pt['transport_mode'] ?? 'Wheelchair'})'),
                  subtitle: Text('${pt['from_location'] ?? ''} → ${pt['to_location'] ?? ''} · ${pt['status'] ?? ''}'),
                  trailing: pt['status'] == 'Completed'
                      ? const Icon(Icons.check_circle, color: Colors.green)
                      : FilledButton(
                          onPressed: () => _updatePorter(pt['id'], 'Completed'),
                          child: const Text('Done'),
                        ),
                ),
              ),
          ],
        ),
      ),
      // Tab 2: My Space
      MySpaceTab(session: widget.session, api: widget.api),
    ];

    return Scaffold(
      appBar: AppBar(
        title: Text('$role Ops', overflow: TextOverflow.ellipsis),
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
          IconButton(onPressed: AppTheme.toggle, tooltip: 'Switch theme', icon: const Icon(Icons.brightness_6_outlined)),
          IconButton(onPressed: _syncOffline, tooltip: 'Sync Offline Queue', icon: const Icon(Icons.cloud_upload_outlined)),
          IconButton(onPressed: _load, tooltip: 'Refresh', icon: const Icon(Icons.refresh)),
          IconButton(onPressed: widget.onSignOut, tooltip: 'Sign out', icon: const Icon(Icons.logout)),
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
          NavigationDestination(icon: Icon(Icons.task_alt_outlined), label: 'Tasks'),
          NavigationDestination(icon: Icon(Icons.accessible_forward_outlined), label: 'Porters'),
          NavigationDestination(icon: Icon(Icons.badge_outlined), label: 'My Space'),
        ],
      ),
    );
  }

  Widget _actionTile(String title, IconData icon, VoidCallback onTap) => Card(
        child: ListTile(leading: Icon(icon, color: AppTheme.teal), title: Text(title), trailing: const Icon(Icons.chevron_right), onTap: onTap),
      );
}
