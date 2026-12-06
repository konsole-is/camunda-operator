import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";import{n,t as r}from"./data-table-DsGMFm22.js";import{n as i,t as a}from"./link-DOLMGIR2.js";import{r as o,t as s}from"./button-DqK94mOZ.js";import{o as c,s as l}from"./status-B-qMFQRy.js";import{n as u,t as d}from"./status-chip-DJksXK3U.js";import{i as f,o as p}from"./unread-K7aHi6-q.js";import{n as m,t as h}from"./fixtures-BHk_K5MN.js";import{a as g,l as _,o as v,s as y}from"./model-o5VM5Its.js";import{t as b}from"./sources-C7SBwggp.js";function x({rows:e,errors:t,stale:n=[]}){let a=_({errors:t,stale:n});return(0,S.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[(0,S.jsxs)(`div`,{className:`flex flex-wrap items-center justify-between gap-3`,children:[(0,S.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em]`,children:`Platform`}),(0,S.jsx)(s,{asChild:!0,children:(0,S.jsx)(i,{href:`/setup/new-platform-config`,children:`New platform config`})})]}),t.map(e=>(0,S.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`Could not read `,e.kind,`: `,e.message]},e.kind)),a.length>0&&(0,S.jsx)(`p`,{className:`text-sm text-muted`,children:p(a)}),(0,S.jsx)(r,{label:`Platform configs`,emptyText:e.length===0?`No platform config yet. A cluster needs one.`:void 0,columns:[{key:`name`,label:`Name`,sortable:!0},{key:`method`,label:`Authentication`,sortable:!0},{key:`users`,label:`Users`,sortable:!0},{key:`status`,label:`Status`,sortable:!0}],rows:e.map(e=>({id:e.name,label:e.name,href:v(e.name),search:e.name,sort:{name:e.name,method:C[e.method],users:e.users??-1,status:c(e.ready).label},cells:{name:(0,S.jsx)(`span`,{className:`font-mono`,children:e.name}),method:C[e.method],users:e.users??`Not known`,status:(0,S.jsx)(d,{condition:e.ready})}}))})]})}var S,C;function w(){return(w=e((()=>{S=t(),a(),n(),l(),u(),o(),f(),g(),b(),C={basic:`Basic`,oidc:`OIDC`},x.__docgenInfo={description:`PlatformList is the list page of the platform configs. Each of errors
shows above the table, and the rows stay. stale holds the kinds whose
watch is not fresh (freshKey), as usePlatformSources
gives them.`,methods:[],displayName:`PlatformList`,props:{rows:{required:!0,tsType:{name:`Array`,elements:[{name:`signature`,type:`object`,raw:`{
  name: string;
  method: "basic" | "oidc";
  users?: number;
  ready?: Condition;
}`,signature:{properties:[{key:`name`,value:{name:`string`,required:!0}},{key:`method`,value:{name:`union`,raw:`"basic" | "oidc"`,elements:[{name:`literal`,value:`"basic"`},{name:`literal`,value:`"oidc"`}],required:!0}},{key:`users`,value:{name:`number`,required:!1}},{key:`ready`,value:{name:`signature`,type:`object`,raw:`{
  status: "True" | "False" | "Unknown";
  reason?: string;
  message?: string;
}`,signature:{properties:[{key:`status`,value:{name:`union`,raw:`"True" | "False" | "Unknown"`,elements:[{name:`literal`,value:`"True"`},{name:`literal`,value:`"False"`},{name:`literal`,value:`"Unknown"`}],required:!0}},{key:`reason`,value:{name:`string`,required:!1}},{key:`message`,value:{name:`string`,required:!1}}]},required:!1}}]}}],raw:`PlatformRow[]`},description:``},errors:{required:!0,tsType:{name:`Array`,elements:[{name:`ReadError`}],raw:`ReadError[]`},description:``},stale:{required:!1,tsType:{name:`unknown`},description:``,defaultValue:{value:`[]`,computed:!1}}}}})))()}var T,E,D,O,k,A;function j(){return(j=e((()=>{h(),g(),w(),T={title:`setup/platform/PlatformList`,component:x,args:{rows:y(m()),errors:[]}},E={name:`Configs with users, without users, and a missing Secret`},D={name:`No config`,args:{rows:[]}},O={...m(),errors:[{kind:`DatabaseServer`,message:`forbidden`}],stale:[`Environment`]},k={name:`A list that cannot be read`,args:{rows:y(O),errors:O.errors,stale:O.stale}},A=[`Configs`,`NoConfig`,`UsersNotKnown`],E.parameters={...E.parameters,docs:{...E.parameters?.docs,source:{originalSource:`{
  name: "Configs with users, without users, and a missing Secret"
}`,...E.parameters?.docs?.source}}},D.parameters={...D.parameters,docs:{...D.parameters?.docs,source:{originalSource:`{
  name: "No config",
  args: {
    rows: []
  }
}`,...D.parameters?.docs?.source}}},k.parameters={...k.parameters,docs:{...k.parameters?.docs,source:{originalSource:`{
  name: "A list that cannot be read",
  args: {
    rows: platformRows(unread),
    errors: unread.errors,
    stale: unread.stale
  }
}`,...k.parameters?.docs?.source}}}})))()}j();export{E as Configs,D as NoConfig,k as UsersNotKnown,A as __namedExportsOrder,T as default};