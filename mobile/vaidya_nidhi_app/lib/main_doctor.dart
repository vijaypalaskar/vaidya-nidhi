import 'package:flutter/material.dart';
import 'core/api_client.dart';
import 'core/app_theme.dart';
import 'core/shared_login.dart';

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
                subtitle: 'Live OPD Queue, Ward Voice Notes, OT Calendar & Payouts',
                defaultUsername: 'dr.deshmukh',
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
  Map<String, dynamic> _summary = {};
  final _noteCtrl = TextEditingController();
  String _soap = '';

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    try {
      final data = await widget.api.get('/api/mobile/doctor/summary', token: widget.session.token);
      if (mounted) setState(() => _summary = Map<String, dynamic>.from(data as Map));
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
    return Scaffold(
      appBar: AppBar(
        title: Text(widget.session.fullName),
        actions: [
          IconButton(onPressed: _load, icon: const Icon(Icons.refresh)),
          IconButton(onPressed: widget.onSignOut, icon: const Icon(Icons.logout)),
        ],
      ),
      body: RefreshIndicator(
        onRefresh: _load,
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            GridView.count(
              crossAxisCount: 2,
              shrinkWrap: true,
              physics: const NeverScrollableScrollPhysics(),
              childAspectRatio: 1.5,
              crossAxisSpacing: 10,
              mainAxisSpacing: 10,
              children: [
                _kpi('OPD Waiting', '${_summary['opd_waiting'] ?? 0}', Icons.queue),
                _kpi('IPD Ward Rounds', '${_summary['ipd_rounds'] ?? 0}', Icons.bed),
                _kpi('Scheduled OT', '${_summary['scheduled_ot'] ?? 0}', Icons.medical_services),
                _kpi('Pending Lab Approvals', '${_summary['pending_approvals'] ?? 0}', Icons.biotech),
              ],
            ),
            const SizedBox(height: 12),
            Card(
              child: ListTile(
                leading: const Icon(Icons.account_balance_wallet, color: AppTheme.teal),
                title: const Text('Revenue / Payout Dashboard'),
                trailing: Text('₹${_summary['payout_inr'] ?? 0}', style: const TextStyle(fontSize: 18, fontWeight: FontWeight.bold)),
              ),
            ),
            const SizedBox(height: 12),
            Card(
              child: Padding(
                padding: const EdgeInsets.all(16),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    const Text('IPD Ward Round Voice Note (MR / HI / EN)', style: TextStyle(fontWeight: FontWeight.bold)),
                    const SizedBox(height: 8),
                    TextField(controller: _noteCtrl, maxLines: 3, decoration: const InputDecoration(hintText: 'Dictate or type ward round note...', border: OutlineInputBorder())),
                    const SizedBox(height: 8),
                    FilledButton.icon(onPressed: _generateSOAP, icon: const Icon(Icons.auto_awesome), label: const Text('Structure SOAP via AI')),
                    if (_soap.isNotEmpty) ...[const SizedBox(height: 8), Text(_soap, style: const TextStyle(fontSize: 12))],
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _kpi(String label, String val, IconData icon) => Card(
        child: Padding(
          padding: const EdgeInsets.all(12),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Icon(icon, color: AppTheme.teal, size: 20),
              const SizedBox(height: 6),
              Text(val, style: const TextStyle(fontSize: 22, fontWeight: FontWeight.bold)),
              Text(label, style: const TextStyle(fontSize: 11)),
            ],
          ),
        ),
      );
}
