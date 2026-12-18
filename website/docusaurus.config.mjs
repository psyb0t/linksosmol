const repository = "https://github.com/psyb0t/linksosmol";
const baseUrl = "/linksosmol/";
const docsDir = "../docs";

export default {
  title: "linksosmol",
  tagline: "Self-hosted short links",
  url: "https://psyb0t.github.io",
  baseUrl,
  trailingSlash: true,
  future: { faster: { rspackBundler: true, swcJsLoader: true } },
  organizationName: "psyb0t",
  projectName: "linksosmol",
  onBrokenLinks: "throw",
  onBrokenAnchors: "throw",
  markdown: { format: "detect", hooks: { onBrokenMarkdownLinks: "throw" } },
  scripts: [{ src: "https://psyb0t.github.io/analytics.js", async: true }],
  presets: [["classic", {
    blog: false,
    sitemap: { ignorePatterns: [baseUrl + "search", baseUrl + "search/"] },
    theme: { customCss: "./src/css/theme.css" },
    docs: {
      path: docsDir,
      routeBasePath: "/",
      sidebarPath: "./sidebars.mjs",
      editUrl: repository + "/edit/main/docs/",
    },
  }]],
  themes: [["@easyops-cn/docusaurus-search-local", {
    docsDir,
    docsRouteBasePath: "/",
    indexBlog: false,
    hashed: true,
  }]],
  themeConfig: {
    navbar: {
      title: "linksosmol",
      items: [
        { type: "doc", docId: "getting-started", label: "Get started", position: "left" },
        { type: "doc", docId: "http-api", label: "HTTP API", position: "left" },
        { href: repository + "/releases", label: "Releases", position: "right" },
        { href: repository, label: "GitHub", position: "right" },
      ],
    },
    colorMode: { defaultMode: "dark" },
  },
};
