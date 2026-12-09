import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./jsx-runtime-CndCZlyt.js";import{i,n as a,r as o,t as s}from"./namespaced-secret-ref-picker-_24hvsAw.js";var c,l,u,d,f,p,m,h;function g(){return(g=e((()=>{n(),c=r(),o(),t(),{fn:l}=__STORYBOOK_MODULE_TEST__,u=i({"camunda-system":[{name:`oidc-credentials`,keys:[`client-secret`,`client-id`]},{name:`smtp`,keys:[`token`]}],"team-a":[{name:`orders-oidc`,keys:[`secret`]}]}),d={title:`fleet/NamespacedSecretRefPicker`,component:s,args:{label:`Client secret`,namespaces:[`camunda-system`,`team-a`],onChange:l()},decorators:[e=>(0,c.jsx)(a.Provider,{value:u,children:(0,c.jsx)(`div`,{className:`max-w-2xl`,children:(0,c.jsx)(e,{})})})],render:e=>(0,c.jsx)(s,{...e},JSON.stringify(e.value))},f={name:`Picked`,args:{value:{namespace:`camunda-system`,name:`oidc-credentials`,key:`client-secret`}}},p={name:`Missing Secret`,args:{label:`License key`,value:{namespace:`camunda-system`,name:`camunda-license`,key:`license-key`}}},m={name:`Nothing picked`},h=[`Picked`,`MissingSecret`,`NothingPicked`],f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "Picked",
  args: {
    value: {
      namespace: "camunda-system",
      name: "oidc-credentials",
      key: "client-secret",
    },
  },
}`,...f.parameters?.docs?.source}}},p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{
  name: "Missing Secret",
  args: {
    label: "License key",
    value: {
      namespace: "camunda-system",
      name: "camunda-license",
      key: "license-key",
    },
  },
}`,...p.parameters?.docs?.source}}},m.parameters={...m.parameters,docs:{...m.parameters?.docs,source:{originalSource:`{ name: "Nothing picked" }`,...m.parameters?.docs?.source}}}})))()}g();export{p as MissingSecret,m as NothingPicked,f as Picked,h as __namedExportsOrder,d as default};