import 'package:flutter/material.dart';
import 'api_client.dart';

/// Shared Change Password modal dialog wired to POST /api/auth/change-password.
Future<void> showChangePasswordDialog(
  BuildContext context, {
  required ApiClient api,
  required String token,
}) async {
  final currentCtrl = TextEditingController();
  final newCtrl = TextEditingController();
  String? error;
  bool busy = false;

  await showDialog<void>(
    context: context,
    builder: (ctx) => StatefulBuilder(
      builder: (ctx, setState) => AlertDialog(
        title: const Text('Change Password'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            TextField(
              controller: currentCtrl,
              obscureText: true,
              decoration: const InputDecoration(labelText: 'Current Password'),
            ),
            const SizedBox(height: 12),
            TextField(
              controller: newCtrl,
              obscureText: true,
              decoration: const InputDecoration(labelText: 'New Password (min 8 chars)'),
            ),
            if (error != null) ...[
              const SizedBox(height: 10),
              Text(error!, style: TextStyle(color: Theme.of(ctx).colorScheme.error, fontSize: 12)),
            ],
          ],
        ),
        actions: [
          TextButton(onPressed: busy ? null : () => Navigator.pop(ctx), child: const Text('Cancel')),
          FilledButton(
            onPressed: busy
                ? null
                : () async {
                    if (newCtrl.text.length < 8) {
                      setState(() => error = 'New password must be at least 8 characters.');
                      return;
                    }
                    setState(() {
                      busy = true;
                      error = null;
                    });
                    try {
                      await api.post(
                        '/api/auth/change-password',
                        {'current_password': currentCtrl.text, 'new_password': newCtrl.text},
                        token: token,
                      );
                      if (ctx.mounted) Navigator.pop(ctx);
                      if (context.mounted) {
                        ScaffoldMessenger.of(context).showSnackBar(
                          const SnackBar(content: Text('Password updated successfully')),
                        );
                      }
                    } catch (_) {
                      setState(() {
                        busy = false;
                        error = 'Current password is incorrect or update failed.';
                      });
                    }
                  },
            child: busy
                ? const SizedBox(width: 16, height: 16, child: CircularProgressIndicator(strokeWidth: 2, color: Colors.white))
                : const Text('Update'),
          ),
        ],
      ),
    ),
  );
  currentCtrl.dispose();
  newCtrl.dispose();
}
