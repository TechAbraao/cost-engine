/** @type {import('@docusaurus/types').Config} */
const config = {
  title: 'Cost Engine',
  tagline: 'Estimativa de custos de recursos AWS',
  favicon: 'img/favicon.ico',
  url: 'https://techabraao.github.io',
  baseUrl: '/aws-cost-simulator/',
  organizationName: 'TechAbraao',
  projectName: 'aws-cost-simulator',
  onBrokenLinks: 'throw',
  onBrokenMarkdownLinks: 'warn',
  i18n: {
    defaultLocale: 'pt-BR',
    locales: ['pt-BR'],
  },
  presets: [
    [
      'classic',
      {
        docs: {
          sidebarPath: './sidebars.js',
        },
        blog: false,
        theme: {
          customCss: './src/css/custom.css',
        },
      },
    ],
  ],
  themeConfig: {
    navbar: {
      title: 'Cost Engine',
      items: [
        {
          type: 'docSidebar',
          sidebarId: 'tutorialSidebar',
          position: 'left',
          label: 'Documentação',
        },
        {
          href: 'https://github.com/TechAbraao/aws-cost-simulator',
          label: 'GitHub',
          position: 'right',
        },
      ],
    },
    footer: {
      style: 'dark',
      copyright: `Copyright © ${new Date().getFullYear()} Cost Engine.`,
    },
  },
};

module.exports = config;
