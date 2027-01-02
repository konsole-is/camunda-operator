import{n}from"./rolldown-runtime-BFuRBzZv.js";import{i,l}from"./fixtures-DhLR75Ep.js";import{i as a,n as o,r,t}from"./catalog-panel-Dga-M6AH.js";var s,c,e,u,d,f;function p(){return(p=n((()=>{r(),o(),i(),s=l().sections,c={title:`setup/plugins/CatalogPanel`,component:t,args:{charts:a.charts,sections:s}},e={name:`Three charts`},u={name:`The catalog cannot be read`,args:{error:`reading catalog /app/catalog/official-plugins.json: ENOENT: no such file or directory`}},d={name:`Which charts are installed is not known`,args:{installedUnknown:!0}},f=[`ThreeCharts`,`CatalogNotRead`,`InstalledNotKnown`],e.parameters={...e.parameters,docs:{...e.parameters?.docs,source:{originalSource:`{ name: "Three charts" }`,...e.parameters?.docs?.source}}},u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{
  name: "The catalog cannot be read",
  args: {
    error:
      "reading catalog /app/catalog/official-plugins.json: ENOENT: no such file or directory",
  },
}`,...u.parameters?.docs?.source}}},d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{
  name: "Which charts are installed is not known",
  args: { installedUnknown: true },
}`,...d.parameters?.docs?.source}}}})))()}p();export{u as CatalogNotRead,d as InstalledNotKnown,e as ThreeCharts,f as __namedExportsOrder,c as default};