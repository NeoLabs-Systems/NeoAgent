/** @type {import('@docusaurus/plugin-content-docs').SidebarsConfig} */
const sidebars = {
  docsSidebar: [
    'index',
    {
      type: 'category',
      label: '🧭 User Guide',
      collapsed: false,
      items: [
        'getting-started',
        'docker',
        'models',
        'agents-and-users',
        'mascot',
        'automation',
        'memory',
        'integrations',
        'custom-integrations',
        'canvas',
        'library',
        'shared-messaging',
        'devices',
        'health',
        'skills',
        'security-boundaries',
        'operations',
        'migration',
        'configuration',
        'why-neoagent',
        'hardware',
      ],
    },
    {
      type: 'category',
      label: '🛠️ Developer Guide',
      collapsed: false,
      items: [
        'architecture',
        'agent-run-lifecycle',
        'memory-architecture',
        'runtime-and-tools',
        'automation-architecture',
        'integrations-architecture',
        'clients-and-devices',
        'persistence',
        'development',
      ],
    },
  ],
};

module.exports = sidebars;
