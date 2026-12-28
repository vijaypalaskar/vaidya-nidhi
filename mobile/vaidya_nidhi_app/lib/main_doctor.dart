import 'package:flutter/material.dart';
import 'core/api_client.dart';
import 'core/app_theme.dart';
import 'core/fcm_service.dart';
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
  final _voice = VoiceNoteService();
  bool _listening = false;
  String _voiceLocale = 'mr_IN';
  Map<String, dynamic> _summary = {};
  List<dynamic> _pendingLabs = [];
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
        setState(() => _pendingLabs = labs.where((l) => l['status'] != 'Approved').take(5).toList());
      }
    } catch (_) {}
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
    return Scaffold(
      appBar: AppBar(
        title: Text(widget.session.fullName, overflow: TextOverflow.ellipsis),
        actions: [
          IconButton(tooltip: 'Switch theme', onPressed: AppTheme.toggle, icon: const Icon(Icons.brightness_6_outlined)),
          IconButton(tooltip: 'Refresh', onPressed: _load, icon: const Icon(Icons.refresh)),
          IconButton(tooltip: 'Sign out', onPressed: widget.onSignOut, icon: const Icon(Icons.logout)),
        ],
      ),
      body: SafeArea(
        child: RefreshIndicator(
          onRefresh: _load,
          child: ListView(
            padding: const EdgeInsets.all(16),
            children: [
              LayoutBuilder(
                builder: (context, constraints) {
                  final cols = constraints.maxWidth >= 600 ? 4 : 2;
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
                    itemBuilder: (_, i) {
                      final items = [
                        ('OPD Waiting', '${_summary['opd_waiting'] ?? 0}', Icons.queue),
                        ('IPD Ward Rounds', '${_summary['ipd_rounds'] ?? 0}', Icons.bed),
                        ('Scheduled OT', '${_summary['scheduled_ot'] ?? 0}', Icons.medical_services),
                        ('Lab Approvals', '${_summary['pending_approvals'] ?? 0}', Icons.biotech),
                      ];
                      return _kpi(items[i].$1, items[i].$2, items[i].$3);
                    },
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
            const SizedBox(height: 12),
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
                    TextField(controller: _noteCtrl, maxLines: 3, decoration: const InputDecoration(hintText: 'Dictate or type ward round note...', border: OutlineInputBorder())),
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
            if (_pendingLabs.isNotEmpty) ...[
              const SizedBox(height: 12),
              const Text('Remote Lab / Radiology Approvals', style: TextStyle(fontWeight: FontWeight.bold)),
              const SizedBox(height: 6),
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
              ],
            ),
        ),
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
