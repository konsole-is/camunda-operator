import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as i,r}from"./fixtures-yafM6C8a.js";import{n as e,t}from"./release-environments-BSVOT1wM.js";var a,o,s,c;function l(){return(l=n((()=>{i(),e(),a={title:`setup/releases/ReleaseEnvironments`,component:t,args:{release:`camunda-8-9-0`,environments:function(){let{environments:n}=r();return[...n,{...n[1],metadata:{name:`sandbox`},spec:{displayName:`Sandbox`}}]}()}},o={name:`Default, allowed, not allowed`},s={name:`No environment`,args:{environments:[]}},c=[`DefaultAllowedNotAllowed`,`NoEnvironment`],o.parameters={...o.parameters,docs:{...o.parameters?.docs,source:{originalSource:`{
  name: "Default, allowed, not allowed",
}`,...o.parameters?.docs?.source}}},s.parameters={...s.parameters,docs:{...s.parameters?.docs,source:{originalSource:`{
  name: "No environment",
  args: { environments: [] },
}`,...s.parameters?.docs?.source}}}})))()}l();export{o as DefaultAllowedNotAllowed,s as NoEnvironment,c as __namedExportsOrder,a as default};