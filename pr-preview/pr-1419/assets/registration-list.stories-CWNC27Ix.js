import{n as e}from"./rolldown-runtime-BFuRBzZv.js";import{t}from"./jsx-runtime-CGaD2xCj.js";import{n,t as y}from"./data-table--soxqt7U.js";import{n as d,t as x}from"./age-XUuSX9sT.js";import{n as h,t as m}from"./condition-badge-DUHG6pKa.js";import{n as u,s}from"./claim-tab-BHEU7XzB.js";import{c,i}from"./unread-ByNnYbew.js";import{t as f}from"./use-clock-CYaQFl_u.js";import{i as p,l,o,t as g}from"./fixtures-DhLR75Ep.js";import{i as _,n as v,r,t as b}from"./catalog-panel-Be1WC7dm.js";import{a,i as S,n as C,r as w}from"./groups-BxFKbJTn.js";import{t as T}from"./sources-WTLC82j2.js";function E({groups:e,summary:t,charts:n,catalogError:y,sections:d,errors:x,stale:h=[],now:m}){let u=c({errors:x,stale:h}),s=u.includes(`PluginRegistration`);return(0,k.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[(0,k.jsxs)(`div`,{className:`flex flex-col gap-1`,children:[(0,k.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em]`,children:`Plugins`}),(0,k.jsx)(`p`,{className:`text-sm text-muted`,children:s?`Health not known`:`${t.healthy} healthy, ${t.notHealthy} not healthy`})]}),x.map(e=>(0,k.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`Could not read `,e.kind,`: `,e.message]},e.kind)),u.length>0&&(0,k.jsx)(`p`,{className:`text-sm text-muted`,children:`Not read: ${u.join(`, `)}. What needs them shows as not known.`}),e.map(e=>(0,k.jsx)(D,{group:e,now:m},e.section?.name??``)),(0,k.jsx)(b,{charts:n,sections:d,error:y,installedUnknown:s})]})}function D({group:e,now:t}){let n=e.section?.label??(e.unread?`Section not known`:`Not in a section`);return(0,k.jsxs)(u,{label:n,children:[e.section&&(0,k.jsx)(O,{section:e.section}),e.rows.length===0?(0,k.jsx)(`p`,{className:`text-sm text-muted`,children:e.unread?`Options not known`:`No option is installed for this section.`}):(0,k.jsx)(y,{label:`Options of ${n}`,toolbar:!1,columns:j,rows:e.rows.map(e=>({id:e.name,label:e.label,href:`/setup/plugins/${encodeURIComponent(e.name)}`,cells:function(e,t){return{option:(0,k.jsxs)(`span`,{className:`flex min-w-0 flex-col`,children:[(0,k.jsx)(`span`,{className:`font-medium`,children:e.label}),(0,k.jsx)(`span`,{className:`font-mono text-xs text-muted`,children:e.name})]}),controller:e.controller?[e.controller.name,e.controller.version].filter(Boolean).join(` `):`None`,mode:e.mode,accepted:(0,k.jsx)(m,{type:`Accepted`,condition:e.accepted,unknown:e.healthUnknown}),ready:(0,k.jsxs)(k.Fragment,{children:[(0,k.jsx)(m,{type:`Ready`,condition:e.ready,unknown:e.healthUnknown}),e.healthySince&&(0,k.jsx)(`time`,{dateTime:e.healthySince,className:`${A} mt-1`,children:`Healthy since ${x(e.healthySince,t)} ago`})]}),requests:e.requests?(0,k.jsxs)(k.Fragment,{children:[(0,k.jsx)(`span`,{children:e.requests.total}),e.requests.byEnvironment?e.requests.byEnvironment.map(e=>(0,k.jsx)(`span`,{className:A,children:`${e.environment} ${e.count}`},e.environment)):e.requests.total>0&&(0,k.jsx)(`span`,{className:A,children:`Environments not known`})]}):`Not known`,operatorVersions:e.operatorVersions??`Any`,orphan:e.orphan?`Supported`:`Not supported`}}(e,t)}))})]})}function O({section:e}){return(0,k.jsxs)(`div`,{className:`flex flex-col gap-1 text-sm`,children:[e.fields.length===0?(0,k.jsx)(`p`,{children:`Fills no field`}):(0,k.jsx)(`ul`,{children:e.fields.map(e=>(0,k.jsx)(`li`,{children:C(e)},`${e.claimKind} ${e.kind} ${e.path}`))}),(0,k.jsx)(`p`,{className:`text-muted`,children:e.selection===`One`?`Pick one`:`Pick many`}),(0,k.jsx)(`p`,{className:`text-muted`,children:e.emptyOptionLabel?`Empty option: ${e.emptyOptionLabel}`:`No empty option`})]})}var k,A,j;function M(){return(M=e((()=>{k=t(),s(),d(),n(),f(),i(),v(),h(),w(),T(),A=`block text-xs text-muted`,j=[{key:`option`,label:`Option`},{key:`controller`,label:`Controller`},{key:`mode`,label:`Mode`},{key:`accepted`,label:`Accepted`},{key:`ready`,label:`Ready`},{key:`requests`,label:`Requests`},{key:`operatorVersions`,label:`Operator versions`},{key:`orphan`,label:`Orphan`}]})))()}var N,P,F,I,L,R,z,B,V,H,U,W,G;function K(){return(K=e((()=>{r(),p(),w(),M(),N=e=>({groups:S(e),summary:a(e.registrations),sections:e.sections}),P=(...e)=>{let t=l();return N({...t,registrations:[...t.registrations,...e]})},F={title:`setup/plugins/RegistrationList`,component:E,args:{...N(l()),charts:[],errors:[],now:`2026-11-13T09:00:00Z`}},I={name:`Built-in registrations`},L={name:`A registration that is not accepted and one that is not ready`,args:P(o(`rustfs`,{label:`RustFS bucket`,sections:[`backup-storage`],mode:`Default`,controller:{name:`rustfs`,version:`0.1.0`},operatorVersions:`>=0.3.0 <1.0.0`},[g(`Accepted`,`False`,`DefaultConflict`,`In section backup-storage, these registrations also have mode Default: s3-bucket`),g(`Ready`,`True`,`Healthy`)]),o(`aws-kms`,{label:`AWS KMS key`,sections:[`encryption-key`],controller:{name:`aws-kms`,version:`0.1.0`},deletionPolicies:[`Delete`]},[g(`Accepted`,`True`,`Healthy`),g(`Ready`,`False`,`CredentialsInvalid`,`The role cannot be assumed`)]))},R={name:`A registration in two sections`,args:P(o(`aws-identity`,{label:`AWS IAM role`,sections:[`cloud-identity`,`connectors-permissions`],controller:{name:`aws-identity`,version:`0.1.0`}},[g(`Accepted`,`True`,`Healthy`),g(`Ready`,`True`,`Healthy`)]))},z={name:`A registration whose section is gone`,args:P(o(`vault-transit`,{label:`Vault transit key`,sections:[`secret-store`],controller:{name:`vault-transit`,version:`0.2.0`}},[g(`Accepted`,`False`,`SectionMissing`,`These sections do not exist: secret-store`)]))},B={name:`With the catalog panel`,args:{charts:_.charts}},V={name:`The registrations cannot be read`,args:{...N({...l(),registrations:[],errors:[{kind:`PluginRegistration`,message:`forbidden`}]}),errors:[{kind:`PluginRegistration`,message:`forbidden`}],charts:_.charts}},H={name:`The registrations watch failed after the page loaded`,args:{...N({...l(),errors:[{kind:`PluginRegistration`,message:`watch closed`}]}),errors:[{kind:`PluginRegistration`,message:`watch closed`}],charts:_.charts}},U={name:`Sections, requests, and environments not read yet`,args:{...N({...l(),sections:[],stale:[`PluginSection`,`PluginRequest`,`Environment`]}),sections:[],stale:[`PluginSection`,`PluginRequest`,`Environment`]}},W={name:`The catalog cannot be read`,args:{catalogError:`reading catalog /app/catalog/official-plugins.json: ENOENT: no such file or directory`}},G=[`BuiltInRegistrations`,`NotAcceptedAndNotReady`,`InTwoSections`,`SectionGone`,`WithTheCatalogPanel`,`RegistrationsNotRead`,`RegistrationsWatchFailed`,`ListsNotAnswered`,`CatalogNotRead`],I.parameters={...I.parameters,docs:{...I.parameters?.docs,source:{originalSource:`{ name: "Built-in registrations" }`,...I.parameters?.docs?.source}}},L.parameters={...L.parameters,docs:{...L.parameters?.docs,source:{originalSource:`{
  name: "A registration that is not accepted and one that is not ready",
  args: withRegistrations(
    pluginRegistration(
      "rustfs",
      {
        label: "RustFS bucket",
        sections: ["backup-storage"],
        mode: "Default",
        controller: { name: "rustfs", version: "0.1.0" },
        operatorVersions: ">=0.3.0 <1.0.0",
      },
      [
        condition(
          "Accepted",
          "False",
          "DefaultConflict",
          "In section backup-storage, these registrations also have mode Default: s3-bucket",
        ),
        condition("Ready", "True", "Healthy"),
      ],
    ),
    pluginRegistration(
      "aws-kms",
      {
        label: "AWS KMS key",
        sections: ["encryption-key"],
        controller: { name: "aws-kms", version: "0.1.0" },
        deletionPolicies: ["Delete"],
      },
      [
        condition("Accepted", "True", "Healthy"),
        condition(
          "Ready",
          "False",
          "CredentialsInvalid",
          "The role cannot be assumed",
        ),
      ],
    ),
  ),
}`,...L.parameters?.docs?.source}}},R.parameters={...R.parameters,docs:{...R.parameters?.docs,source:{originalSource:`{
  name: "A registration in two sections",
  args: withRegistrations(
    pluginRegistration(
      "aws-identity",
      {
        label: "AWS IAM role",
        sections: ["cloud-identity", "connectors-permissions"],
        controller: { name: "aws-identity", version: "0.1.0" },
      },
      [
        condition("Accepted", "True", "Healthy"),
        condition("Ready", "True", "Healthy"),
      ],
    ),
  ),
}`,...R.parameters?.docs?.source}}},z.parameters={...z.parameters,docs:{...z.parameters?.docs,source:{originalSource:`{
  name: "A registration whose section is gone",
  args: withRegistrations(
    pluginRegistration(
      "vault-transit",
      {
        label: "Vault transit key",
        sections: ["secret-store"],
        controller: { name: "vault-transit", version: "0.2.0" },
      },
      [
        condition(
          "Accepted",
          "False",
          "SectionMissing",
          "These sections do not exist: secret-store",
        ),
      ],
    ),
  ),
}`,...z.parameters?.docs?.source}}},B.parameters={...B.parameters,docs:{...B.parameters?.docs,source:{originalSource:`{
  name: "With the catalog panel",
  args: { charts: catalog.charts as CatalogChart[] },
}`,...B.parameters?.docs?.source}}},V.parameters={...V.parameters,docs:{...V.parameters?.docs,source:{originalSource:`{
  name: "The registrations cannot be read",
  args: {
    ...listOf({
      ...registrationSources(),
      registrations: [],
      errors: [{ kind: "PluginRegistration", message: "forbidden" }],
    }),
    errors: [{ kind: "PluginRegistration", message: "forbidden" }],
    charts: catalog.charts as CatalogChart[],
  },
}`,...V.parameters?.docs?.source}}},H.parameters={...H.parameters,docs:{...H.parameters?.docs,source:{originalSource:`{
  name: "The registrations watch failed after the page loaded",
  args: {
    ...listOf({
      ...registrationSources(),
      errors: [{ kind: "PluginRegistration", message: "watch closed" }],
    }),
    errors: [{ kind: "PluginRegistration", message: "watch closed" }],
    charts: catalog.charts as CatalogChart[],
  },
}`,...H.parameters?.docs?.source}}},U.parameters={...U.parameters,docs:{...U.parameters?.docs,source:{originalSource:`{
  name: "Sections, requests, and environments not read yet",
  args: {
    ...listOf({
      ...registrationSources(),
      sections: [],
      stale: ["PluginSection", "PluginRequest", "Environment"],
    }),
    sections: [],
    stale: ["PluginSection", "PluginRequest", "Environment"],
  },
}`,...U.parameters?.docs?.source}}},W.parameters={...W.parameters,docs:{...W.parameters?.docs,source:{originalSource:`{
  name: "The catalog cannot be read",
  args: {
    catalogError:
      "reading catalog /app/catalog/official-plugins.json: ENOENT: no such file or directory",
  },
}`,...W.parameters?.docs?.source}}}})))()}K();export{I as BuiltInRegistrations,W as CatalogNotRead,R as InTwoSections,U as ListsNotAnswered,L as NotAcceptedAndNotReady,V as RegistrationsNotRead,H as RegistrationsWatchFailed,z as SectionGone,B as WithTheCatalogPanel,G as __namedExportsOrder,F as default};