import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{n as r,t as i}from"./secret-ref-picker-CCEKsaax.js";var a,o,s,c,l;function u(){return(u=e((()=>{n(),r(),t(),{fn:a}=__STORYBOOK_MODULE_TEST__,o={title:`fleet/SecretRefPicker`,component:i,args:{label:`Client secret`,secrets:[],onChange:a()}},s={name:`Picked`,args:{secrets:[{name:`orders-db`,keys:[`password`,`username`]},{name:`smtp`,keys:[`token`]}],defaultValue:{name:`smtp`,key:`token`}}},c={name:`No Secrets`},l=[`Picked`,`NoSecrets`],s.parameters={...s.parameters,docs:{...s.parameters?.docs,source:{originalSource:`{
  name: "Picked",
  args: {
    secrets: [
      { name: "orders-db", keys: ["password", "username"] },
      { name: "smtp", keys: ["token"] },
    ],
    defaultValue: { name: "smtp", key: "token" },
  },
}`,...s.parameters?.docs?.source}}},c.parameters={...c.parameters,docs:{...c.parameters?.docs,source:{originalSource:`{ name: "No Secrets" }`,...c.parameters?.docs?.source}}}})))()}u();export{c as NoSecrets,s as Picked,l as __namedExportsOrder,o as default};