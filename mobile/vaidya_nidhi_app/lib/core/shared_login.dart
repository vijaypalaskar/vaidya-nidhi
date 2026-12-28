import 'package:flutter/material.dart';
import 'api_client.dart';
import 'app_theme.dart';

class SharedLoginScreen extends StatefulWidget {
  const SharedLoginScreen({
    super.key,
    required this.appTitle,
    required this.subtitle,
    required this.defaultUsername,
    required this.api,
    required this.onSignedIn,
    this.demoUsers = const [],
    this.demoAccounts = const [],
  });

  final String appTitle;
  final String subtitle;
  final String defaultUsername;
  final ApiClient api;
  final ValueChanged<Session> onSignedIn;
  final List<String> demoUsers;
  final List<Map<String, String>> demoAccounts;

  @override
  State<SharedLoginScreen> createState() => _SharedLoginScreenState();
}

class _SharedLoginScreenState extends State<SharedLoginScreen> {
  late final _slug = TextEditingController(text: 'endoworld');
  late final _user = TextEditingController(text: widget.defaultUsername);
  final _pass = TextEditingController(text: 'Vaidya@2026');
  bool _busy = false;
  bool _hidePass = true;
  String? _error;

  @override
  void dispose() {
    _slug.dispose();
    _user.dispose();
    _pass.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final session = await widget.api.login(_slug.text.trim(), _user.text.trim(), _pass.text);
      widget.onSignedIn(session);
    } catch (e) {
      setState(() => _error = 'Could not sign in. Please check hospital code, username, or password.');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final isDark = Theme.of(context).brightness == Brightness.dark;
    return Scaffold(
      appBar: AppBar(
        title: Text(widget.appTitle, overflow: TextOverflow.ellipsis),
        actions: [
          IconButton(
            tooltip: 'Switch theme',
            onPressed: AppTheme.toggle,
            icon: Icon(isDark ? Icons.light_mode_outlined : Icons.dark_mode_outlined),
          ),
        ],
      ),
      body: SafeArea(
        child: Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 20),
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 420),
              child: Card(
                child: Padding(
                  padding: const EdgeInsets.all(22),
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Row(
                        children: [
                          Container(
                            width: 44,
                            height: 44,
                            alignment: Alignment.center,
                            decoration: BoxDecoration(
                              gradient: const LinearGradient(
                                colors: [AppTheme.tealBright, AppTheme.accent],
                                begin: Alignment.topLeft,
                                end: Alignment.bottomRight,
                              ),
                              borderRadius: BorderRadius.circular(12),
                            ),
                            child: const Text(
                              'VN',
                              style: TextStyle(color: Colors.white, fontWeight: FontWeight.w800, fontSize: 16),
                            ),
                          ),
                          const SizedBox(width: 12),
                          Expanded(
                            child: Column(
                              crossAxisAlignment: CrossAxisAlignment.start,
                              children: [
                                Text(
                                  widget.appTitle,
                                  style: Theme.of(context).textTheme.titleMedium?.copyWith(fontWeight: FontWeight.w800),
                                ),
                                const SizedBox(height: 2),
                                Text(
                                  widget.subtitle,
                                  style: Theme.of(context).textTheme.bodySmall?.copyWith(
                                        color: Theme.of(context).colorScheme.onSurfaceVariant,
                                      ),
                                ),
                              ],
                            ),
                          ),
                        ],
                      ),
                      const SizedBox(height: 20),
                      TextField(
                        controller: _slug,
                        textInputAction: TextInputAction.next,
                        decoration: const InputDecoration(
                          labelText: 'Hospital Code',
                          prefixIcon: Icon(Icons.local_hospital_outlined, size: 20),
                        ),
                      ),
                      const SizedBox(height: 12),
                      TextField(
                        controller: _user,
                        textInputAction: TextInputAction.next,
                        decoration: const InputDecoration(
                          labelText: 'Username',
                          prefixIcon: Icon(Icons.person_outline, size: 20),
                        ),
                      ),
                      const SizedBox(height: 12),
                      TextField(
                        controller: _pass,
                        obscureText: _hidePass,
                        onSubmitted: (_) => _busy ? null : _submit(),
                        decoration: InputDecoration(
                          labelText: 'Password',
                          prefixIcon: const Icon(Icons.lock_outline, size: 20),
                          suffixIcon: IconButton(
                            tooltip: _hidePass ? 'Show password' : 'Hide password',
                            icon: Icon(_hidePass ? Icons.visibility_outlined : Icons.visibility_off_outlined, size: 20),
                            onPressed: () => setState(() => _hidePass = !_hidePass),
                          ),
                        ),
                      ),
                      if (_error != null) ...[
                        const SizedBox(height: 10),
                        Container(
                          padding: const EdgeInsets.all(10),
                          decoration: BoxDecoration(
                            color: AppTheme.danger.withValues(alpha: 0.10),
                            borderRadius: BorderRadius.circular(8),
                          ),
                          child: Text(_error!, style: const TextStyle(color: AppTheme.danger, fontSize: 12.5)),
                        ),
                      ],
                      const SizedBox(height: 18),
                      FilledButton(
                        onPressed: _busy ? null : _submit,
                        child: _busy
                            ? const SizedBox(
                                width: 18,
                                height: 18,
                                child: CircularProgressIndicator(strokeWidth: 2, color: Colors.white),
                              )
                            : const Text('Sign In'),
                      ),
                      if (widget.demoUsers.isNotEmpty || widget.demoAccounts.isNotEmpty) ...[
                        const SizedBox(height: 16),
                        Text(
                          'Quick switch demo account',
                          style: Theme.of(context).textTheme.labelSmall?.copyWith(
                                color: Theme.of(context).colorScheme.onSurfaceVariant,
                                fontWeight: FontWeight.w700,
                              ),
                        ),
                        const SizedBox(height: 6),
                        Wrap(
                          spacing: 6,
                          runSpacing: 6,
                          children: [
                            for (final u in widget.demoUsers)
                              ActionChip(
                                label: Text(u, style: const TextStyle(fontSize: 11.5)),
                                onPressed: () => setState(() => _user.text = u),
                              ),
                            for (final acc in widget.demoAccounts)
                              ActionChip(
                                label: Text(acc['label'] ?? acc['user'] ?? '', style: const TextStyle(fontSize: 11)),
                                onPressed: () => setState(() {
                                  _slug.text = acc['slug'] ?? 'endoworld';
                                  _user.text = acc['user'] ?? widget.defaultUsername;
                                }),
                              ),
                          ],
                        ),
                      ],
                    ],
                  ),
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
