import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";import{n,t as r}from"./data-table-DsGMFm22.js";import{n as i,t as a}from"./age-f6c5OgJq.js";import{n as o,t as s}from"./condition-badge-BXHrvfVC.js";import{n as c,s as l}from"./claim-tab-BpvZLBm1.js";import{i as u,l as d}from"./unread-K7aHi6-q.js";import{t as f}from"./use-clock-DsKrgeKH.js";import{i as p,l as m,o as h,t as g}from"./fixtures-DRdan-wN.js";import{i as _,n as v,r as y,t as b}from"./catalog-panel-DOK5AAtm.js";import{a as x,i as S,n as C,r as w}from"./groups-C6gGdroX.js";import{t as T}from"./sources-BHh05vzN.js";function E({groups:e,summary:t,charts:n,catalogError:r,sections:i,errors:a,stale:o=[],now:s}){let c=d({errors:a,stale:o}),l=c.includes(`PluginRegistration`);return(0,A.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[(0,A.jsxs)(`div`,{className:`flex flex-col gap-1`,children:[(0,A.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em]`,children:`Plugins`}),(0,A.jsx)(`p`,{className:`text-sm text-muted`,children:l?`Health not known`:`${t.healthy} healthy, ${t.notHealthy} not healthy`})]}),a.map(e=>(0,A.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`Could not read `,e.kind,`: `,e.message]},e.kind)),c.length>0&&(0,A.jsx)(`p`,{className:`text-sm text-muted`,children:`Not read: ${c.join(`, `)}. What needs them shows as not known.`}),e.map(e=>(0,A.jsx)(D,{group:e,now:s},e.section?.name??``)),(0,A.jsx)(b,{charts:n,sections:i,error:r,installedUnknown:l})]})}function D({group:e,now:t}){let n=e.section?.label??(e.unread?`Section not known`:`Not in a section`);return(0,A.jsxs)(c,{label:n,children:[e.section&&(0,A.jsx)(O,{section:e.section}),e.rows.length===0?(0,A.jsx)(`p`,{className:`text-sm text-muted`,children:e.unread?`Options not known`:`No option is installed for this section.`}):(0,A.jsx)(r,{label:`Options of ${n}`,toolbar:!1,columns:M,rows:e.rows.map(e=>({id:e.name,label:e.label,href:`/setup/plugins/${encodeURIComponent(e.name)}`,cells:k(e,t)}))})]})}function O({section:e}){return(0,A.jsxs)(`div`,{className:`flex flex-col gap-1 text-sm`,children:[e.fields.length===0?(0,A.jsx)(`p`,{children:`Fills no field`}):(0,A.jsx)(`ul`,{children:e.fields.map(e=>(0,A.jsx)(`li`,{children:C(e)},`${e.claimKind} ${e.kind} ${e.path}`))}),(0,A.jsx)(`p`,{className:`text-muted`,children:e.selection===`One`?`Pick one`:`Pick many`}),(0,A.jsx)(`p`,{className:`text-muted`,children:e.emptyOptionLabel?`Empty option: ${e.emptyOptionLabel}`:`No empty option`})]})}function k(e,t){return{option:(0,A.jsxs)(`span`,{className:`flex min-w-0 flex-col`,children:[(0,A.jsx)(`span`,{className:`font-medium`,children:e.label}),(0,A.jsx)(`span`,{className:`font-mono text-xs text-muted`,children:e.name})]}),controller:e.controller?[e.controller.name,e.controller.version].filter(Boolean).join(` `):`None`,mode:e.mode,accepted:(0,A.jsx)(s,{type:`Accepted`,condition:e.accepted,unknown:e.healthUnknown}),ready:(0,A.jsxs)(A.Fragment,{children:[(0,A.jsx)(s,{type:`Ready`,condition:e.ready,unknown:e.healthUnknown}),e.healthySince&&(0,A.jsx)(`time`,{dateTime:e.healthySince,className:`${j} mt-1`,children:`Healthy since ${a(e.healthySince,t)} ago`})]}),requests:e.requests?(0,A.jsxs)(A.Fragment,{children:[(0,A.jsx)(`span`,{children:e.requests.total}),e.requests.byEnvironment?e.requests.byEnvironment.map(e=>(0,A.jsx)(`span`,{className:j,children:`${e.environment} ${e.count}`},e.environment)):e.requests.total>0&&(0,A.jsx)(`span`,{className:j,children:`Environments not known`})]}):`Not known`,operatorVersions:e.operatorVersions??`Any`,orphan:e.orphan?`Supported`:`Not supported`}}var A,j,M;function N(){return(N=e((()=>{A=t(),l(),i(),n(),f(),u(),v(),o(),w(),T(),j=`block text-xs text-muted`,M=[{key:`option`,label:`Option`},{key:`controller`,label:`Controller`},{key:`mode`,label:`Mode`},{key:`accepted`,label:`Accepted`},{key:`ready`,label:`Ready`},{key:`requests`,label:`Requests`},{key:`operatorVersions`,label:`Operator versions`},{key:`orphan`,label:`Orphan`}],E.__docgenInfo={description:`RegistrationList is the Plugins page: the registrations in the groups of
their sections, the summary line, and the panel of the charts. While
PluginRegistration is read, charts are the charts that are not installed.
While it is not read, charts must not be empty when the catalog has a
chart. catalogError is the error of the read of the catalog. Each of
errors shows above the groups, and the groups stay. stale holds the kinds
whose watch is not fresh (freshKey), as
useRegistrationSources gives them. While PluginRegistration is not read,
the page shows no health count and no chart as not installed. now is the
time that "Healthy since" counts to.`,methods:[],displayName:`RegistrationList`,props:{groups:{required:!0,tsType:{name:`Array`,elements:[{name:`signature`,type:`object`,raw:`{
  section?: SectionHeader;
  rows: RegistrationRow[];
  unread?: boolean;
}`,signature:{properties:[{key:`section`,value:{name:`signature`,type:`object`,raw:`{
  name: string;
  label: string;
  selection: "One" | "Many";
  emptyOptionLabel?: string;
  fields: readonly SlotField[];
}`,signature:{properties:[{key:`name`,value:{name:`string`,required:!0}},{key:`label`,value:{name:`string`,required:!0}},{key:`selection`,value:{name:`union`,raw:`"One" | "Many"`,elements:[{name:`literal`,value:`"One"`},{name:`literal`,value:`"Many"`}],required:!0}},{key:`emptyOptionLabel`,value:{name:`string`,required:!1}},{key:`fields`,value:{name:`unknown`,required:!0}}]},required:!1}},{key:`rows`,value:{name:`Array`,elements:[{name:`signature`,type:`object`,raw:`{
  name: string;
  label: string;
  controller?: { name: string; version?: string };
  mode: "Default" | "Optional";
  accepted?: ConditionRow;
  ready?: ConditionRow;
  /**
   * healthUnknown is true while PluginRegistration is not read. accepted,
   * ready, and healthySince are then unset.
   */
  healthUnknown?: boolean;
  /** healthySince is lastTransitionTime of Ready while Ready is True. */
  healthySince?: string;
  /**
   * requests is unset while PluginRequest is not read, and byEnvironment
   * while Namespace or Environment is not read.
   */
  requests?: {
    total: number;
    byEnvironment?: { environment: string; count: number }[];
  };
  operatorVersions?: string;
  orphan: boolean;
}`,signature:{properties:[{key:`name`,value:{name:`string`,required:!0}},{key:`label`,value:{name:`string`,required:!0}},{key:`controller`,value:{name:`signature`,type:`object`,raw:`{ name: string; version?: string }`,signature:{properties:[{key:`name`,value:{name:`string`,required:!0}},{key:`version`,value:{name:`string`,required:!1}}]},required:!1}},{key:`mode`,value:{name:`union`,raw:`"Default" | "Optional"`,elements:[{name:`literal`,value:`"Default"`},{name:`literal`,value:`"Optional"`}],required:!0}},{key:`accepted`,value:{name:`ConditionRow`,required:!1}},{key:`ready`,value:{name:`ConditionRow`,required:!1}},{key:`healthUnknown`,value:{name:`boolean`,required:!1},description:`healthUnknown is true while PluginRegistration is not read. accepted,
ready, and healthySince are then unset.`},{key:`healthySince`,value:{name:`string`,required:!1},description:`healthySince is lastTransitionTime of Ready while Ready is True.`},{key:`requests`,value:{name:`signature`,type:`object`,raw:`{
  total: number;
  byEnvironment?: { environment: string; count: number }[];
}`,signature:{properties:[{key:`total`,value:{name:`number`,required:!0}},{key:`byEnvironment`,value:{name:`Array`,elements:[{name:`signature`,type:`object`,raw:`{ environment: string; count: number }`,signature:{properties:[{key:`environment`,value:{name:`string`,required:!0}},{key:`count`,value:{name:`number`,required:!0}}]}}],raw:`{ environment: string; count: number }[]`,required:!1}}]},required:!1},description:`requests is unset while PluginRequest is not read, and byEnvironment
while Namespace or Environment is not read.`},{key:`operatorVersions`,value:{name:`string`,required:!1}},{key:`orphan`,value:{name:`boolean`,required:!0}}]}}],raw:`RegistrationRow[]`,required:!0}},{key:`unread`,value:{name:`boolean`,required:!1}}]}}],raw:`RegistrationGroup[]`},description:``},summary:{required:!0,tsType:{name:`signature`,type:`object`,raw:`{ healthy: number; notHealthy: number }`,signature:{properties:[{key:`healthy`,value:{name:`number`,required:!0}},{key:`notHealthy`,value:{name:`number`,required:!0}}]}},description:``},charts:{required:!0,tsType:{name:`unknown`},description:``},catalogError:{required:!1,tsType:{name:`string`},description:``},sections:{required:!0,tsType:{name:`unknown`},description:``},errors:{required:!0,tsType:{name:`Array`,elements:[{name:`ReadError`}],raw:`ReadError[]`},description:``},stale:{required:!1,tsType:{name:`unknown`},description:``,defaultValue:{value:`[]`,computed:!1}},now:{required:!0,tsType:{name:`string`},description:``}}}})))()}var P,F,I,L,R,z,B,V,H,U,W,G,K;function q(){return(q=e((()=>{y(),p(),w(),N(),P=e=>({groups:S(e),summary:x(e.registrations),sections:e.sections}),F=(...e)=>{let t=m();return P({...t,registrations:[...t.registrations,...e]})},I={title:`setup/plugins/RegistrationList`,component:E,args:{...P(m()),charts:[],errors:[],now:`2026-11-13T09:00:00Z`}},L={name:`Built-in registrations`},R={name:`A registration that is not accepted and one that is not ready`,args:F(h(`rustfs`,{label:`RustFS bucket`,sections:[`backup-storage`],mode:`Default`,controller:{name:`rustfs`,version:`0.1.0`},operatorVersions:`>=0.3.0 <1.0.0`},[g(`Accepted`,`False`,`DefaultConflict`,`In section backup-storage, these registrations also have mode Default: s3-bucket`),g(`Ready`,`True`,`Healthy`)]),h(`aws-kms`,{label:`AWS KMS key`,sections:[`encryption-key`],controller:{name:`aws-kms`,version:`0.1.0`},deletionPolicies:[`Delete`]},[g(`Accepted`,`True`,`Healthy`),g(`Ready`,`False`,`CredentialsInvalid`,`The role cannot be assumed`)]))},z={name:`A registration in two sections`,args:F(h(`aws-identity`,{label:`AWS IAM role`,sections:[`cloud-identity`,`connectors-permissions`],controller:{name:`aws-identity`,version:`0.1.0`}},[g(`Accepted`,`True`,`Healthy`),g(`Ready`,`True`,`Healthy`)]))},B={name:`A registration whose section is gone`,args:F(h(`vault-transit`,{label:`Vault transit key`,sections:[`secret-store`],controller:{name:`vault-transit`,version:`0.2.0`}},[g(`Accepted`,`False`,`SectionMissing`,`These sections do not exist: secret-store`)]))},V={name:`With the catalog panel`,args:{charts:_.charts}},H={name:`The registrations cannot be read`,args:{...P({...m(),registrations:[],errors:[{kind:`PluginRegistration`,message:`forbidden`}]}),errors:[{kind:`PluginRegistration`,message:`forbidden`}],charts:_.charts}},U={name:`The registrations watch failed after the page loaded`,args:{...P({...m(),errors:[{kind:`PluginRegistration`,message:`watch closed`}]}),errors:[{kind:`PluginRegistration`,message:`watch closed`}],charts:_.charts}},W={name:`Sections, requests, and environments not read yet`,args:{...P({...m(),sections:[],stale:[`PluginSection`,`PluginRequest`,`Environment`]}),sections:[],stale:[`PluginSection`,`PluginRequest`,`Environment`]}},G={name:`The catalog cannot be read`,args:{catalogError:`reading catalog /app/catalog/official-plugins.json: ENOENT: no such file or directory`}},K=[`BuiltInRegistrations`,`NotAcceptedAndNotReady`,`InTwoSections`,`SectionGone`,`WithTheCatalogPanel`,`RegistrationsNotRead`,`RegistrationsWatchFailed`,`ListsNotAnswered`,`CatalogNotRead`],L.parameters={...L.parameters,docs:{...L.parameters?.docs,source:{originalSource:`{
  name: "Built-in registrations"
}`,...L.parameters?.docs?.source}}},R.parameters={...R.parameters,docs:{...R.parameters?.docs,source:{originalSource:`{
  name: "A registration that is not accepted and one that is not ready",
  args: withRegistrations(pluginRegistration("rustfs", {
    label: "RustFS bucket",
    sections: ["backup-storage"],
    mode: "Default",
    controller: {
      name: "rustfs",
      version: "0.1.0"
    },
    operatorVersions: ">=0.3.0 <1.0.0"
  }, [condition("Accepted", "False", "DefaultConflict", "In section backup-storage, these registrations also have mode Default: s3-bucket"), condition("Ready", "True", "Healthy")]), pluginRegistration("aws-kms", {
    label: "AWS KMS key",
    sections: ["encryption-key"],
    controller: {
      name: "aws-kms",
      version: "0.1.0"
    },
    deletionPolicies: ["Delete"]
  }, [condition("Accepted", "True", "Healthy"), condition("Ready", "False", "CredentialsInvalid", "The role cannot be assumed")]))
}`,...R.parameters?.docs?.source}}},z.parameters={...z.parameters,docs:{...z.parameters?.docs,source:{originalSource:`{
  name: "A registration in two sections",
  args: withRegistrations(pluginRegistration("aws-identity", {
    label: "AWS IAM role",
    sections: ["cloud-identity", "connectors-permissions"],
    controller: {
      name: "aws-identity",
      version: "0.1.0"
    }
  }, [condition("Accepted", "True", "Healthy"), condition("Ready", "True", "Healthy")]))
}`,...z.parameters?.docs?.source}}},B.parameters={...B.parameters,docs:{...B.parameters?.docs,source:{originalSource:`{
  name: "A registration whose section is gone",
  args: withRegistrations(pluginRegistration("vault-transit", {
    label: "Vault transit key",
    sections: ["secret-store"],
    controller: {
      name: "vault-transit",
      version: "0.2.0"
    }
  }, [condition("Accepted", "False", "SectionMissing", "These sections do not exist: secret-store")]))
}`,...B.parameters?.docs?.source}}},V.parameters={...V.parameters,docs:{...V.parameters?.docs,source:{originalSource:`{
  name: "With the catalog panel",
  args: {
    charts: catalog.charts as CatalogChart[]
  }
}`,...V.parameters?.docs?.source}}},H.parameters={...H.parameters,docs:{...H.parameters?.docs,source:{originalSource:`{
  name: "The registrations cannot be read",
  args: {
    ...listOf({
      ...registrationSources(),
      registrations: [],
      errors: [{
        kind: "PluginRegistration",
        message: "forbidden"
      }]
    }),
    errors: [{
      kind: "PluginRegistration",
      message: "forbidden"
    }],
    charts: catalog.charts as CatalogChart[]
  }
}`,...H.parameters?.docs?.source}}},U.parameters={...U.parameters,docs:{...U.parameters?.docs,source:{originalSource:`{
  name: "The registrations watch failed after the page loaded",
  args: {
    ...listOf({
      ...registrationSources(),
      errors: [{
        kind: "PluginRegistration",
        message: "watch closed"
      }]
    }),
    errors: [{
      kind: "PluginRegistration",
      message: "watch closed"
    }],
    charts: catalog.charts as CatalogChart[]
  }
}`,...U.parameters?.docs?.source}}},W.parameters={...W.parameters,docs:{...W.parameters?.docs,source:{originalSource:`{
  name: "Sections, requests, and environments not read yet",
  args: {
    ...listOf({
      ...registrationSources(),
      sections: [],
      stale: ["PluginSection", "PluginRequest", "Environment"]
    }),
    sections: [],
    stale: ["PluginSection", "PluginRequest", "Environment"]
  }
}`,...W.parameters?.docs?.source}}},G.parameters={...G.parameters,docs:{...G.parameters?.docs,source:{originalSource:`{
  name: "The catalog cannot be read",
  args: {
    catalogError: "reading catalog /app/catalog/official-plugins.json: ENOENT: no such file or directory"
  }
}`,...G.parameters?.docs?.source}}}})))()}q();export{L as BuiltInRegistrations,G as CatalogNotRead,z as InTwoSections,W as ListsNotAnswered,R as NotAcceptedAndNotReady,H as RegistrationsNotRead,U as RegistrationsWatchFailed,B as SectionGone,V as WithTheCatalogPanel,K as __namedExportsOrder,I as default};