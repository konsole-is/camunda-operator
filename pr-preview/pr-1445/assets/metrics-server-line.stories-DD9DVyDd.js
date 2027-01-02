import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./metrics-server-line-7h28jFo5.js";var r,i,a,o,s;function c(){return(c=n((()=>{e(),r={title:`setup/MetricsServerLine`,component:t,args:{state:{found:!0}}},i={name:`Found`},a={name:`Not found`,args:{state:{found:!1}}},o={name:`Check failed`,args:{state:{error:`connect ECONNREFUSED 10.96.0.1:443`}}},s=[`Found`,`NotFound`,`CheckFailed`],i.parameters={...i.parameters,docs:{...i.parameters?.docs,source:{originalSource:`{ name: "Found" }`,...i.parameters?.docs?.source}}},a.parameters={...a.parameters,docs:{...a.parameters?.docs,source:{originalSource:`{
  name: "Not found",
  args: { state: { found: false } },
}`,...a.parameters?.docs?.source}}},o.parameters={...o.parameters,docs:{...o.parameters?.docs,source:{originalSource:`{
  name: "Check failed",
  args: { state: { error: "connect ECONNREFUSED 10.96.0.1:443" } },
}`,...o.parameters?.docs?.source}}}})))()}c();export{o as CheckFailed,i as Found,a as NotFound,s as __namedExportsOrder,r as default};