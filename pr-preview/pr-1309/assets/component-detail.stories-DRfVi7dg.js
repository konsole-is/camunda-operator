import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./react-DZrhAQ_7.js";import{t as n}from"./jsx-runtime-CndCZlyt.js";import{t as r}from"./hooks-BfFxfKSs.js";import{a as i,i as a,n as o,r as ee,t as te}from"./tabs-CgExerzY.js";import{i as s,n as c}from"./topology-6TEpAp4v.js";import{r as l,t as u}from"./not-read-S-1StbkR.js";import{n as d,t as f}from"./condition-list-B7yUxuzv.js";import{r as p,t as ne}from"./status-chip-CIm-krdz.js";import{n as m,t as re}from"./condition-badge-BnGjjhGL.js";import{n as h,t as g}from"./detail-section-CzOxZyIf.js";import{i as _,o as v,r as y}from"./cards-DHyAHDKo.js";import{n as b,t as x}from"./stat-tile-DQJyU4yT.js";import{a as S,i as C,n as w,t as T}from"./pod-table-CxoJNpVB.js";import{n as E}from"./event-list-BGmpuDdI.js";import{n as D}from"./detail-logs-RvbE9xnE.js";import{n as O,t as k}from"./detail-metrics-vqLPPmdi.js";import{a as A,i as ie,n as ae,r as oe,s as j,t as se}from"./fixtures-Dr1JTW37.js";import{n as ce,t as M}from"./partition-table-npseWpfE.js";function N({pods:e,usage:t}){let n=v(e),r=e.map(e=>e.metadata?.name??``),i=e.reduce((e,t)=>e+S(t),0);return(0,F.jsxs)(`dl`,{className:`grid grid-cols-2 gap-3 lg:grid-cols-4`,children:[(0,F.jsx)(x,{label:n.label,value:n.value,note:e.some(e=>s(e).tone!==`ok`)?`Not all pods are ready`:void 0}),(0,F.jsx)(P,{label:`Highest CPU`,highest:y(t,r,[`cpu`])}),(0,F.jsx)(P,{label:`Highest memory`,highest:y(t,r,[`memory`])}),(0,F.jsx)(x,{label:`Restarts`,value:String(i),note:`Since each pod started`})]})}function P({label:e,highest:t}){return typeof t==`string`?(0,F.jsx)(x,{label:e,value:t}):(0,F.jsx)(x,{label:e,value:`${Math.round(t.share*100)} %`,note:`${t.pod}, of its limit`})}var F;function I(){return(I=e((()=>{F=n(),_(),C(),b(),c()})))()}function L(){return(L=e((()=>{n(),E(),r()})))()}function R({title:e,subtitle:t,conditions:n,ready:r,unread:i,pods:s,usage:c,settings:l,metricsTab:d,logsTab:p,eventsTab:m,children:h,now:_,podless:v=!1,tab:y,onTab:b}){return(0,z.jsxs)(`section`,{"aria-label":e,className:`flex flex-col gap-4 rounded-lg border border-border bg-panel p-4`,children:[(0,z.jsxs)(`header`,{className:`flex flex-col gap-0.5`,children:[(0,z.jsxs)(`div`,{className:`flex flex-wrap items-center gap-x-3 gap-y-1`,children:[(0,z.jsx)(`h2`,{tabIndex:-1,className:`font-heading text-lg font-semibold text-text outline-none`,children:e}),i?(0,z.jsx)(re,{type:`Ready`,unknown:!0}):(0,z.jsx)(ne,{condition:r,readyReason:!0})]}),t&&(0,z.jsx)(`p`,{className:`text-sm text-muted`,children:t})]}),(0,z.jsxs)(te,{defaultValue:`overview`,value:y,onValueChange:e=>b?.(e),children:[(0,z.jsx)(ee,{variant:`line`,children:B.map(e=>(0,z.jsx)(a,{value:e.value,children:e.label},e.value))}),(0,z.jsx)(o,{value:`overview`,children:(0,z.jsxs)(`div`,{className:`flex flex-col gap-6 pt-2`,children:[!v&&(0,z.jsx)(N,{pods:s,usage:c}),(0,z.jsxs)(`div`,{className:`flex flex-wrap items-start gap-6`,children:[(0,z.jsx)(g,{title:`Pods`,className:`flex-[999_1_32rem]`,children:v?(0,z.jsx)(`p`,{className:`text-sm text-muted`,children:T}):(0,z.jsx)(w,{pods:s,usage:c??[]})}),(0,z.jsx)(g,{title:`Conditions`,className:`flex-[1_1_18rem]`,children:i?(0,z.jsx)(u,{kinds:[i]}):(0,z.jsx)(f,{conditions:n,label:`${e} conditions`,now:_})})]}),h]})}),(0,z.jsx)(o,{value:`metrics`,children:d??(0,z.jsx)(k,{pods:s,usage:c,range:`1h`,podless:v})}),(0,z.jsx)(o,{value:`logs`,children:p??(0,z.jsx)(`p`,{className:`pt-2 text-sm text-muted`,children:`No logs.`})}),(0,z.jsx)(o,{value:`events`,children:m??(0,z.jsx)(`p`,{className:`pt-2 text-sm text-muted`,children:`No events`})}),(0,z.jsx)(o,{value:`settings`,children:(0,z.jsx)(`div`,{className:`pt-2`,children:l??(0,z.jsx)(`p`,{className:`text-sm text-muted`,children:`No settings.`})})})]})]})}var z,B;function V(){return(V=e((()=>{z=n(),t(),d(),l(),p(),m(),i(),r(),I(),L(),D(),O(),h(),C(),B=[{value:`overview`,label:`Overview`},{value:`metrics`,label:`Metrics`},{value:`logs`,label:`Logs`},{value:`events`,label:`Events`},{value:`settings`,label:`Settings`}]})))()}var H,U,W,G,K,q,J,Y,X,Z,Q;function $(){return($=e((()=>{H=n(),V(),oe(),ce(),U={title:`cluster/ComponentDetail`,component:R,args:{now:ie}},W={type:`ZeebeReady`,status:`False`,reason:`Degraded`,message:`2 of 3 pods ready`,lastTransitionTime:`2026-10-30T11:52:00Z`},G={type:`OperateReady`,status:`True`,reason:`Disabled`,message:``,lastTransitionTime:`2026-10-29T08:00:00Z`},K={type:`TasklistReady`,status:`True`,reason:`Healthy`,message:``,lastTransitionTime:`2026-10-29T08:00:00Z`},q={name:`Brokers degraded`,args:{title:`Brokers`,conditions:[W],ready:W,pods:se,usage:[j(`orders-zeebe-0`,.8,2.6),j(`orders-zeebe-1`,1.1,3.1)],children:(0,H.jsx)(M,{partitions:ae})}},J={name:`Embedded Operate in the gateway`,args:{title:`Operate`,subtitle:`Embedded in Gateway`,conditions:[G],ready:G,pods:[A(`orders-gateway-0`,`pool-a-1`)],usage:[j(`orders-gateway-0`,.3,1.2)]}},Y={name:`Usage not available`,args:{title:`Tasklist`,conditions:[K],ready:K,pods:[A(`orders-tasklist-0`,`pool-a-2`)],usage:`unavailable`}},X={type:`Ready`,status:`False`,reason:`WaitingForEndpoints`,message:`The gateway has no address yet`,lastTransitionTime:`2026-10-30T11:58:00Z`},Z={name:`Component without pods`,args:{title:`Access`,subtitle:`Gateway access`,conditions:[X],ready:X,pods:[],usage:[],podless:!0}},Q=[`BrokersDegraded`,`EmbeddedOperateInTheGateway`,`UsageNotAvailable`,`ComponentWithoutPods`],q.parameters={...q.parameters,docs:{...q.parameters?.docs,source:{originalSource:`{
  name: "Brokers degraded",
  args: {
    title: "Brokers",
    conditions: [zeebeDegraded],
    ready: zeebeDegraded,
    pods: brokers,
    usage: [
      usage("orders-zeebe-0", 0.8, 2.6),
      usage("orders-zeebe-1", 1.1, 3.1),
    ],
    children: <PartitionTable partitions={degraded} />,
  },
}`,...q.parameters?.docs?.source}}},J.parameters={...J.parameters,docs:{...J.parameters?.docs,source:{originalSource:`{
  name: "Embedded Operate in the gateway",
  args: {
    title: "Operate",
    subtitle: "Embedded in Gateway",
    conditions: [operateDisabled],
    ready: operateDisabled,
    pods: [pod("orders-gateway-0", "pool-a-1")],
    usage: [usage("orders-gateway-0", 0.3, 1.2)],
  },
}`,...J.parameters?.docs?.source}}},Y.parameters={...Y.parameters,docs:{...Y.parameters?.docs,source:{originalSource:`{
  name: "Usage not available",
  args: {
    title: "Tasklist",
    conditions: [tasklistHealthy],
    ready: tasklistHealthy,
    pods: [pod("orders-tasklist-0", "pool-a-2")],
    usage: "unavailable",
  },
}`,...Y.parameters?.docs?.source}}},Z.parameters={...Z.parameters,docs:{...Z.parameters?.docs,source:{originalSource:`{
  name: "Component without pods",
  args: {
    title: "Access",
    subtitle: "Gateway access",
    conditions: [accessWaiting],
    ready: accessWaiting,
    pods: [],
    usage: [],
    podless: true,
  },
}`,...Z.parameters?.docs?.source}}}})))()}$();export{q as BrokersDegraded,Z as ComponentWithoutPods,J as EmbeddedOperateInTheGateway,Y as UsageNotAvailable,Q as __namedExportsOrder,U as default};