import 'package:speech_to_text/speech_to_text.dart';

/// Multilingual speech-to-text helper (Marathi mr_IN, Hindi hi_IN, English en_IN).
class VoiceNoteService {
  final SpeechToText _stt = SpeechToText();
  bool _ready = false;

  Future<bool> init() async {
    _ready = await _stt.initialize();
    return _ready;
  }

  Future<void> listen({
    required String localeId,
    required void Function(String text) onResult,
  }) async {
    if (!_ready) {
      final ok = await init();
      if (!ok) return;
    }
    await _stt.listen(
      listenOptions: SpeechListenOptions(localeId: localeId),
      onResult: (res) => onResult(res.recognizedWords),
    );
  }

  Future<void> stop() => _stt.stop();
}
