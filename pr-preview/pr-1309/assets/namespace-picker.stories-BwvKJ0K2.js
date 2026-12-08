import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{n as r,t as i}from"./namespace-picker-DeBB2aUB.js";var a,o,s,c,l,u,d;function f(){return(f=e((()=>{n(),r(),t(),{fn:a}=__STORYBOOK_MODULE_TEST__,o={title:`fleet/NamespacePicker`,component:i,args:{namespaces:[{name:`team-payments`,environment:`prod`},{name:`team-orders`,environment:`prod`}],environment:{name:`prod`,displayName:`Production`,namespaceCreation:{allowed:!0,labels:{"cost-center":`4711`},requiredLabelKeys:[`team`]}},onChange:a()}},s={name:`Existing namespace`,args:{defaultValue:{kind:`existing`,name:`team-orders`}}},c={name:`New namespace`,args:{defaultValue:{kind:`new`,name:`team-search`,labels:{team:`search`}}}},l={name:`Creation not allowed`,args:{environment:{name:`prod`,displayName:`Production`}}},u={name:`No namespace to pick`,args:{namespaces:[],environment:{name:`prod`,displayName:`Production`}}},d=[`ExistingNamespace`,`NewNamespace`,`CreationNotAllowed`,`NoNamespaceToPick`],s.parameters={...s.parameters,docs:{...s.parameters?.docs,source:{originalSource:`{
  name: "Existing namespace",
  args: { defaultValue: { kind: "existing", name: "team-orders" } },
}`,...s.parameters?.docs?.source}}},c.parameters={...c.parameters,docs:{...c.parameters?.docs,source:{originalSource:`{
  name: "New namespace",
  args: {
    defaultValue: {
      kind: "new",
      name: "team-search",
      labels: { team: "search" },
    },
  },
}`,...c.parameters?.docs?.source}}},l.parameters={...l.parameters,docs:{...l.parameters?.docs,source:{originalSource:`{
  name: "Creation not allowed",
  args: { environment: { name: "prod", displayName: "Production" } },
}`,...l.parameters?.docs?.source}}},u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{
  name: "No namespace to pick",
  args: {
    namespaces: [],
    environment: { name: "prod", displayName: "Production" },
  },
}`,...u.parameters?.docs?.source}}}})))()}f();export{l as CreationNotAllowed,s as ExistingNamespace,c as NewNamespace,u as NoNamespaceToPick,d as __namedExportsOrder,o as default};