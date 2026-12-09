import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./react-DZrhAQ_7.js";import{t as i}from"./jsx-runtime-CndCZlyt.js";import{i as a,n as o,o as s,r as c,t as l}from"./sections-table-D8QHsJe8.js";import{n as u,r as d,t as f}from"./fixtures-DRna3Vgu.js";function p({sources:e,spec:t,sections:n,onPolicy:r}){let[i,o]=(0,h.useState)(t),c=a(e.sections,e.registrations,i).map(e=>({...e,rows:e.rows.filter(e=>!n||n.includes(e.name))}));return(0,m.jsx)(l,{groups:c,errors:[],onPolicy:(e,t)=>{r(e,t),o(n=>s(n,e,t))}})}var m,h,g,_,v,y,b,x,S;function C(){return(C=e((()=>{n(),m=i(),h=r(),u(),c(),o(),t(),{fn:g}=__STORYBOOK_MODULE_TEST__,_=f(),v=d(),y={title:`setup/environments/SectionsTable`,component:p,args:{sources:_,spec:_.environments[2].spec,onPolicy:g()},render:e=>(0,m.jsx)(p,{...e},JSON.stringify(e.spec))},b={name:`Platform environment`},x={name:`Notes`,args:{sources:v,spec:{sections:{...v.environments[0].spec.sections,"encryption-key":{allowed:[`aws-kms`,`vault-transit`]}}},sections:[`encryption-key`,`volume-encryption`]}},S=[`PlatformEnvironment`,`Notes`],b.parameters={...b.parameters,docs:{...b.parameters?.docs,source:{originalSource:`{ name: "Platform environment" }`,...b.parameters?.docs?.source}}},x.parameters={...x.parameters,docs:{...x.parameters?.docs,source:{originalSource:`{
  name: "Notes",
  args: {
    sources: withSections,
    spec: {
      sections: {
        ...withSections.environments[0].spec.sections,
        "encryption-key": { allowed: ["aws-kms", "vault-transit"] },
      },
    },
    sections: ["encryption-key", "volume-encryption"],
  },
}`,...x.parameters?.docs?.source}}}})))()}C();export{x as Notes,b as PlatformEnvironment,S as __namedExportsOrder,y as default};