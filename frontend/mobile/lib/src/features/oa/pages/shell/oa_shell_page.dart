import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import 'package:flutter_app/src/core/constants/index.dart' as constants;
import 'package:flutter_app/src/app_router/route_names.dart';
import 'package:flutter_app/generated/l10n.dart';
import 'package:flutter_app/src/features/oa/services/notification_stream_service.dart';

/// OA 移动端 Shell：底部导航四 Tab（工作流 / 通知 / 考勤 / 我的）。
///
/// 当前路由由 [currentRoute] 提供；底部导航根据它高亮对应 Tab，点击切路由。
/// child 由 ShellRoute 注入，是当前 Tab 的页面。
/// 生命周期职责：冷启动启动站内信 SSE 订阅，回前台时重连（后台挂起的
/// 连接由系统回收，恢复后立即续上，收件箱实时性不依赖是否进过通知页）。
class OaShellPage extends StatefulWidget {
  final String currentRoute;
  final Widget child;

  const OaShellPage({
    super.key,
    required this.currentRoute,
    required this.child,
  });

  @override
  State<OaShellPage> createState() => _OaShellPageState();
}

class _OaShellPageState extends State<OaShellPage> with WidgetsBindingObserver {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    NotificationStreamService.instance.start();
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) {
      NotificationStreamService.instance.restart();
    }
  }

  int _currentIndex() {
    switch (widget.currentRoute) {
      case constants.AppRoutePath.oaTaskList:
        return 0;
      case constants.AppRoutePath.oaNotifications:
        return 1;
      case constants.AppRoutePath.oaAttendance:
        return 2;
      case constants.AppRoutePath.oaMe:
        return 3;
      default:
        // 工作流详情子路由（/oa/tasks/detail/:id）属工作流 Tab 的下钻，
        // 高亮工作流 Tab。
        if (widget.currentRoute.startsWith('${constants.AppRoutePath.oaTaskList}/')) {
          return 0;
        }
        return 0;
    }
  }

  void _onTap(BuildContext context, int index) {
    switch (index) {
      case 0:
        GoRouter.of(context).goNamed(RouteNames.oaTaskList);
        break;
      case 1:
        GoRouter.of(context).goNamed(RouteNames.oaNotifications);
        break;
      case 2:
        GoRouter.of(context).goNamed(RouteNames.oaAttendance);
        break;
      case 3:
        GoRouter.of(context).goNamed(RouteNames.oaMe);
        break;
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final loc = S.of(context);

    return Scaffold(
      body: widget.child,
      bottomNavigationBar: NavigationBar(
        selectedIndex: _currentIndex(),
        onDestinationSelected: (i) => _onTap(context, i),
        backgroundColor: theme.colorScheme.surface,
        destinations: [
          NavigationDestination(
            icon: const Icon(Icons.assignment_outlined),
            selectedIcon: const Icon(Icons.assignment),
            label: loc.oaTabWorkflow,
          ),
          NavigationDestination(
            icon: const Icon(Icons.notifications_outlined),
            selectedIcon: const Icon(Icons.notifications),
            label: loc.oaTabNotifications,
          ),
          NavigationDestination(
            icon: const Icon(Icons.location_on_outlined),
            selectedIcon: const Icon(Icons.location_on),
            label: loc.oaTabAttendance,
          ),
          NavigationDestination(
            icon: const Icon(Icons.person_outline),
            selectedIcon: const Icon(Icons.person),
            label: loc.me,
          ),
        ],
      ),
    );
  }
}
