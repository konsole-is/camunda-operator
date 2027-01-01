import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-JFDTvmPg.js";import{t as c}from"./react-CZ2p1054.js";import{t as a}from"./jsx-runtime-CGaD2xCj.js";import{i,n as s,o,r,t as l}from"./sections-table-Dup_GL5Q.js";import{n as u,r as d,t as f}from"./fixtures-Byzo8hdv.js";function p({sources:n,spec:e,sections:t,onPolicy:c}){let[a,s]=(0,h.useState)(e),r=i(n.sections,n.registrations,a).map(n=>({...n,rows:n.rows.filter(n=>!t||t.includes(n.name))}));return(0,m.jsx)(l,{groups:r,errors:[],onPolicy:(n,e)=>{c(n,e),s(t=>o(t,n,e))}})}var m,h,g,_,v,y,b,x,S;function C(){return(C=n((()=>{t(),m=a(),h=c(),u(),r(),s(),e(),{fn:g}=__STORYBOOK_MODULE_TEST__,_=f(),v=d(),y={title:`setup/environments/SectionsTable`,component:p,args:{sources:_,spec:_.environments[2].spec,onPolicy:g()},render:n=>(0,m.jsx)(p,{...n},JSON.stringify(n.spec))},b={name:`Platform environment`},x={name:`Notes`,args:{sources:v,spec:{sections:{...v.environments[0].spec.sections,"encryption-key":{allowed:[`aws-kms`,`vault-transit`]}}},sections:[`encryption-key`,`volume-encryption`]}},S=[`PlatformEnvironment`,`Notes`],b.parameters={...b.parameters,docs:{...b.parameters?.docs,source:{originalSource:`{ name: "Platform environment" }`,...b.parameters?.docs?.source}}},x.parameters={...x.parameters,docs:{...x.parameters?.docs,source:{originalSource:`{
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