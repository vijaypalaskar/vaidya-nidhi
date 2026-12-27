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
  });

  final String appTitle;
  final String subtitle;
  final String defaultUsername;
  final ApiClient api;
  final ValueChanged<Session> onSignedIn;

  @override
  State<SharedLoginScreen> createState() => _SharedLoginScreenState();
}

class _SharedLoginScreenState extends State<SharedLoginScreen> {
  late final _slug = TextEditingController(text: 'endoworld');
  late final _user = TextEditingController(text: widget.defaultUsername);
  final _pass = TextEditingController(text: 'Vaidya@2026');
  bool _busy = false;
  String? _error;

  Future<void> _submit() async {
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final session = await widget.api.login(_slug.text.trim(), _user.text.trim(), _pass.text);
      widget.onSignedIn(session);
    } catch (e) {
      setState(() => _error = e.toString());
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: Text(widget.appTitle),
        actions: [
          IconButton(
            onPressed: AppTheme.toggle,
            icon: const Icon(Icons.brightness_6_outlined),
          ),
        ],
      ),
      body: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 420),
          child: Padding(
            padding: const EdgeInsets.all(20),
            child: Card(
              child: Padding(
                padding: const EdgeInsets.all(20),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Text(widget.appTitle, style: Theme.of(context).textTheme.headlineSmall?.copyWith(fontWeight: FontWeight.bold)),
                    const SizedBox(height: 4),
                    Text(widget.subtitle, style: Theme.of(context).textTheme.bodySmall),
                    const SizedBox(height: 16),
                    TextField(controller: _slug, decoration: const InputDecoration(labelText: 'Hospital Slug', border: OutlineInputBorder())),
                    const SizedBox(height: 12),
                    TextField(controller: _user, decoration: const InputDecoration(labelText: 'Username', border: OutlineInputBorder())),
                    const SizedBox(height: 12),
                    TextField(controller: _pass, obscureText: true, decoration: const InputDecoration(labelText: 'Password', border: OutlineInputBorder())),
                    if (_error != null) ...[
                      const SizedBox(height: 10),
                      Text(_error!, style: const TextStyle(color: AppTheme.danger, fontSize: 12)),
                    ],
                    const SizedBox(height: 16),
                    FilledButton(
                      onPressed: _busy ? null : _submit,
                      child: _busy ? const SizedBox(width: 18, height: 18, child: CircularProgressIndicator(strokeWidth: 2)) : const Text('Sign In'),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
