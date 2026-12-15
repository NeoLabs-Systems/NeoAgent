import 'package:web/web.dart' as web;

const bool platformCanReloadPage = true;

void platformReloadPage() => web.window.location.reload();
