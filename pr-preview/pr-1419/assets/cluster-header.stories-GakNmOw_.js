import{n}from"./rolldown-runtime-BFuRBzZv.js";import{r,t}from"./cluster-header-efLMSUGn.js";var e;function i(){return(i=n((()=>{e=[[`Operate`,`operate`],[`Tasklist`,`tasklist`],[`Admin`,`admin`]]})))()}var a,o,s,c;function l(){return(l=n((()=>{r(),i(),a={title:`cluster/ClusterHeader`,component:t},o={name:`Ready with launch links`,args:{name:`orders`,namespace:`team-a`,ready:{status:`True`,reason:`Healthy`},environment:`Production`,version:`8.9.23`,preset:`medium`,storage:`search`,links:function(n,r){{let r=n.replace(/\/+$/,``);return e.map(([n,t])=>({label:n,href:`${r}/${t}`}))}}(`https://orders.example.com`,void 0)}},s={name:`Not ready without external URL`,args:{name:`payments`,namespace:`team-b`,ready:{status:`False`,reason:`ZeebeNotReady`,message:`1 of 3 Zeebe brokers are ready`},storage:`rdbms`,links:[]}},c=[`ReadyWithLaunchLinks`,`NotReadyWithoutExternalUrl`],o.parameters={...o.parameters,docs:{...o.parameters?.docs,source:{originalSource:`{
  name: "Ready with launch links",
  args: {
    name: "orders",
    namespace: "team-a",
    ready: { status: "True", reason: "Healthy" },
    environment: "Production",
    version: "8.9.23",
    preset: "medium",
    storage: "search",
    links: launchLinks("https://orders.example.com", undefined),
  },
}`,...o.parameters?.docs?.source}}},s.parameters={...s.parameters,docs:{...s.parameters?.docs,source:{originalSource:`{
  name: "Not ready without external URL",
  args: {
    name: "payments",
    namespace: "team-b",
    ready: {
      status: "False",
      reason: "ZeebeNotReady",
      message: "1 of 3 Zeebe brokers are ready",
    },
    storage: "rdbms",
    links: [],
  },
}`,...s.parameters?.docs?.source}}}})))()}l();export{s as NotReadyWithoutExternalUrl,o as ReadyWithLaunchLinks,c as __namedExportsOrder,a as default};