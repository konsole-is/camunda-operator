import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./fixtures-BhCn7LH2.js";import{o,t as i}from"./tabs-CjEWP6Ze.js";import{n as a,r,t as s}from"./connection-list-Bh0lTHoD.js";var c,l,u,d,f,p,m,h;function g(){return(g=n((()=>{r(),e(),o(),c=n=>Object.fromEntries(i.map(e=>[e.value,a(n,e.kind)])),l={title:`setup/connections/ConnectionList`,component:s,args:{tab:`object-storage`,rows:c(t()),errors:[],onTab:()=>{}}},u={name:`Object storage with every writer`},d={name:`Search engine with an owner`,args:{tab:`search`}},f={name:`Management Identity written by a plane`,args:{tab:`management-identity`}},p={name:`An empty tab`,args:{tab:`databases`,rows:c({...t(),databaseConfigs:[]})}},m={name:`A read error`,args:{errors:[{kind:`PluginRequest`,message:`pluginrequests.plugins.camunda.io is forbidden: User "system:serviceaccount:camunda-system:fleet-manager" cannot list resource "pluginrequests"`}]}},h=[`ObjectStorageWithEveryWriter`,`SearchEngineWithAnOwner`,`ManagementIdentityWrittenByAPlane`,`AnEmptyTab`,`AReadError`],u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{
  name: "Object storage with every writer",
}`,...u.parameters?.docs?.source}}},d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{
  name: "Search engine with an owner",
  args: { tab: "search" },
}`,...d.parameters?.docs?.source}}},f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "Management Identity written by a plane",
  args: { tab: "management-identity" },
}`,...f.parameters?.docs?.source}}},p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{
  name: "An empty tab",
  args: {
    tab: "databases",
    rows: rowsOf({ ...connectionFixtures(), databaseConfigs: [] }),
  },
}`,...p.parameters?.docs?.source}}},m.parameters={...m.parameters,docs:{...m.parameters?.docs,source:{originalSource:`{
  name: "A read error",
  args: {
    errors: [
      {
        kind: "PluginRequest",
        message:
          'pluginrequests.plugins.camunda.io is forbidden: User "system:serviceaccount:camunda-system:fleet-manager" cannot list resource "pluginrequests"',
      },
    ],
  },
}`,...m.parameters?.docs?.source}}}})))()}g();export{m as AReadError,p as AnEmptyTab,f as ManagementIdentityWrittenByAPlane,u as ObjectStorageWithEveryWriter,d as SearchEngineWithAnOwner,h as __namedExportsOrder,l as default};