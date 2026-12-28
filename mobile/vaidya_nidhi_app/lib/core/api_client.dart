import 'dart:convert';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:http/http.dart' as http;

class Session {
  const Session({
    required this.tenantId,
    required this.tenantSlug,
    required this.tenantName,
    required this.username,
    required this.fullName,
    required this.role,
    required this.token,
    this.refreshToken = '',
    this.planName = '',
    this.licenseType = 'Subscription',
  });

  final String tenantId;
  final String tenantSlug;
  final String tenantName;
  final String username;
  final String fullName;
  final String role;
  final String token;
  final String refreshToken;
  final String planName;
  final String licenseType;

  String get licenseLabel {
    switch (licenseType) {
      case 'OneTime':
        return 'One-Time + AMC';
      case 'Lease':
        return 'Lease / Rent';
      default:
        return 'SaaS';
    }
  }

  String get licensePillText => planName.isNotEmpty ? '$planName · $licenseLabel' : licenseLabel;

  factory Session.fromJson(Map<String, dynamic> j) => Session(
        tenantId: j['tenant_id']?.toString() ?? '',
        tenantSlug: j['tenant_slug']?.toString() ?? '',
        tenantName: j['tenant_name']?.toString() ?? 'Vaidya Nidhi',
        username: j['username']?.toString() ?? '',
        fullName: j['full_name']?.toString() ?? '',
        role: j['role']?.toString() ?? '',
        token: j['token']?.toString() ?? '',
        refreshToken: j['refresh_token']?.toString() ?? '',
        planName: j['plan_name']?.toString() ?? '',
        licenseType: j['license_type']?.toString() ?? 'Subscription',
      );
}

class ApiClient {
  ApiClient({String? baseUrl})
      : baseUrl = baseUrl ??
            const String.fromEnvironment(
              'API_BASE_URL',
              defaultValue: 'http://10.0.2.2:8091',
            );

  final String baseUrl;
  final _storage = const FlutterSecureStorage();
  final _client = http.Client();

  Future<Session> login(String tenantSlug, String username, String password) async {
    final res = await _client.post(
      Uri.parse('$baseUrl/api/login'),
      headers: {'Content-Type': 'application/json'},
      body: jsonEncode({
        'tenant_slug': tenantSlug,
        'username': username,
        'password': password,
      }),
    );
    if (res.statusCode >= 300) {
      throw Exception('Login failed (${res.statusCode}): ${res.body}');
    }
    final session = Session.fromJson(jsonDecode(res.body) as Map<String, dynamic>);
    await _storage.write(key: 'vn_token', value: session.token);
    await _storage.write(key: 'vn_refresh', value: session.refreshToken);
    return session;
  }

  Future<dynamic> get(String path, {required String token}) async {
    final res = await _client.get(
      Uri.parse('$baseUrl$path'),
      headers: {'Authorization': 'Bearer $token', 'Accept': 'application/json'},
    );
    if (res.statusCode >= 300) {
      throw Exception('GET $path failed (${res.statusCode})');
    }
    return jsonDecode(res.body);
  }

  Future<dynamic> post(String path, Map<String, dynamic> body, {required String token}) async {
    final res = await _client.post(
      Uri.parse('$baseUrl$path'),
      headers: {
        'Authorization': 'Bearer $token',
        'Content-Type': 'application/json',
      },
      body: jsonEncode(body),
    );
    if (res.statusCode >= 300) {
      throw Exception('POST $path failed (${res.statusCode})');
    }
    return res.body.isEmpty ? {} : jsonDecode(res.body);
  }

  Future<dynamic> patch(String path, Map<String, dynamic> body, {required String token}) async {
    final res = await _client.patch(
      Uri.parse('$baseUrl$path'),
      headers: {
        'Authorization': 'Bearer $token',
        'Content-Type': 'application/json',
      },
      body: jsonEncode(body),
    );
    if (res.statusCode >= 300) {
      throw Exception('PATCH $path failed (${res.statusCode})');
    }
    return res.body.isEmpty ? {} : jsonDecode(res.body);
  }

  Future<dynamic> delete(String path, {required String token}) async {
    final res = await _client.delete(
      Uri.parse('$baseUrl$path'),
      headers: {'Authorization': 'Bearer $token'},
    );
    if (res.statusCode >= 300) {
      throw Exception('DELETE $path failed (${res.statusCode})');
    }
    return res.body.isEmpty ? {} : jsonDecode(res.body);
  }

  Future<void> clear() async {
    await _storage.delete(key: 'vn_token');
    await _storage.delete(key: 'vn_refresh');
  }
}
