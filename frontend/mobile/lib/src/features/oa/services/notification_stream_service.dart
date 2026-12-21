import 'dart:async';
import 'dart:convert';

import 'package:dio/dio.dart';
import 'package:get_it/get_it.dart';

import 'package:flutter_app/generated/config.dart';
import 'package:flutter_app/src/core/repositories/user_auth_cache.dart';

/// 站内信 SSE 实时订阅（app 边端 ：6781 /events）。
///
/// 协议与 admin 网页端一致：`?stream=<访问令牌>` + `Authorization: Bearer`，
/// 事件名 `notification`，载荷为 InternalMessageRecipient JSON。
/// 断线指数退避重连（2s 起步、30s 封顶）；令牌失效（401/403）后停止重连，
/// 等待调用方在重新登录后调 [restart]。
class NotificationStreamService {
  NotificationStreamService._();

  static final NotificationStreamService instance = NotificationStreamService._();

  final UserAuthCache _authCache = GetIt.instance<UserAuthCache>();
  final Dio _dio = Dio(BaseOptions(
    connectTimeout: const Duration(seconds: 5),
    receiveTimeout: null, // SSE 长连接不设接收超时
  ));

  final StreamController<String> _notifications = StreamController<String>.broadcast();

  /// 收到站内信通知事件（data 为 InternalMessageRecipient JSON）。
  Stream<String> get onNotification => _notifications.stream;

  bool _running = false;
  int _backoffSeconds = 2;
  StreamSubscription<List<int>>? _subscription;

  /// 启动订阅（重复调用幂等）。无令牌时不连接，登录后由 [restart] 触发。
  void start() {
    if (_running) return;
    _running = true;
    _connect();
  }

  /// 令牌变更（登录/刷新）后重启订阅。
  void restart() {
    stop();
    start();
  }

  void stop() {
    _running = false;
    _subscription?.cancel();
    _subscription = null;
  }

  Future<void> _connect() async {
    final token = _authCache.accessToken;
    if (!_running || token == null || token.isEmpty) {
      _running = false;
      return;
    }
    try {
      final response = await _dio.get<ResponseBody>(
        Environments.sseUrl,
        queryParameters: {'stream': token},
        options: Options(
          responseType: ResponseType.stream,
          headers: {'Authorization': 'Bearer $token'},
          // 关闭内容类型解析，SSE 流原样透传
          validateStatus: (code) => code != null && code < 500,
        ),
      );
      if (response.statusCode != 200) {
        throw DioException.connectionError(
          requestOptions: response.requestOptions,
          reason: 'sse status ${response.statusCode}',
        );
      }
      _backoffSeconds = 2; // 连接成功后重置退避
      _subscription = response.data!.stream
          .cast<List<int>>()
          .transform(utf8.decoder)
          .transform(const LineDelimiterSplitter())
          .listen(_onChunk, onDone: _onDisconnected, onError: (_) => _onDisconnected());
    } catch (_) {
      _onDisconnected();
    }
  }

  void _onChunk(String chunk) {
    var event = '';
    final dataLines = <String>[];
    for (final line in const LineSplitter().convert(chunk)) {
      if (line.startsWith('event:')) {
        event = line.substring(6).trim();
      } else if (line.startsWith('data:')) {
        dataLines.add(line.substring(5).trim());
      }
    }
    if (event == 'notification' && dataLines.isNotEmpty) {
      _notifications.add(dataLines.join('\n'));
    }
  }

  void _onDisconnected() {
    _subscription?.cancel();
    _subscription = null;
    if (!_running) return;
    // 指数退避重连
    Future.delayed(Duration(seconds: _backoffSeconds), () {
      if (_running) _connect();
    });
    _backoffSeconds = (_backoffSeconds * 2).clamp(2, 30);
  }
}

/// SSE 事件以空行分隔；流式 UTF-8 解码后按空行切块。
class LineDelimiterSplitter extends StreamTransformerBase<String, String> {
  const LineDelimiterSplitter();

  @override
  Stream<String> bind(Stream<String> stream) async* {
    var buffer = '';
    await for (final chunk in stream) {
      buffer += chunk;
      while (buffer.contains('\n\n')) {
        final idx = buffer.indexOf('\n\n');
        yield buffer.substring(0, idx);
        buffer = buffer.substring(idx + 2);
      }
    }
    if (buffer.isNotEmpty) {
      yield buffer;
    }
  }
}
