import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{t as o}from"./jsx-runtime-CGaD2xCj.js";import{i,n as a,r,t as s}from"./namespaced-secret-ref-picker-Cr7BC6V3.js";var c,l,u,d,f,p,m,h;function g(){return(g=n((()=>{t(),c=o(),r(),e(),{fn:l}=__STORYBOOK_MODULE_TEST__,u=i({"camunda-system":[{name:`oidc-credentials`,keys:[`client-secret`,`client-id`]},{name:`smtp`,keys:[`token`]}],"team-a":[{name:`orders-oidc`,keys:[`secret`]}]}),d={title:`fleet/NamespacedSecretRefPicker`,component:s,args:{label:`Client secret`,namespaces:[`camunda-system`,`team-a`],onChange:l()},decorators:[n=>(0,c.jsx)(a.Provider,{value:u,children:(0,c.jsx)(`div`,{className:`max-w-2xl`,children:(0,c.jsx)(n,{})})})],render:n=>(0,c.jsx)(s,{...n},JSON.stringify(n.value))},f={name:`Picked`,args:{value:{namespace:`camunda-system`,name:`oidc-credentials`,key:`client-secret`}}},p={name:`Missing Secret`,args:{label:`License key`,value:{namespace:`camunda-system`,name:`camunda-license`,key:`license-key`}}},m={name:`Nothing picked`},h=[`Picked`,`MissingSecret`,`NothingPicked`],f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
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