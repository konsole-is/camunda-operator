import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{n as r,t as i}from"./secret-ref-picker-hVOiGjYi.js";var a,o,s,c,l;function u(){return(u=n((()=>{t(),r(),e(),{fn:a}=__STORYBOOK_MODULE_TEST__,o={title:`fleet/SecretRefPicker`,component:i,args:{label:`Client secret`,secrets:[],onChange:a()}},s={name:`Picked`,args:{secrets:[{name:`orders-db`,keys:[`password`,`username`]},{name:`smtp`,keys:[`token`]}],defaultValue:{name:`smtp`,key:`token`}}},c={name:`No Secrets`},l=[`Picked`,`NoSecrets`],s.parameters={...s.parameters,docs:{...s.parameters?.docs,source:{originalSource:`{
  name: "Picked",
  args: {
    secrets: [
      { name: "orders-db", keys: ["password", "username"] },
      { name: "smtp", keys: ["token"] },
    ],
    defaultValue: { name: "smtp", key: "token" },
  },
}`,...s.parameters?.docs?.source}}},c.parameters={...c.parameters,docs:{...c.parameters?.docs,source:{originalSource:`{ name: "No Secrets" }`,...c.parameters?.docs?.source}}}})))()}u();export{c as NoSecrets,s as Picked,l as __namedExportsOrder,o as default};