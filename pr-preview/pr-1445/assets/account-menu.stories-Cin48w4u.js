import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{t as a}from"./jsx-runtime-CGaD2xCj.js";import{n as i,r,t as o}from"./people-ChKcY1s7.js";import{n as s,t as c}from"./person-context-Dio-dYT9.js";import{n as l,t as u}from"./account-menu-CxzGqOD9.js";var d,f,p,m,h,g,_,v,y;function b(){return(b=n((()=>{t(),d=a(),r(),l(),s(),e(),{userEvent:f,within:p}=__STORYBOOK_MODULE_TEST__,m={title:`auth/AccountMenu`,component:u,decorators:[n=>(0,d.jsx)(`div`,{className:`flex min-h-60 justify-end`,children:(0,d.jsx)(n,{})})],play:async({canvasElement:n})=>{await f.click(p(n).getByRole(`button`,{name:/account of/}))}},h=n=>[e=>(0,d.jsx)(c,{person:n,children:(0,d.jsx)(e,{})})],g={name:`Admin`,decorators:h(o)},_={name:`Cluster manager`,decorators:h(i)},v={name:`Long name without spaces`,decorators:h({...i,name:``,email:`carl.with-a-very-long-address@operations.example.com`})},y=[`Admin`,`ClusterManager`,`LongNameWithoutSpaces`],g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{ name: "Admin", decorators: signedIn(ada) }`,...g.parameters?.docs?.source}}},_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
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