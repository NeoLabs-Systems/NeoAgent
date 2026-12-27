import 'package:neoagent_flutter/features/tasks/task_blocks.dart';

/// Blocks as the server lists them.
TaskBlocks taskBlocks() => TaskBlocks.fromJson(const <String, dynamic>{
  'triggers': <Map<String, dynamic>>[
    <String, dynamic>{
      'key': 'schedule',
      'type': 'schedule',
      'section': 'Time',
      'label': 'Schedule',
      'description': 'At fixed times.',
      'icon': 'schedule',
      'available': true,
    },
    <String, dynamic>{
      'key': 'mail',
      'type': 'mail',
      'section': 'Email',
      'label': 'New email',
      'description': 'Runs when an email arrives.',
      'icon': 'mail',
      'providerKey': 'google',
      'accounts': <Map<String, dynamic>>[
        <String, dynamic>{'id': 3, 'label': 'ann'},
      ],
      'available': true,
      'fields': <Map<String, dynamic>>[
        <String, dynamic>{'key': 'query', 'label': 'Filter', 'kind': 'text'},
      ],
      'event': <Map<String, dynamic>>[
        <String, dynamic>{'path': 'subject', 'label': 'Subject', 'kind': 'text'},
      ],
    },
    <String, dynamic>{
      'key': 'temperature',
      'type': 'temperature',
      'section': 'Home',
      'label': 'Temperature changes',
      'description': 'Runs when it gets warmer or colder.',
      'icon': 'an_icon_of_tomorrow',
      'available': true,
      'fields': <Map<String, dynamic>>[
        <String, dynamic>{
          'key': 'above',
          'label': 'Above',
          'kind': 'number',
          'required': true,
        },
        <String, dynamic>{
          'key': 'edge',
          'label': 'Only at the change',
          'kind': 'toggle',
          'triggerOnly': true,
        },
      ],
      'event': <Map<String, dynamic>>[
        <String, dynamic>{'path': 'degrees', 'label': 'Degrees', 'kind': 'number'},
      ],
      'state': <String, dynamic>{
        'label': 'Temperature',
        'description': 'How warm it is.',
      },
    },
    <String, dynamic>{
      'key': 'files',
      'type': 'files',
      'section': 'Files',
      'label': 'New file',
      'description': 'Runs when a file is added.',
      'icon': 'folder_shared',
      'providerKey': 'drive',
      'available': false,
    },
  ],
  'conditions': <Map<String, dynamic>>[
    <String, dynamic>{
      'kind': 'time',
      'label': 'Time window',
      'description': 'Only at certain times.',
      'icon': 'schedule',
    },
    <String, dynamic>{
      'kind': 'state',
      'label': 'Current state',
      'description': 'How things are.',
      'icon': 'sensors',
    },
    <String, dynamic>{
      'kind': 'event',
      'label': 'Content of the event',
      'description': 'What the trigger brings.',
      'icon': 'rule',
    },
    <String, dynamic>{
      'kind': 'ai',
      'label': 'In your own words',
      'description': 'The AI decides.',
      'icon': 'psychology_alt',
    },
  ],
});
