import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";import{n,t as r}from"./component-detail-DlA8SJv3.js";import{a as i,i as a,n as o,r as s,s as c,t as l}from"./fixtures-Dr1JTW37.js";import{n as u,t as d}from"./partition-table-M5Vqa5GM.js";var f,p,m,h,g,_,v,y,b,x,S;function C(){return(C=e((()=>{f=t(),n(),s(),u(),p={title:`cluster/ComponentDetail`,component:r,args:{now:a}},m={type:`ZeebeReady`,status:`False`,reason:`Degraded`,message:`2 of 3 pods ready`,lastTransitionTime:`2026-10-30T11:52:00Z`},h={type:`OperateReady`,status:`True`,reason:`Disabled`,message:``,lastTransitionTime:`2026-10-29T08:00:00Z`},g={type:`TasklistReady`,status:`True`,reason:`Healthy`,message:``,lastTransitionTime:`2026-10-29T08:00:00Z`},_={name:`Brokers degraded`,args:{title:`Brokers`,conditions:[m],ready:m,pods:l,usage:[c(`orders-zeebe-0`,.8,2.6),c(`orders-zeebe-1`,1.1,3.1)],children:(0,f.jsx)(d,{partitions:o})}},v={name:`Embedded Operate in the gateway`,args:{title:`Operate`,subtitle:`Embedded in Gateway`,conditions:[h],ready:h,pods:[i(`orders-gateway-0`,`pool-a-1`)],usage:[c(`orders-gateway-0`,.3,1.2)]}},y={name:`Usage not available`,args:{title:`Tasklist`,conditions:[g],ready:g,pods:[i(`orders-tasklist-0`,`pool-a-2`)],usage:`unavailable`}},b={type:`Ready`,status:`False`,reason:`WaitingForEndpoints`,message:`The gateway has no address yet`,lastTransitionTime:`2026-10-30T11:58:00Z`},x={name:`Component without pods`,args:{title:`Access`,subtitle:`Gateway access`,conditions:[b],ready:b,pods:[],usage:[],podless:!0}},S=[`BrokersDegraded`,`EmbeddedOperateInTheGateway`,`UsageNotAvailable`,`ComponentWithoutPods`],_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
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
}`,..._.parameters?.docs?.source}}},v.parameters={...v.parameters,docs:{...v.parameters?.docs,source:{originalSource:`{
  name: "Embedded Operate in the gateway",
  args: {
    title: "Operate",
    subtitle: "Embedded in Gateway",
    conditions: [operateDisabled],
    ready: operateDisabled,
    pods: [pod("orders-gateway-0", "pool-a-1")],
    usage: [usage("orders-gateway-0", 0.3, 1.2)],
  },
}`,...v.parameters?.docs?.source}}},y.parameters={...y.parameters,docs:{...y.parameters?.docs,source:{originalSource:`{
  name: "Usage not available",
  args: {
    title: "Tasklist",
    conditions: [tasklistHealthy],
    ready: tasklistHealthy,
    pods: [pod("orders-tasklist-0", "pool-a-2")],
    usage: "unavailable",
  },
}`,...y.parameters?.docs?.source}}},x.parameters={...x.parameters,docs:{...x.parameters?.docs,source:{originalSource:`{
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
}`,...x.parameters?.docs?.source}}}})))()}C();export{_ as BrokersDegraded,x as ComponentWithoutPods,v as EmbeddedOperateInTheGateway,y as UsageNotAvailable,S as __namedExportsOrder,p as default};