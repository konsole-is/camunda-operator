import{n as e}from"./rolldown-runtime-BFuRBzZv.js";import{a,o}from"./iframe-DRtlWABL.js";import{t}from"./jsx-runtime-CGaD2xCj.js";import{a as u,x}from"./labels-BCdMnIH1.js";import{a as S,i,n,t as l}from"./field-help-PyidtMsp.js";import{E,t as d}from"./merge-CVgTrgwv.js";import{m}from"./schema-ChwrS41d.js";import{t as p}from"./fields-EBXNsCzR.js";import{i as f,n as h,r,t as _}from"./field-state-DytNAOSb.js";import{i as v,r as y,t as b}from"./settings-BKmzcJ6m.js";import{a as g,c,i as C,n as w,o as T,s}from"./table-B6YtywWJ.js";function D({groups:e,docs:o,operatorVersion:t,cluster:u}){let x=e.every(e=>e.fields.length===0);return(0,O.jsx)(`section`,{"aria-label":`Settings`,className:`flex min-w-0 flex-col gap-6`,children:x?(0,O.jsx)(`p`,{className:`text-sm text-muted`,children:`No settings.`}):e.map(e=>(0,O.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-2`,children:[(0,O.jsx)(`h3`,{className:`font-heading text-sm font-semibold`,children:e.embedded?`${e.label} (embedded)`:e.label}),e.fields.length===0?(0,O.jsx)(`p`,{className:`text-sm text-muted`,children:`No settings.`}):(0,O.jsxs)(`table`,{"aria-label":`${e.label} settings`,className:`w-full text-sm`,children:[(0,O.jsx)(T,{children:(0,O.jsxs)(s,{className:_.row,children:[(0,O.jsx)(g,{children:`Field`}),(0,O.jsx)(g,{children:`Value`}),(0,O.jsx)(g,{className:_.stateHead,children:`State`})]})}),(0,O.jsx)(w,{children:e.fields.map(e=>(0,O.jsxs)(s,{className:_.row,children:[(0,O.jsx)(`th`,{scope:`row`,className:a(`px-2 py-2 text-left align-top font-normal`,_.field),children:(0,O.jsxs)(`span`,{className:`inline-flex items-center gap-1`,children:[(0,O.jsx)(`code`,{className:`text-text break-words`,children:e.label}),(0,O.jsx)(l,{label:e.label,doc:o[e.key],operatorVersion:t})]})}),(0,O.jsx)(C,{className:a(`max-w-80 align-top break-words whitespace-normal`,_.value),children:(0,O.jsx)(r,{value:e.value})}),(0,O.jsx)(C,{className:a(`align-top whitespace-normal`,_.state),children:(0,O.jsx)(h,{field:e,claimHref:function(e,a){return e.claimPath?b(a.namespace,a.name,e.claimPath):void 0}(e,u)})})]},e.key))})]})]},e.label))})}var O;function k(){return(k=e((()=>{O=t(),n(),f(),c(),o(),v()})))()}function A(e,a,o,t=!0){let x=E({cluster:N},M,a),S=m({cluster:{kind:`CamundaCluster`,metadata:{name:`orders`,namespace:`team-a`,labels:t?{[u]:`orders`}:{},managedFields:o},spec:a},merged:x,claim:{kind:`CamundaClusterClaim`,metadata:{name:`orders`,namespace:`team-a`},spec:{presetRef:`medium`,cluster:{zeebe:{replicas:5}},plugins:[{section:`volume-encryption`,registration:`aws-ebs-kms`}]}},sections:[{kind:`PluginSection`,metadata:{name:`volume-encryption`},spec:{label:`Volume encryption`,slot:`volumeEncryption`,appliesTo:[`CamundaClusterClaim`],selection:`One`}}],registrations:[]});return{groups:y(S,e,x.spec),docs:i(S),operatorVersion:`0.2.0`,cluster:{namespace:`team-a`,name:`orders`}}}var j,M,N,P,F,I,L,R,z;function B(){return(B=e((()=>{S(),p(),x(),d(),k(),v(),j=`CamundaClusterClaim/cluster/0b5c7a2e`,M={version:`8.9.23`},N={zeebe:{replicas:3,partitions:3,storageSize:`32Gi`},gateway:{replicas:2}},P=(e,a,o)=>({manager:e,time:o,fieldsV1:{"f:spec":a}}),F={title:`cluster/ComponentSettings`,component:D},I={name:`Brokers with a filled and a resized field`,args:A(`zeebe`,{zeebe:{replicas:5,storageClassName:`encrypted`,storageSize:`64Gi`},podLabels:{team:`orders`}},[P(j,{"f:zeebe":{"f:replicas":{},"f:storageClassName":{}}},`2026-10-01T00:00:00Z`),P(`pvc-autoresizer`,{"f:zeebe":{"f:storageSize":{}}},`2026-10-02T00:00:00Z`)])},L={name:`Gateway with embedded apps`,args:A(`gateway`,{gateway:{mode:`Standalone`},operate:{replicas:1,podLabels:{team:`orders`}},tasklist:{replicas:1}},[P(j,{"f:gateway":{"f:mode":{}},"f:operate":{"f:replicas":{},"f:podLabels":{"f:team":{}}},"f:tasklist":{"f:replicas":{}}},`2026-10-01T00:00:00Z`)])},R={name:`Not managed`,args:A(`zeebe`,{zeebe:{replicas:3,storageSize:`64Gi`}},[P(`kubectl-client-side-apply`,{"f:zeebe":{"f:replicas":{},"f:storageSize":{}}},`2026-10-01T00:00:00Z`)],!1)},z=[`BrokersWithAFilledAndAResizedField`,`GatewayWithEmbeddedApps`,`NotManaged`],I.parameters={...I.parameters,docs:{...I.parameters?.docs,source:{originalSource:`{
  name: "Brokers with a filled and a resized field",
  args: argsOf(
    "zeebe",
    {
      zeebe: {
        replicas: 5,
        storageClassName: "encrypted",
        storageSize: "64Gi",
      },
      podLabels: { team: "orders" },
    },
    [
      owned(
        CLAIM,
        { "f:zeebe": { "f:replicas": {}, "f:storageClassName": {} } },
        "2026-10-01T00:00:00Z",
      ),
      owned(
        "pvc-autoresizer",
        { "f:zeebe": { "f:storageSize": {} } },
        "2026-10-02T00:00:00Z",
      ),
    ],
  ),
}`,...I.parameters?.docs?.source}}},L.parameters={...L.parameters,docs:{...L.parameters?.docs,source:{originalSource:`{
  name: "Gateway with embedded apps",
  args: argsOf(
    "gateway",
    {
      gateway: { mode: "Standalone" },
      operate: { replicas: 1, podLabels: { team: "orders" } },
      tasklist: { replicas: 1 },
    },
    [
      owned(
        CLAIM,
        {
          "f:gateway": { "f:mode": {} },
          "f:operate": {
            "f:replicas": {},
            "f:podLabels": { "f:team": {} },
          },
          "f:tasklist": { "f:replicas": {} },
        },
        "2026-10-01T00:00:00Z",
      ),
    ],
  ),
}`,...L.parameters?.docs?.source}}},R.parameters={...R.parameters,docs:{...R.parameters?.docs,source:{originalSource:`{
  name: "Not managed",
  args: argsOf(
    "zeebe",
    { zeebe: { replicas: 3, storageSize: "64Gi" } },
    [
      owned(
        "kubectl-client-side-apply",
        { "f:zeebe": { "f:replicas": {}, "f:storageSize": {} } },
        "2026-10-01T00:00:00Z",
      ),
    ],
    false,
  ),
}`,...R.parameters?.docs?.source}}}})))()}B();export{I as BrokersWithAFilledAndAResizedField,L as GatewayWithEmbeddedApps,R as NotManaged,z as __namedExportsOrder,F as default};