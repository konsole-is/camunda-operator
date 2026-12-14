import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./react-DZrhAQ_7.js";import{t as i}from"./jsx-runtime-CndCZlyt.js";import{x as a}from"./labels-B2zybmgY.js";import{y as o}from"./release-DdCUtL1h.js";import{t as s}from"./policy-V7ZYMUzC.js";import{a as c,i as l,t as u}from"./draft-Dle7PZUx.js";import{a as d,i as f,n as p,r as m}from"./storage-DYWdMZW3.js";import{a as h,n as g}from"./deletion-choice-B8pRVm1z.js";import{n as _,t as v}from"./wizard-stepper-CMmcWLwl.js";import{n as y,o as b}from"./fixtures-B5ttys68.js";import{n as x,t as S}from"./use-create-flow-D2EONG-I.js";import{n as C,t as w}from"./section-cards-DEejpTBm.js";function T({draft:e,views:t,registrations:n,sections:r,context:i,hosts:a,conflicts:s,onSection:c,deletion:u,onDeletion:d}){let f=l(e);return(0,D.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-8`,children:[t.map(t=>{let l=e.storage&&Object.hasOwn(e.storage,t.name),u=l?e.storage[t.name]:[],d=u.flatMap(e=>{let t=n.find(t=>t.metadata.name===e.registration),a=t&&o(t,f,r,i);return a?[a]:[]});return(0,D.jsx)(E,{view:t,defaultValue:l?u:void 0,notes:d,hosts:t.name===`access`?a:[],conflicts:t.name===`access`?s:[],onChange:(e,n)=>c(t.name,e,n)},t.name)}),(0,D.jsx)(g,{subject:`cluster`,choice:u,onChange:d})]})}function E({view:e,defaultValue:t,notes:n,hosts:r,conflicts:i,onChange:a}){let o=JSON.stringify(e),s=(0,O.useMemo)(()=>JSON.parse(o),[o]),c=s.selection===`Many`||s.required||!s.emptyOptionLabel;return(0,D.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-3`,children:[(0,D.jsx)(w,{section:s,defaultValue:t,onChange:a}),s.options.length===0&&c&&(0,D.jsx)(`p`,{className:`text-sm text-muted`,children:`Your admin allows no option here.`}),n.map(e=>(0,D.jsx)(`p`,{className:`text-sm text-text-2`,children:e},e)),r.length>0&&(0,D.jsxs)(`div`,{className:`text-xs text-muted`,children:[(0,D.jsx)(`p`,{children:`The cluster gets these hosts:`}),(0,D.jsx)(`ul`,{className:`font-mono text-text-2`,children:r.map(e=>(0,D.jsx)(`li`,{children:e.host},e.parameter))})]}),i.length>0&&(0,D.jsx)(`ul`,{role:`alert`,className:`flex flex-col gap-0.5 text-xs text-bad`,children:i.map(e=>(0,D.jsx)(`li`,{children:e},e))})]})}var D,O;function k(){return(k=e((()=>{D=i(),O=r(),C(),c(),a(),s(),h()})))()}function A(e,t){return{apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginSection`,metadata:{name:e},spec:{appliesTo:[`CamundaClusterClaim`],selection:`One`,...t}}}function j(e,t,n={status:`True`,message:``}){return{apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginRegistration`,metadata:{name:e},spec:{sections:[],mode:`Optional`,deletionPolicies:[`Delete`],serviceAccount:{name:e,namespace:`plugins`},...t},status:{conditions:[{type:`Accepted`,status:`True`,reason:`Valid`,message:``,lastTransitionTime:`2026-11-10T00:00:00Z`},{type:`Ready`,status:n.status,reason:n.status===`True`?`Healthy`:`CredentialsExpired`,message:n.message,lastTransitionTime:`2026-11-10T00:00:00Z`}]}}}function M(e,t){return{apiVersion:`providers.camunda.io/v1`,kind:`ElasticsearchClusterPreset`,metadata:{name:e},spec:{cluster:t}}}function N(e,t){return{apiVersion:`core.camunda.io/v1`,kind:`SearchServerClass`,metadata:{name:e},spec:{controller:`camunda.io/eck`,sizes:t},status:{conditions:[{type:`Accepted`,status:`True`,reason:`Accepted`,message:``,lastTransitionTime:`2026-11-10T00:00:00Z`}]}}}function P({sections:e,registrations:t,environment:n,objects:r={},initial:i,onSection:a,onDeletion:o}){let s={environment:n,sections:e,registrations:t,objects:r},[c,l]=(0,I.useState)({}),m=x({steps:u.filter(e=>e.id===`storage`).map(e=>({...e,check:e=>f(e,s,c,[])})),initial:i});return(0,F.jsx)(v,{steps:u.map(e=>({...e,errors:e.id===`storage`?m.errors.storage:void 0})),current:`storage`,children:(0,F.jsx)(T,{draft:m.draft,views:d(m.draft,s),registrations:t,sections:e,context:{environment:n,objects:r},hosts:[],conflicts:[],onSection:(e,t,n)=>{a(e,t,n),m.set([`storage`,e],t),l(t=>({...t,[e]:n}))},deletion:p(m.draft,s),onDeletion:e=>{o(e),m.set([`claim`,`spec`,`deletionPolicy`],e)}})})}var F,I,L,R,z,B,V,H,U,W,G,K,q,J;function Y(){return(Y=e((()=>{n(),F=i(),I=r(),_(),c(),m(),k(),y(),S(),t(),{fn:L}=__STORYBOOK_MODULE_TEST__,R=[A(`encryption-key`,{label:`Encryption key`,description:`The key that encrypts the volumes and the backups.`,order:20,emptyOptionLabel:`No key of my own`}),A(`volume-encryption`,{label:`Volume encryption`,description:`How the volumes of the cluster are encrypted.`,order:30,emptyOptionLabel:`Default encryption of the cluster`}),A(`backup-storage`,{label:`Backup storage`,description:`Where the backups of the cluster go.`,order:40,emptyOptionLabel:`No backups`}),A(`secondary-storage`,{label:`Secondary storage`,description:`Where Operate, Tasklist, and Optimize read their data.`,order:50}),A(`access`,{label:`Access`,description:`How users and clients reach the cluster or the management plane from outside.`,order:60,emptyOptionLabel:`No access from outside`})],z={name:`camunda-operator`,version:`0.4.0`},B=[j(`key-service`,{label:`Key from the key service`,description:`A key for each cluster, in the key service of the cloud.`,sections:[`encryption-key`]}),j(`encrypted-volumes`,{label:`Volumes with my key`,description:`A storage class that encrypts each volume with the key.`,sections:[`volume-encryption`],inputs:[{name:`keyRef`,from:`encryption-key/keyRef`,required:!0}]}),j(`bucket`,{label:`Bucket for each cluster`,description:`A bucket of its own, with a retention rule.`,sections:[`backup-storage`],parameters:{type:`object`,properties:{retentionDays:{type:`integer`,title:`Retention in days`,minimum:1,maximum:365}}}}),j(`archive-bucket`,{label:`Archive bucket`,description:`A bucket in the archive tier.`,sections:[`backup-storage`]},{status:`False`,message:`The credentials of the plugin expired.`}),j(`external-search`,{label:`External Elasticsearch`,description:`An Elasticsearch cluster that runs outside Kubernetes.`,sections:[`secondary-storage`]}),j(`search-server`,{label:`New search server`,description:`Runs a search server of a search server class for the cluster.`,sections:[`secondary-storage`],controller:z,parameters:{type:`object`,required:[`class`,`releaseRef`],properties:{class:{type:`string`,title:`Class`,minLength:1},releaseRef:{type:`string`,title:`Release`},overrides:{type:`object`,title:`Overrides`,properties:{size:{type:`object`,title:`Size`},instances:{type:`integer`,title:`Instances`,minimum:1},storageSize:{type:`string`,title:`Storage size`}}}}},inputs:[{name:`objectStorageConfig`,from:`backup-storage/objectStorageConfig`}]}),j(`elasticsearch`,{label:`New Elasticsearch cluster`,description:`Runs an Elasticsearch cluster for the cluster, from an Elasticsearch cluster preset.`,sections:[`secondary-storage`],controller:z,parameters:{type:`object`,properties:{preset:{type:`string`,title:`Preset`},releaseRef:{type:`string`,title:`Release`},overrides:{type:`object`,title:`Overrides`}}},inputs:[{name:`objectStorageConfig`,from:`backup-storage/objectStorageConfig`}]}),j(`gateway`,{label:`Gateway`,description:`A host for each cluster on the shared gateway.`,sections:[`access`],parameterValues:{hostnamePattern:`{name}.{namespace}.example.com`}})],V={title:`create/ClusterStorageStep`,component:P,args:{sections:R,registrations:B,initial:{environment:`prod`,namespace:{kind:`existing`,name:`team-orders`},claim:{metadata:{name:`search`},spec:{presetRef:`medium`}}},onSection:L(),onDeletion:L()},render:e=>(0,F.jsx)(P,{...e},JSON.stringify(e))},H={name:`Options with an unavailable one and a required section`,args:{environment:{...b,spec:{...b.spec,sections:{"encryption-key":{allowed:[`key-service`]},"volume-encryption":{allowed:[`encrypted-volumes`]},"backup-storage":{allowed:[`archive-bucket`,`bucket`],default:`archive-bucket`},"secondary-storage":{allowed:[`external-search`],required:!0},access:{allowed:[`gateway`],default:`gateway`}},parameters:{bucket:{retentionDays:{claimEditable:!0}}}}}}},U={name:`Elasticsearch preset cards`,args:{sections:R.filter(e=>[`backup-storage`,`secondary-storage`].includes(e.metadata.name??``)),environment:{...b,spec:{...b.spec,sections:{"backup-storage":{allowed:[`bucket`]},"secondary-storage":{allowed:[`elasticsearch`],default:`elasticsearch`,required:!0}},presets:{elasticsearchCluster:[`search-small`,`search-ha`]},parameters:{elasticsearch:{preset:{claimEditable:!0}}}}},objects:{ElasticsearchClusterPreset:[M(`search-small`,{replicas:1,resources:{requests:{cpu:`1`,memory:`4Gi`}},storageSize:`50Gi`}),M(`search-ha`,{replicas:3,resources:{requests:{cpu:`2`,memory:`8Gi`}},storageSize:`200Gi`})]}}},W={...b,spec:{...b.spec,sections:{"backup-storage":{allowed:[`bucket`]},"secondary-storage":{allowed:[`search-server`],default:`search-server`,required:!0}},parameters:{"search-server":{class:{claimEditable:!0},overrides:{claimEditable:!0}}},searchServerClasses:[`eck`]}},G=N(`eck`,[{name:`small`,description:`For development.`,size:{resources:{requests:{cpu:`1`,memory:`4Gi`}}}},{name:`large`,description:`For production.`,size:{resources:{requests:{cpu:`4`,memory:`16Gi`}}}}]),K={name:`Search server with size offers`,args:{sections:R.filter(e=>[`backup-storage`,`secondary-storage`].includes(e.metadata.name??``)),environment:W,objects:{SearchServerClass:[G]}}},q={name:`Search server with a claim name that is too long`,args:{sections:R.filter(e=>[`backup-storage`,`secondary-storage`].includes(e.metadata.name??``)),environment:W,objects:{SearchServerClass:[G]},initial:{environment:`prod`,namespace:{kind:`existing`,name:`team-orders`},claim:{metadata:{name:`orders-search-for-the-eu-team-1`},spec:{presetRef:`medium`}}}}},J=[`OptionsWithAnUnavailableOneAndARequiredSection`,`ElasticsearchPresetCards`,`SearchServerWithSizeOffers`,`SearchServerLongClaimName`],H.parameters={...H.parameters,docs:{...H.parameters?.docs,source:{originalSource:`{
  name: "Options with an unavailable one and a required section",
  args: {
    environment: {
      ...production,
      spec: {
        ...production.spec,
        sections: {
          "encryption-key": { allowed: ["key-service"] },
          "volume-encryption": { allowed: ["encrypted-volumes"] },
          "backup-storage": {
            allowed: ["archive-bucket", "bucket"],
            default: "archive-bucket",
          },
          "secondary-storage": {
            allowed: ["external-search"],
            required: true,
          },
          access: { allowed: ["gateway"], default: "gateway" },
        },
        parameters: { bucket: { retentionDays: { claimEditable: true } } },
      },
    },
  },
}`,...H.parameters?.docs?.source}}},U.parameters={...U.parameters,docs:{...U.parameters?.docs,source:{originalSource:`{
  name: "Elasticsearch preset cards",
  args: {
    sections: storageSections.filter((s) =>
      ["backup-storage", "secondary-storage"].includes(s.metadata.name ?? ""),
    ),
    environment: {
      ...production,
      spec: {
        ...production.spec,
        sections: {
          "backup-storage": { allowed: ["bucket"] },
          "secondary-storage": {
            allowed: ["elasticsearch"],
            default: "elasticsearch",
            required: true,
          },
        },
        presets: { elasticsearchCluster: ["search-small", "search-ha"] },
        parameters: { elasticsearch: { preset: { claimEditable: true } } },
      },
    },
    objects: {
      ElasticsearchClusterPreset: [
        searchPreset("search-small", {
          replicas: 1,
          resources: { requests: { cpu: "1", memory: "4Gi" } },
          storageSize: "50Gi",
        }),
        searchPreset("search-ha", {
          replicas: 3,
          resources: { requests: { cpu: "2", memory: "8Gi" } },
          storageSize: "200Gi",
        }),
      ],
    },
  },
}`,...U.parameters?.docs?.source}}},K.parameters={...K.parameters,docs:{...K.parameters?.docs,source:{originalSource:`{
  name: "Search server with size offers",
  args: {
    sections: storageSections.filter((s) =>
      ["backup-storage", "secondary-storage"].includes(s.metadata.name ?? ""),
    ),
    environment: searchServerEnvironment,
    objects: { SearchServerClass: [eck] },
  },
}`,...K.parameters?.docs?.source}}},q.parameters={...q.parameters,docs:{...q.parameters?.docs,source:{originalSource:`{
  name: "Search server with a claim name that is too long",
  args: {
    sections: storageSections.filter((s) =>
      ["backup-storage", "secondary-storage"].includes(s.metadata.name ?? ""),
    ),
    environment: searchServerEnvironment,
    objects: { SearchServerClass: [eck] },
    initial: {
      environment: "prod",
      namespace: { kind: "existing", name: "team-orders" },
      claim: {
        metadata: { name: "orders-search-for-the-eu-team-1" },
        spec: { presetRef: "medium" },
      },
    },
  },
}`,...q.parameters?.docs?.source}}}})))()}Y();export{U as ElasticsearchPresetCards,H as OptionsWithAnUnavailableOneAndARequiredSection,q as SearchServerLongClaimName,K as SearchServerWithSizeOffers,J as __namedExportsOrder,V as default};