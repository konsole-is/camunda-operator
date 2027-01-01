import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-JFDTvmPg.js";import{t as l}from"./react-CZ2p1054.js";import{t as i}from"./jsx-runtime-CGaD2xCj.js";import{n as a,t as c}from"./environment-cards-C1-Oidj0.js";import{n as s,o,r,t as u}from"./fixtures-AfmRRkeV.js";function d(n){let[e,t]=(0,p.useState)(()=>[n.value??[]].flat());if(n.multiple){let{onChange:l}=n;return(0,f.jsx)(c,{...n,value:e,onChange:n=>{l?.(n),t(n)}})}let{onChange:l}=n;return(0,f.jsx)(c,{...n,value:e[0],onChange:n=>{l?.(n),t([n])}})}var f,p,m,h,g,_,v,y;function b(){return(b=n((()=>{t(),f=i(),p=l(),a(),s(),e(),{fn:m}=__STORYBOOK_MODULE_TEST__,h={title:`create/EnvironmentCards`,component:c,args:{environments:[o,r],counts:{prod:{namespaces:2,clusters:3},dev:{namespaces:1,clusters:0},legacy:{namespaces:0,clusters:0}},onChange:m()},render:n=>(0,f.jsx)(d,{...n},JSON.stringify(n.value))},g={name:`Two environments, one picked`,args:{environments:[o,u],value:`prod`}},_={name:`Not ready`},v={name:`Several picked`,args:{multiple:!0,environments:[o,u,r],value:[`dev`,`prod`]}},y=[`TwoEnvironmentsOnePicked`,`NotReady`,`SeveralPicked`],g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{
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