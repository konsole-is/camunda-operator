import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{r,t as i}from"./env-scopes-DEdlrH1c.js";import{n as a,r as o}from"./fixtures-yafM6C8a.js";var s,c,l,u,d,f,p;function m(){return(m=n((()=>{t(),r(),a(),e(),{fn:s}=__STORYBOOK_MODULE_TEST__,c=()=>[],l={title:`setup/releases/EnvScopes`,component:i,args:{spec:{version:`8.9.0`},secrets:[{name:`orders-db`,keys:[`password`]}],missingIn:c,onChange:s()}},u={name:`No entries`},d={name:`Entries in two scopes`,args:{spec:o().releases[0].spec}},f={name:`Secret missing in a namespace`,args:{spec:o().releases[0].spec,missingIn:n=>n===`orders-db`?[`team-billing`]:[]}},p=[`NoEntries`,`EntriesInTwoScopes`,`SecretMissingInANamespace`],u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{ name: "No entries" }`,...u.parameters?.docs?.source}}},d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{
  name: "Entries in two scopes",
  args: { spec: releaseFixtures().releases[0].spec },
}`,...d.parameters?.docs?.source}}},f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "Secret missing in a namespace",
  args: {
    spec: releaseFixtures().releases[0].spec,
    missingIn: (name: string) => (name === "orders-db" ? ["team-billing"] : []),
  },
}`,...f.parameters?.docs?.source}}}})))()}m();export{d as EntriesInTwoScopes,u as NoEntries,f as SecretMissingInANamespace,p as __namedExportsOrder,l as default};