import{n as e}from"./rolldown-runtime-BFuRBzZv.js";import{t}from"./react-CZ2p1054.js";import{t as a}from"./jsx-runtime-CGaD2xCj.js";import{t as r}from"./hooks-QfjbZh73.js";import{x}from"./labels-BCdMnIH1.js";import{n,t as o}from"./link-G6QJnJL-.js";import{t as s}from"./policy-DUBUUyf0.js";import{n as c,t as l}from"./precheck-line-09DsB10a.js";import{n as u,t as d}from"./progress-rows-vnmqCrBp.js";function f(e){return e===`True`||e===`False`||e===`Unknown`?{status:e}:void 0}var p;function m(){return(m=e((()=>{s(),p=[{id:`requests`,label:`Requests`,type:`RequestsReady`},{id:`cluster`,label:`Cluster`,type:`ClusterReady`},{id:`attachments`,label:`Attachments`,type:`AttachmentsReady`}]})))()}function h({name:e,namespace:t,claim:a,written:r=!1,sections:x,registrations:o,requests:s}){let c=(0,_.useId)(),u=a?.status?.conditions??[],m=u.find(e=>e.type===v),h=u.find(e=>e.type===y)?.status===`True`,i=`/fleet/clusters/${encodeURIComponent(t)}/${encodeURIComponent(e)}`;return(0,g.jsxs)(`section`,{"aria-labelledby":c,className:`flex max-w-3xl min-w-0 flex-col gap-4`,children:[(0,g.jsx)(`h2`,{id:c,className:`font-heading text-base font-semibold`,children:`Creating the cluster ${e}`}),(0,g.jsx)(d,{ready:m,rows:function(e,t,a,r){let x=e?.status;return[...(e?.spec.plugins??[]).map(({section:n,registration:o})=>{let s=x?.requests?.find(e=>e.section===n&&e.registration===o),c=a.find(e=>e.metadata.name===o)?.spec.label||o,l=r.find(t=>t.metadata.namespace===e?.metadata.namespace&&t.metadata.name===s?.name)?.status?.summary?.[0];return{id:`section:${n}/${o}`,label:t.find(e=>e.metadata.name===n)?.spec.label||n,detail:s?`${c}, ${s.name}`:c,...l&&{summary:`${l.label}: ${l.value}`},checks:[{label:`Outputs`,condition:f(s?.outputsReady)},{label:`Ready`,condition:f(s?.ready)}]}}),...p.map(({id:e,label:t,type:a})=>{let r=x?.conditions?.find(e=>e.type===a);return{id:e,label:t,...r?.message&&{summary:r.message},checks:[{label:`Ready`,condition:r&&{status:r.status,reason:r.reason,message:r.message}}]}})]}(a,x,o,s),done:a&&(0,g.jsxs)(`div`,{className:`flex flex-wrap gap-4`,children:[h&&(0,g.jsx)(n,{href:i,className:b,children:`Open the cluster page`}),!r&&(0,g.jsx)(n,{href:`${i}?tab=claim`,className:b,children:`Open the Claim tab`})]})}),a&&(0,g.jsx)(l,{claim:a})]})}var g,_,v,y,b;function i(){return(i=e((()=>{g=a(),o(),_=t(),c(),u(),m(),r(),x(),v=`Ready`,y=`ClusterReady`,b=`relative self-start text-sm text-info underline-offset-4 hit-area hover:underline`})))()}var S,C,w,T,E,D,O,k,A,j,M,N,P,F,I,L;function R(){return(R=e((()=>{i(),S=[{metadata:{name:`access`},spec:{label:`Access`,selection:`One`}},{metadata:{name:`secondary-storage`},spec:{label:`Secondary storage`,selection:`One`}},{metadata:{name:`encryption-key`},spec:{label:`Encryption key`,selection:`One`}}],C=[{metadata:{name:`gateway`},spec:{label:`Gateway`}},{metadata:{name:`search-server`},spec:{label:`New search server`}},{metadata:{name:`kms`},spec:{label:`KMS key`}}],w=[{section:`access`,registration:`gateway`},{section:`secondary-storage`,registration:`search-server`},{section:`encryption-key`,registration:`kms`}],T=(e,t,a,r)=>({type:e,status:t,reason:a,message:r,observedGeneration:1,lastTransitionTime:`2026-11-16T00:00:00Z`}),E=(e,t,a,r)=>({section:e,registration:t,name:`orders-${e}`,outputsReady:a,ready:r}),D=e=>({apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaClusterClaim`,metadata:{namespace:`team-a`,name:`orders`,generation:1},spec:{presetRef:`small`,plugins:w},...e&&{status:e}}),O=[{metadata:{namespace:`team-a`,name:`orders-access`},status:{summary:[{label:`Host`,value:`orders.team-a.example.com`}]}},{metadata:{namespace:`team-a`,name:`orders-secondary-storage`},status:{summary:[{label:`SearchServer`,value:`orders-search, Elasticsearch 9.2.4, Ready`}]}}],k={title:`create/ClusterProgressView`,component:h,args:{name:`orders`,namespace:`team-a`,sections:S,registrations:C,requests:[]}},A={name:`Every row pending`,args:{claim:D()}},j=`waiting for the outputs of encryption-key`,M={name:`Waiting for outputs`,args:{claim:D({conditions:[T(`Ready`,`False`,`PrerequisiteNotMet`,j),T(`RequestsReady`,`False`,`Blocked`,j)],requests:[E(`access`,`gateway`,`True`,`True`),E(`secondary-storage`,`search-server`,`True`,`True`),E(`encryption-key`,`kms`,`False`,`False`)]}),requests:O}},N={name:`Refused by the precheck`,args:{claim:D({conditions:[T(`Ready`,`False`,`NoEnvironment`,`the namespace team-a has no fleet.camunda.io/environment label`)]})}},P=`StorageAlreadyAttached: CamundaCluster "fleet-smoke/camundacluster-sample" already holds the backend`,F={name:`Cluster held at zero`,args:{claim:D({cluster:{name:`orders`},conditions:[T(`Ready`,`False`,`ClusterNotReady`,P),T(`RequestsReady`,`True`,`Ready`,`All requests are ready`),T(`ClusterReady`,`False`,`StorageAlreadyAttached`,P),T(`AttachmentsReady`,`True`,`Ready`,`No attachments`)],requests:[E(`access`,`gateway`,`True`,`True`),E(`secondary-storage`,`search-server`,`True`,`True`),E(`encryption-key`,`kms`,`True`,`True`)]}),requests:O}},I={name:`Ready with the cluster link`,args:{claim:D({cluster:{name:`orders`},conditions:[T(`Ready`,`True`,`Ready`,`The cluster is ready`),T(`RequestsReady`,`True`,`Ready`,`All requests are ready`),T(`ClusterReady`,`True`,`Ready`,`Ready: The cluster is ready`),T(`AttachmentsReady`,`True`,`Ready`,`No attachments`)],requests:[E(`access`,`gateway`,`True`,`True`),E(`secondary-storage`,`search-server`,`True`,`True`),E(`encryption-key`,`kms`,`True`,`True`)]}),requests:O}},L=[`EveryRowPending`,`WaitingForOutputs`,`RefusedByThePrecheck`,`ClusterHeldAtZero`,`ReadyWithTheClusterLink`],A.parameters={...A.parameters,docs:{...A.parameters?.docs,source:{originalSource:`{
  name: "Every row pending",
  args: { claim: claim() },
}`,...A.parameters?.docs?.source}}},M.parameters={...M.parameters,docs:{...M.parameters?.docs,source:{originalSource:`{
  name: "Waiting for outputs",
  args: {
    claim: claim({
      conditions: [
        condition("Ready", "False", "PrerequisiteNotMet", waiting),
        condition("RequestsReady", "False", "Blocked", waiting),
      ],
      requests: [
        entry("access", "gateway", "True", "True"),
        entry("secondary-storage", "search-server", "True", "True"),
        entry("encryption-key", "kms", "False", "False"),
      ],
    }),
    requests,
  },
}`,...M.parameters?.docs?.source}}},N.parameters={...N.parameters,docs:{...N.parameters?.docs,source:{originalSource:`{
  name: "Refused by the precheck",
  args: {
    claim: claim({
      conditions: [
        condition(
          "Ready",
          "False",
          "NoEnvironment",
          "the namespace team-a has no fleet.camunda.io/environment label",
        ),
      ],
    }),
  },
}`,...N.parameters?.docs?.source}}},F.parameters={...F.parameters,docs:{...F.parameters?.docs,source:{originalSource:`{
  name: "Cluster held at zero",
  args: {
    claim: claim({
      cluster: { name: "orders" },
      conditions: [
        condition("Ready", "False", "ClusterNotReady", held),
        condition("RequestsReady", "True", "Ready", "All requests are ready"),
        condition("ClusterReady", "False", "StorageAlreadyAttached", held),
        condition("AttachmentsReady", "True", "Ready", "No attachments"),
      ],
      requests: [
        entry("access", "gateway", "True", "True"),
        entry("secondary-storage", "search-server", "True", "True"),
        entry("encryption-key", "kms", "True", "True"),
      ],
    }),
    requests,
  },
}`,...F.parameters?.docs?.source}}},I.parameters={...I.parameters,docs:{...I.parameters?.docs,source:{originalSource:`{
  name: "Ready with the cluster link",
  args: {
    claim: claim({
      cluster: { name: "orders" },
      conditions: [
        condition("Ready", "True", "Ready", "The cluster is ready"),
        condition("RequestsReady", "True", "Ready", "All requests are ready"),
        condition(
          "ClusterReady",
          "True",
          "Ready",
          "Ready: The cluster is ready",
        ),
        condition("AttachmentsReady", "True", "Ready", "No attachments"),
      ],
      requests: [
        entry("access", "gateway", "True", "True"),
        entry("secondary-storage", "search-server", "True", "True"),
        entry("encryption-key", "kms", "True", "True"),
      ],
    }),
    requests,
  },
}`,...I.parameters?.docs?.source}}}})))()}R();export{F as ClusterHeldAtZero,A as EveryRowPending,I as ReadyWithTheClusterLink,N as RefusedByThePrecheck,M as WaitingForOutputs,L as __namedExportsOrder,k as default};