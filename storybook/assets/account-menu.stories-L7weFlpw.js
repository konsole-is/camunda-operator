import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{t as s}from"./jsx-runtime-CGaD2xCj.js";import{n as i,t as a}from"./account-menu-BS-6Dv16.js";import{n as o,r,t as c}from"./people-ChKcY1s7.js";import{n as l,t as u}from"./person-context-Dio-dYT9.js";var d,f,p,m,h,g,_,v,y;function b(){return(b=n((()=>{t(),d=s(),r(),i(),l(),e(),{userEvent:f,within:p}=__STORYBOOK_MODULE_TEST__,m={title:`auth/AccountMenu`,component:a,decorators:[n=>(0,d.jsx)(`div`,{className:`flex min-h-60 justify-end`,children:(0,d.jsx)(n,{})})],play:async({canvasElement:n})=>{await f.click(p(n).getByRole(`button`,{name:/account of/}))}},h=n=>[e=>(0,d.jsx)(u,{person:n,children:(0,d.jsx)(e,{})})],g={name:`Admin`,decorators:h(c)},_={name:`Cluster manager`,decorators:h(o)},v={name:`Long name without spaces`,decorators:h({...o,name:``,email:`carl.with-a-very-long-address@operations.example.com`})},y=[`Admin`,`ClusterManager`,`LongNameWithoutSpaces`],g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{ name: "Admin", decorators: signedIn(ada) }`,...g.parameters?.docs?.source}}},_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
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