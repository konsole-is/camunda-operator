import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-OXVNg_XM.js";import{t as r}from"./jsx-runtime-CndCZlyt.js";import{n as i,t as a}from"./account-menu-D8p7uHrD.js";import{n as o,r as s,t as c}from"./people-C0V_e8rB.js";import{n as l,t as u}from"./person-context-eKtqSlKn.js";var d,f,p,m,h,g,_,v,y;function b(){return(b=e((()=>{n(),d=r(),s(),i(),l(),t(),{userEvent:f,within:p}=__STORYBOOK_MODULE_TEST__,m={title:`auth/AccountMenu`,component:a,decorators:[e=>(0,d.jsx)(`div`,{className:`flex min-h-60 justify-end`,children:(0,d.jsx)(e,{})})],play:async({canvasElement:e})=>{await f.click(p(e).getByRole(`button`,{name:/account of/}))}},h=e=>[t=>(0,d.jsx)(u,{person:e,children:(0,d.jsx)(t,{})})],g={name:`Admin`,decorators:h(c)},_={name:`Cluster manager`,decorators:h(o)},v={name:`Long name without spaces`,decorators:h({...o,name:``,email:`carl.with-a-very-long-address@operations.example.com`})},y=[`Admin`,`ClusterManager`,`LongNameWithoutSpaces`],g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{ name: "Admin", decorators: signedIn(ada) }`,...g.parameters?.docs?.source}}},_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
  name: "Cluster manager",
  decorators: signedIn(carl),
}`,..._.parameters?.docs?.source}}},v.parameters={...v.parameters,docs:{...v.parameters?.docs,source:{originalSource:`{
  name: "Long name without spaces",
  decorators: signedIn({
    ...carl,
    name: "",
    email: "carl.with-a-very-long-address@operations.example.com",
  }),
}`,...v.parameters?.docs?.source}}}})))()}b();export{g as Admin,_ as ClusterManager,v as LongNameWithoutSpaces,y as __namedExportsOrder,m as default};