import 'package:intl/intl.dart' show DateFormat;
import 'package:material_ui/material_ui.dart';

import '../../src/l10n/app_language.dart';

/// How often a schedule repeats, where it has a name; anything else is a cron
/// expression.
enum TaskRepeat {
  every15Minutes,
  every30Minutes,
  hourly,
  daily,
  weekdays,
  weekly,
  monthly,
  custom;

  String get label => switch (this) {
    every15Minutes => appStrings.every15Minutes,
    every30Minutes => appStrings.every30Minutes,
    hourly => appStrings.hourly,
    daily => appStrings.daily,
    weekdays => appStrings.weekdays,
    weekly => appStrings.weekly,
    monthly => appStrings.monthly,
    custom => appStrings.customCron,
  };

  /// Whether it runs at a time of day.
  bool get hasTime => switch (this) {
    daily || weekdays || weekly || monthly => true,
    _ => false,
  };
}

/// A schedule trigger as the editor shows it: recurring, or once at a time.
class TaskSchedule {
  TaskSchedule({
    this.once = false,
    this.repeat = TaskRepeat.daily,
    this.time = const TimeOfDay(hour: 9, minute: 0),
    Set<int> days = const <int>{1},
    this.monthDay = 1,
    this.cron = '',
    this.runAt,
    this.finishOnTime = false,
  }) : days = Set<int>.of(days);

  factory TaskSchedule.fromConfig(Map<String, dynamic> config) {
    final runAt = config['runAt']?.toString().trim() ?? '';
    if (runAt.isNotEmpty) {
      return TaskSchedule(once: true, runAt: DateTime.tryParse(runAt)?.toLocal());
    }
    final cron = config['cronExpression']?.toString().trim() ?? '';
    if (cron.isEmpty) return TaskSchedule();
    return (_parse(cron) ??
          TaskSchedule(repeat: TaskRepeat.custom, cron: cron))
      ..finishOnTime = config['finishOnTime'] == true;
  }

  bool once;
  TaskRepeat repeat;
  TimeOfDay time;

  /// Weekdays from 1, Monday, to 7.
  Set<int> days;
  int monthDay;

  /// The expression of a [TaskRepeat.custom] schedule.
  String cron;

  /// When a run that happens once is due, in local time.
  DateTime? runAt;

  /// Whether the run starts its average duration early so that it finishes at
  /// the configured time instead of starting then.
  bool finishOnTime;

  String get cronExpression {
    final at = '${time.minute} ${time.hour}';
    return switch (repeat) {
      TaskRepeat.every15Minutes => '*/15 * * * *',
      TaskRepeat.every30Minutes => '*/30 * * * *',
      TaskRepeat.hourly => '0 * * * *',
      TaskRepeat.daily => '$at * * *',
      TaskRepeat.weekdays => '$at * * 1-5',
      TaskRepeat.weekly => '$at * * ${(days.toList()..sort()).join(',')}',
      TaskRepeat.monthly => '$at $monthDay * *',
      TaskRepeat.custom => cron.trim(),
    };
  }

  /// What is missing, or null when it can be saved.
  String? get problem {
    if (once) {
      return runAt == null ? appStrings.pleaseEnterWhenTheTaskShould : null;
    }
    return cronExpression.split(RegExp(r'\s+')).length == 5
        ? null
        : appStrings.customCronMustHave5Fields;
  }

  Map<String, dynamic> toConfig() => once
      ? <String, dynamic>{
          'mode': 'one_time',
          'runAt': runAt?.toUtc().toIso8601String(),
        }
      : <String, dynamic>{
          'mode': 'recurring',
          'cronExpression': cronExpression,
          'finishOnTime': finishOnTime,
        };

  /// The schedule in a few words, such as "Daily at 09:00".
  String get summary {
    if (once) {
      final at = runAt;
      return at == null
          ? appStrings.once
          : appStrings.arg1AtArg2(taskDate(at), taskTime(TimeOfDay.fromDateTime(at)));
    }
    final at = taskTime(time);
    return switch (repeat) {
      TaskRepeat.custom => '${repeat.label} ($cronExpression)',
      TaskRepeat.weekly => appStrings.arg1AtArg2(taskDays(days), at),
      TaskRepeat.monthly => appStrings.arg1OnDayArg2AtArg3(
        repeat.label,
        monthDay,
        at,
      ),
      _ when repeat.hasTime => appStrings.arg1AtArg2(repeat.label, at),
      _ => repeat.label,
    };
  }

  static TaskSchedule? _parse(String cron) {
    final fields = cron.split(RegExp(r'\s+'));
    if (fields.length != 5) return null;
    final [minute, hour, monthDay, month, weekday] = fields;
    switch (fields.join(' ')) {
      case '*/15 * * * *':
        return TaskSchedule(repeat: TaskRepeat.every15Minutes);
      case '*/30 * * * *':
        return TaskSchedule(repeat: TaskRepeat.every30Minutes);
      case '0 * * * *':
        return TaskSchedule(repeat: TaskRepeat.hourly);
    }
    final minutes = _number(minute, 0, 59);
    final hours = _number(hour, 0, 23);
    if (minutes == null || hours == null || month != '*') return null;
    final time = TimeOfDay(hour: hours, minute: minutes);
    if (monthDay != '*') {
      final day = _number(monthDay, 1, 31);
      if (day == null || weekday != '*') return null;
      return TaskSchedule(
        repeat: TaskRepeat.monthly,
        time: time,
        monthDay: day,
      );
    }
    if (weekday == '*') return TaskSchedule(time: time);
    if (weekday == '1-5') {
      return TaskSchedule(repeat: TaskRepeat.weekdays, time: time);
    }
    final days = _days(weekday);
    if (days == null) return null;
    return TaskSchedule(repeat: TaskRepeat.weekly, time: time, days: days);
  }

  static int? _number(String text, int min, int max) {
    final value = int.tryParse(text);
    return value == null || value < min || value > max ? null : value;
  }

  static Set<int>? _days(String text) {
    final days = <int>{};
    for (final part in text.split(',')) {
      final ends = part.split('-').map((end) => _number(end, 0, 7)).toList();
      if (ends.contains(null) || ends.length > 2) return null;
      // Cron counts Sunday as 0 or 7.
      final first = ends.first == 0 && ends.length == 1 ? 7 : ends.first!;
      final last = ends.length == 1 ? first : ends.last!;
      if (first == 0 || first > last) return null;
      for (var day = first; day <= last; day += 1) {
        days.add(day);
      }
    }
    return days;
  }
}

String taskTime(TimeOfDay time) =>
    '${time.hour.toString().padLeft(2, '0')}:'
    '${time.minute.toString().padLeft(2, '0')}';

/// A date in the app language.
String taskDate(DateTime date) =>
    _inAppLanguage(DateFormat.yMMMd, date);

/// A date and time in the app language.
String taskMoment(DateTime value) {
  final at = value.toLocal();
  return '${taskDate(at)}, ${taskTime(TimeOfDay.fromDateTime(at))}';
}

/// The short name of a weekday from 1, Monday, to 7.
String taskDay(int day) =>
    // 1 January 2024 was a Monday.
    _inAppLanguage(DateFormat.E, DateTime(2024, 1, day));

/// Weekdays in a few words: "Mon – Fri" where they follow each other.
String taskDays(Iterable<int> days) {
  final sorted = days.toSet().toList()..sort();
  if (sorted.length > 2 && sorted.last - sorted.first == sorted.length - 1) {
    return '${taskDay(sorted.first)} – ${taskDay(sorted.last)}';
  }
  return sorted.map(taskDay).join(', ');
}

String _inAppLanguage(DateFormat Function(String) format, DateTime date) {
  final language = currentAppLanguage.code;
  return format(_hasDates(language) ? language : 'en_US').format(date);
}

/// The names of days and months come with the app's localizations, which do
/// not have every language and are not loaded without a localized app.
bool _hasDates(String language) {
  try {
    return DateFormat.localeExists(language);
  } on Exception {
    return false;
  }
}
