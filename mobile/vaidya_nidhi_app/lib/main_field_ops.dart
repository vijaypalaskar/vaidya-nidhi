import 'package:flutter/material.dart';
import 'core/api_client.dart';
import 'core/app_theme.dart';
import 'core/fcm_service.dart';
import 'core/offline_queue.dart';
import 'core/shared_login.dart';

void main() => runApp(const FieldOpsApp());

/// Role-Adaptive RBAC Internal Android App:
/// Dynamically renders Security Guard, Housekeeping, Canteen/Dietary, or Lab Phlebotomist UI.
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
                subtitle: 'Role-Adaptive: guard.ewh | hk.ewh | canteen.ewh | phleb.ewh',
                defaultUsername: 'guard.ewh',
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
  final _queue = OfflineOpsQueue();
  List<dynamic> _events = [];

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
    final roleActions = <Widget>[];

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
    }

    return Scaffold(
      appBar: AppBar(
        title: Text('$role Ops'),
        actions: [
          IconButton(onPressed: _syncOffline, tooltip: 'Sync Offline Queue', icon: const Icon(Icons.cloud_upload_outlined)),
          IconButton(onPressed: _load, icon: const Icon(Icons.refresh)),
          IconButton(onPressed: widget.onSignOut, icon: const Icon(Icons.logout)),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: _load,
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            Card(child: ListTile(leading: const Icon(Icons.person_pin, color: AppTheme.teal), title: Text(widget.session.fullName), subtitle: Text('Adaptive UI Role: $role · ${widget.session.tenantName}'))),
            const SizedBox(height: 8),
            ...roleActions,
            const SizedBox(height: 16),
            const Text('Recent Field Events', style: TextStyle(fontWeight: FontWeight.bold)),
            const SizedBox(height: 6),
            for (final ev in _events)
              Card(child: ListTile(title: Text(ev['category']?.toString() ?? ''), subtitle: Text('${ev['location']} · ${ev['notes']}'), trailing: Text(ev['status']?.toString() ?? ''))),
          ],
        ),
      ),
    );
  }

  Widget _actionTile(String title, IconData icon, VoidCallback onTap) => Card(
        child: ListTile(leading: Icon(icon, color: AppTheme.teal), title: Text(title), trailing: const Icon(Icons.chevron_right), onTap: onTap),
      );
}
