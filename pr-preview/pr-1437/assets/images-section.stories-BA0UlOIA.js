import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{a,t as i}from"./merge-CVgTrgwv.js";import{r,t as o}from"./fixtures-B62pXVRN.js";import{n as s,t as c}from"./images-section-CM4vTXvw.js";var l,u,d,f,p,m,h;function g(){return(g=n((()=>{t(),i(),o(),s(),e(),{fn:l}=__STORYBOOK_MODULE_TEST__,u={title:`setup/platform/ImagesSection`,component:c,args:{images:{camunda:`registry.example.com/camunda/camunda`},defaults:a(r,[`8.9`]),errors:[],onChange:l()}},d={name:`One minor`},f={name:`Two minors`,args:{defaults:a(r,[`8.9`,`8.10`])}},p={name:`A minor without defaults`,args:{defaults:a(r,[`8.8`,`8.9`])}},m={name:`Minors that can be incomplete`,args:{unreadMinorKinds:[`CamundaCluster`]}},h=[`OneMinor`,`TwoMinors`,`MinorWithoutDefaults`,`MinorsIncomplete`],d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{ name: "One minor" }`,...d.parameters?.docs?.source}}},f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "Two minors",
  args: { defaults: defaultRepositories(twoMinorTable, ["8.9", "8.10"]) },
}`,...f.parameters?.docs?.source}}},p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{
  name: "A minor without defaults",
  args: { defaults: defaultRepositories(twoMinorTable, ["8.8", "8.9"]) },
}`,...p.parameters?.docs?.source}}},m.parameters={...m.parameters,docs:{...m.parameters?.docs,source:{originalSource:`{
  name: "Minors that can be incomplete",
  args: { unreadMinorKinds: ["CamundaCluster"] },
}`,...m.parameters?.docs?.source}}}})))()}g();export{p as MinorWithoutDefaults,m as MinorsIncomplete,d as OneMinor,f as TwoMinors,h as __namedExportsOrder,u as default};