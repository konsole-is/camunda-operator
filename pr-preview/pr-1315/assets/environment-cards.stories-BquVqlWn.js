import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./react-DZrhAQ_7.js";import{t as i}from"./jsx-runtime-CndCZlyt.js";import{n as a,t as o}from"./environment-cards-DTZR2F9a.js";import{n as s,o as c,r as l,t as u}from"./fixtures-B5ttys68.js";function d(e){let[t,n]=(0,p.useState)(()=>[e.value??[]].flat());if(e.multiple){let{onChange:r}=e;return(0,f.jsx)(o,{...e,value:t,onChange:e=>{r?.(e),n(e)}})}let{onChange:r}=e;return(0,f.jsx)(o,{...e,value:t[0],onChange:e=>{r?.(e),n([e])}})}var f,p,m,h,g,_,v,y;function b(){return(b=e((()=>{n(),f=i(),p=r(),a(),s(),t(),{fn:m}=__STORYBOOK_MODULE_TEST__,h={title:`create/EnvironmentCards`,component:o,args:{environments:[c,l],counts:{prod:{namespaces:2,clusters:3},dev:{namespaces:1,clusters:0},legacy:{namespaces:0,clusters:0}},onChange:m()},render:e=>(0,f.jsx)(d,{...e},JSON.stringify(e.value))},g={name:`Two environments, one picked`,args:{environments:[c,u],value:`prod`}},_={name:`Not ready`},v={name:`Several picked`,args:{multiple:!0,environments:[c,u,l],value:[`dev`,`prod`]}},y=[`TwoEnvironmentsOnePicked`,`NotReady`,`SeveralPicked`],g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{
  name: "Two environments, one picked",
  args: { environments: [production, development], value: "prod" },
}`,...g.parameters?.docs?.source}}},_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{ name: "Not ready" }`,..._.parameters?.docs?.source}}},v.parameters={...v.parameters,docs:{...v.parameters?.docs,source:{originalSource:`{
  name: "Several picked",
  args: {
    multiple: true,
    environments: [production, development, legacy],
    value: ["dev", "prod"],
  },
}`,...v.parameters?.docs?.source}}}})))()}b();export{_ as NotReady,v as SeveralPicked,g as TwoEnvironmentsOnePicked,y as __namedExportsOrder,h as default};