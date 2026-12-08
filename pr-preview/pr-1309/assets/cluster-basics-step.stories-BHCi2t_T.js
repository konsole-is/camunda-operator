import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./react-DZrhAQ_7.js";import{t as i}from"./jsx-runtime-CndCZlyt.js";import{c as a,x as o}from"./labels-B2zybmgY.js";import{s,t as c}from"./policy-BE1eVqb-.js";import{S as l,a as u,l as d,n as f,o as p,s as m,t as h,x as g}from"./draft-DX2YrP4u.js";import{n as _,t as v}from"./wizard-stepper-hEkC0pSQ.js";import{t as y,v as b}from"./usage-BwZisjlq.js";import{n as x,t as S}from"./namespace-picker-DeBB2aUB.js";import{n as C,t as w}from"./claim-name-field-Bs8j7iOB.js";import{n as T,t as E}from"./environment-cards-DWfkpct6.js";import{n as D,t as O}from"./preset-cards-TXaUx_gq.js";import{a as k,i as A,n as j,o as M,r as N,t as P}from"./fixtures-B5ttys68.js";import{n as F,t as I}from"./use-create-flow-D2EONG-I.js";function L({draft:e,set:t,environments:n,counts:r,namespaces:i,presets:a,usage:o,nameErrors:c,hosts:l}){let u=n.find(t=>t.metadata.name===e.environment),f=n.length>0&&!u,p=e.claim.spec.presetRef,h=d(e.namespace,u);return(0,V.useEffect)(()=>{h!==e.namespace&&t([`namespace`],h)}),(0,B.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-8`,children:[n.length>0&&(0,B.jsx)(E,{environments:n,counts:r,value:e.environment,onChange:r=>{if(r===e.environment)return;t([`environment`],r),t([`namespace`],void 0),t([`storage`],void 0),t([`claim`,`spec`,`deletionPolicy`],void 0);let i=n.find(e=>e.metadata.name===r);p&&!(i?.spec.presets?.camundaCluster??[]).includes(p)&&t([`claim`,`spec`,`presetRef`],void 0)}}),(0,B.jsx)(w,{value:e.claim.metadata.name,errors:c,hosts:l,hostsLabel:`The cluster gets these hosts:`,onChange:e=>t([`claim`,`metadata`,`name`],e)}),f?(0,B.jsx)(R,{title:`Namespace`,children:(0,B.jsx)(z,{})}):(0,B.jsx)(S,{namespaces:i.map(e=>({name:e.metadata?.name??``,environment:s(e,n).environment?.metadata.name})),environment:u&&m(u),defaultValue:e.namespace,onChange:(e,n)=>t([`namespace`],n.length?void 0:e)},e.environment??``),(0,B.jsx)(R,{title:`Preset`,children:f?(0,B.jsx)(z,{}):u&&a.length===0?(0,B.jsx)(`p`,{className:`text-sm text-muted`,children:`The environment ${u.spec.displayName||u.metadata.name} allows no cluster preset. Ask your admin to add one.`}):(0,B.jsx)(O,{presets:a,usage:o,value:p,onChange:e=>t([`claim`,`spec`,`presetRef`],e)})})]})}function R({title:e,children:t}){return(0,B.jsxs)(`section`,{className:`flex min-w-0 flex-col gap-3`,children:[(0,B.jsx)(`h3`,{className:`font-heading text-base font-semibold`,children:e}),t]})}function z(){return(0,B.jsx)(`p`,{className:`text-sm text-muted`,children:`Choose an environment first.`})}var B,V;function H(){return(H=e((()=>{B=i(),V=r(),x(),u(),c(),C(),T(),D()})))()}function U({environments:e,namespaces:t,presets:n,usage:r={},initial:i,hosts:a=[],conflicts:o=[],set:c}){let l=t=>p(n,e.find(e=>e.metadata.name===t.environment)),u=F({steps:h.map(n=>n.id===`basics`?{...n,check:n=>f(n,{environments:e,namespaces:t.map(t=>({name:t.metadata?.name??``,environment:s(t,e).environment?.metadata.name})),takenNames:[],conflicts:o,presets:l(n).map(e=>e.metadata.name??``)})}:n),initial:i});return(0,W.jsx)(v,{steps:h.map(e=>({...e,errors:u.errors[e.id]})),current:u.current,children:(0,W.jsx)(L,{draft:u.draft,set:(e,t)=>{c(e,t),u.set(e,t)},environments:e,counts:b(e,t,[]),namespaces:t,presets:l(u.draft),usage:new Map(Object.entries(r)),nameErrors:[...g(u.draft.claim.metadata.name,[]),...o],hosts:a})})}var W,G,K,q,J,Y,X,Z;function Q(){return(Q=e((()=>{n(),W=i(),_(),l(),u(),o(),c(),y(),H(),j(),I(),t(),{fn:G}=__STORYBOOK_MODULE_TEST__,K=[{metadata:{name:`team-payments`,labels:{[a]:`prod`}}},{metadata:{name:`team-orders`,labels:{[a]:`prod`}}},{metadata:{name:`sandbox`,labels:{[a]:`dev`}}}],q={title:`create/ClusterBasicsStep`,component:U,args:{environments:[M,P,N],namespaces:K,presets:k,usage:A,initial:{environment:`prod`,namespace:{kind:`existing`,name:`team-orders`},claim:{metadata:{name:`search`},spec:{presetRef:`medium`}}},set:G()},render:e=>(0,W.jsx)(U,{...e},JSON.stringify(e))},J={name:`Production picked`,args:{hosts:[{parameter:`hostnamePattern`,host:`search.team-orders.example.com`},{parameter:`grpcHostnamePattern`,host:`grpc-search.team-orders.example.com`}]}},Y={name:`Taken host`,args:{environments:[M,P],initial:{environment:`prod`,namespace:{kind:`existing`,name:`team-orders`},claim:{metadata:{name:`billing`},spec:{presetRef:`small`}}},hosts:[{parameter:`hostnamePattern`,host:`billing.team-orders.example.com`}],conflicts:[`The host billing.team-orders.example.com is taken by team-payments/billing. Choose another name.`]}},X={name:`No environment`,args:{environments:[],initial:{claim:{metadata:{name:``},spec:{}}}}},Z=[`ProductionPicked`,`TakenHost`,`NoEnvironment`],J.parameters={...J.parameters,docs:{...J.parameters?.docs,source:{originalSource:`{
  name: "Production picked",
  args: {
    hosts: [
      { parameter: "hostnamePattern", host: "search.team-orders.example.com" },
      {
        parameter: "grpcHostnamePattern",
        host: "grpc-search.team-orders.example.com",
      },
    ],
  },
}`,...J.parameters?.docs?.source}}},Y.parameters={...Y.parameters,docs:{...Y.parameters?.docs,source:{originalSource:`{
  name: "Taken host",
  args: {
    environments: [production, development],
    initial: {
      environment: "prod",
      namespace: { kind: "existing", name: "team-orders" },
      claim: { metadata: { name: "billing" }, spec: { presetRef: "small" } },
    },
    hosts: [
      { parameter: "hostnamePattern", host: "billing.team-orders.example.com" },
    ],
    conflicts: [
      "The host billing.team-orders.example.com is taken by team-payments/billing. Choose another name.",
    ],
  },
}`,...Y.parameters?.docs?.source}}},X.parameters={...X.parameters,docs:{...X.parameters?.docs,source:{originalSource:`{
  name: "No environment",
  args: {
    environments: [],
    initial: { claim: { metadata: { name: "" }, spec: {} } },
  },
}`,...X.parameters?.docs?.source}}}})))()}Q();export{X as NoEnvironment,J as ProductionPicked,Y as TakenHost,Z as __namedExportsOrder,q as default};