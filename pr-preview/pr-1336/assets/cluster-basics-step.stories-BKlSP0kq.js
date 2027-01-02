import{n as e}from"./rolldown-runtime-BFuRBzZv.js";import{n as t,t as f}from"./runtime-JFDTvmPg.js";import{t as N}from"./react-CZ2p1054.js";import{t as A}from"./jsx-runtime-CGaD2xCj.js";import{c,x}from"./labels-BCdMnIH1.js";import{s,t as u}from"./policy-DUBUUyf0.js";import{S,a,l,n,o,s as m,t as h,x as g}from"./draft-BOir9tLu.js";import{n as _,t as v}from"./wizard-stepper-B8F8OtAN.js";import{t as b,y}from"./usage-BKDAwcF6.js";import{n as p,t as d}from"./namespace-picker-CGG63DvO.js";import{n as C,t as w}from"./claim-name-field-BuBV42pl.js";import{n as T,t as E}from"./environment-cards-DqYhONNC.js";import{n as D,t as O}from"./preset-cards-JRIy61Ac.js";import{a as k,i,n as j,o as M,r,t as P}from"./fixtures-AfmRRkeV.js";import{n as F,t as I}from"./use-create-flow-BZzOfkTD.js";function L({draft:e,set:t,environments:f,counts:N,namespaces:A,presets:c,usage:x,nameErrors:u,hosts:S}){let a=f.find(t=>t.metadata.name===e.environment),n=f.length>0&&!a,o=e.claim.spec.presetRef,h=l(e.namespace,a);return(0,V.useEffect)(()=>{h!==e.namespace&&t([`namespace`],h)}),(0,B.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-8`,children:[f.length>0&&(0,B.jsx)(E,{environments:f,counts:N,value:e.environment,onChange:N=>{if(N===e.environment)return;t([`environment`],N),t([`namespace`],void 0),t([`storage`],void 0),t([`claim`,`spec`,`deletionPolicy`],void 0);let A=f.find(e=>e.metadata.name===N);o&&!(A?.spec.presets?.camundaCluster??[]).includes(o)&&t([`claim`,`spec`,`presetRef`],void 0)}}),(0,B.jsx)(w,{value:e.claim.metadata.name,errors:u,hosts:S,hostsLabel:`The cluster gets these hosts:`,onChange:e=>t([`claim`,`metadata`,`name`],e)}),n?(0,B.jsx)(R,{title:`Namespace`,children:(0,B.jsx)(z,{})}):(0,B.jsx)(d,{namespaces:A.map(e=>({name:e.metadata?.name??``,environment:s(e,f).environment?.metadata.name})),environment:a&&m(a),defaultValue:e.namespace,onChange:(e,f)=>t([`namespace`],f.length?void 0:e)},e.environment??``),(0,B.jsx)(R,{title:`Preset`,children:n?(0,B.jsx)(z,{}):a&&c.length===0?(0,B.jsx)(`p`,{className:`text-sm text-muted`,children:`The environment ${a.spec.displayName||a.metadata.name} allows no cluster preset. Ask your admin to add one.`}):(0,B.jsx)(O,{presets:c,usage:x,value:o,onChange:e=>t([`claim`,`spec`,`presetRef`],e)})})]})}function R({title:e,children:t}){return(0,B.jsxs)(`section`,{className:`flex min-w-0 flex-col gap-3`,children:[(0,B.jsx)(`h3`,{className:`font-heading text-base font-semibold`,children:e}),t]})}function z(){return(0,B.jsx)(`p`,{className:`text-sm text-muted`,children:`Choose an environment first.`})}var B,V;function H(){return(H=e((()=>{B=A(),V=N(),p(),a(),u(),C(),T(),D()})))()}function U({environments:e,namespaces:t,presets:f,usage:N={},initial:A,hosts:c=[],conflicts:x=[],set:u}){let S=t=>o(f,e.find(e=>e.metadata.name===t.environment)),a=F({steps:h.map(f=>f.id===`basics`?{...f,check:f=>n(f,{environments:e,namespaces:t.map(t=>({name:t.metadata?.name??``,environment:s(t,e).environment?.metadata.name})),takenNames:[],conflicts:x,presets:S(f).map(e=>e.metadata.name??``)})}:f),initial:A});return(0,W.jsx)(v,{steps:h.map(e=>({...e,errors:a.errors[e.id]})),current:a.current,children:(0,W.jsx)(L,{draft:a.draft,set:(e,t)=>{u(e,t),a.set(e,t)},environments:e,counts:y(e,t,[]),namespaces:t,presets:S(a.draft),usage:new Map(Object.entries(N)),nameErrors:[...g(a.draft.claim.metadata.name,[]),...x],hosts:c})})}var W,G,K,q,J,Y,X;function Z(){return(Z=e((()=>{f(),W=A(),_(),S(),a(),x(),u(),b(),H(),j(),I(),t(),{fn:G}=__STORYBOOK_MODULE_TEST__,K={title:`create/ClusterBasicsStep`,component:U,args:{environments:[M,P,r],namespaces:[{metadata:{name:`team-payments`,labels:{[c]:`prod`}}},{metadata:{name:`team-orders`,labels:{[c]:`prod`}}},{metadata:{name:`sandbox`,labels:{[c]:`dev`}}}],presets:k,usage:i,initial:{environment:`prod`,namespace:{kind:`existing`,name:`team-orders`},claim:{metadata:{name:`search`},spec:{presetRef:`medium`}}},set:G()},render:e=>(0,W.jsx)(U,{...e},JSON.stringify(e))},q={name:`Production picked`,args:{hosts:[{parameter:`hostnamePattern`,host:`search.team-orders.example.com`},{parameter:`grpcHostnamePattern`,host:`grpc-search.team-orders.example.com`}]}},J={name:`Taken host`,args:{environments:[M,P],initial:{environment:`prod`,namespace:{kind:`existing`,name:`team-orders`},claim:{metadata:{name:`billing`},spec:{presetRef:`small`}}},hosts:[{parameter:`hostnamePattern`,host:`billing.team-orders.example.com`}],conflicts:[`The host billing.team-orders.example.com is taken by team-payments/billing. Choose another name.`]}},Y={name:`No environment`,args:{environments:[],initial:{claim:{metadata:{name:``},spec:{}}}}},X=[`ProductionPicked`,`TakenHost`,`NoEnvironment`],q.parameters={...q.parameters,docs:{...q.parameters?.docs,source:{originalSource:`{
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
}`,...q.parameters?.docs?.source}}},J.parameters={...J.parameters,docs:{...J.parameters?.docs,source:{originalSource:`{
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
}`,...J.parameters?.docs?.source}}},Y.parameters={...Y.parameters,docs:{...Y.parameters?.docs,source:{originalSource:`{
  name: "No environment",
  args: {
    environments: [],
    initial: { claim: { metadata: { name: "" }, spec: {} } },
  },
}`,...Y.parameters?.docs?.source}}}})))()}Z();export{Y as NoEnvironment,q as ProductionPicked,J as TakenHost,X as __namedExportsOrder,K as default};