import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-JFDTvmPg.js";import{r,t as i}from"./env-editor-BhoLPHot.js";var a,o,s,c,l,u;function d(){return(d=n((()=>{t(),r(),e(),{fn:a}=__STORYBOOK_MODULE_TEST__,o={title:`fleet/EnvEditor`,component:i,args:{label:`Environment variables`,secrets:[{name:`orders-db`,keys:[`password`,`username`]},{name:`smtp`,keys:[`token`]}],onChange:a()}},s={name:`Values and Secrets`,args:{defaultValue:[{name:`JAVA_TOOL_OPTIONS`,value:`-Xmx2g`},{name:`DB_PASSWORD`,valueFrom:{secretKeyRef:{name:`orders-db`,key:`password`}}},{name:`MODE`,valueFrom:{configMapKeyRef:{name:`settings`,key:`mode`}}}]}},c={name:`Empty`},l={name:`Secret missing in a namespace`,args:{defaultValue:[{name:`DB_PASSWORD`,valueFrom:{secretKeyRef:{name:`orders-db`,key:`password`}}},{name:`SMTP_TOKEN`,valueFrom:{secretKeyRef:{name:`smtp`,key:`token`}}}],missingIn:n=>n===`orders-db`?[`team-billing`]:[]}},u=[`ValuesAndSecrets`,`Empty`,`SecretMissingInANamespace`],s.parameters={...s.parameters,docs:{...s.parameters?.docs,source:{originalSource:`{
  name: "Values and Secrets",
  args: {
    defaultValue: [
      { name: "JAVA_TOOL_OPTIONS", value: "-Xmx2g" },
      {
        name: "DB_PASSWORD",
        valueFrom: { secretKeyRef: { name: "orders-db", key: "password" } },
      },
      {
        name: "MODE",
        valueFrom: { configMapKeyRef: { name: "settings", key: "mode" } },
      },
    ],
  },
}`,...s.parameters?.docs?.source}}},c.parameters={...c.parameters,docs:{...c.parameters?.docs,source:{originalSource:`{ name: "Empty" }`,...c.parameters?.docs?.source}}},l.parameters={...l.parameters,docs:{...l.parameters?.docs,source:{originalSource:`{
  name: "Secret missing in a namespace",
  args: {
    defaultValue: [
      {
        name: "DB_PASSWORD",
        valueFrom: { secretKeyRef: { name: "orders-db", key: "password" } },
      },
      {
        name: "SMTP_TOKEN",
        valueFrom: { secretKeyRef: { name: "smtp", key: "token" } },
      },
    ],
    missingIn: (name: string) => (name === "orders-db" ? ["team-billing"] : []),
  },
}`,...l.parameters?.docs?.source}}}})))()}d();export{c as Empty,l as SecretMissingInANamespace,s as ValuesAndSecrets,u as __namedExportsOrder,o as default};