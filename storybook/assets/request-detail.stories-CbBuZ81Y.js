import{n as e}from"./rolldown-runtime-BFuRBzZv.js";import{a as t,o}from"./iframe-FF3k53g_.js";import{t as d}from"./jsx-runtime-CGaD2xCj.js";import{r,t as l}from"./not-read-D38qe2O2.js";import{a,c,i,n,o as w,s}from"./table-pG2VWDlG.js";import{n as ee,t as f}from"./age-XUuSX9sT.js";import{n as te,t as ne}from"./condition-list-CQC3owPj.js";import{r as re,t as ie}from"./status-chip-QH6rX_ki.js";import{n as ae,t as oe}from"./condition-badge-BDykuhn2.js";import{n as p,t as se}from"./values-BR1o7W76.js";import{a as m,t as ce}from"./deletion-choice-KYc6XvF0.js";import{a as h,o as g,s as le}from"./claim-tab-BpaYMlQE.js";import{n as ue,t as _}from"./detail-section-Pc02rG2Z.js";import{c as de,l as et,n as tt}from"./grants-CkYFX83n.js";import{a as nt,c as v,d as rt,f as it,i as y,l as at,m as ot,n as st,o as b,p as ct,r as x,s as S,t as C,u}from"./request-fixtures-DaGEKOi1.js";import{n as T,r as E}from"./component-card-BxrSpBGI.js";import{r as D,t as O}from"./grants-tab-Ao-J6G-E.js";function k({detail:e,unread:t,now:o}){let d=e=>t.includes(e),r=d(`PluginRegistration`),a=d(`Grant`),c=d(`PluginSection`),i=e.grants.length>0||a||c;return(0,R.jsxs)(`div`,{className:`flex flex-col gap-4`,children:[e.summary.length>0&&(0,R.jsxs)(_,{title:`Summary`,region:!0,children:[(0,R.jsx)(A,{rows:e.summary}),e.summaryTime&&(0,R.jsxs)(`p`,{className:`text-xs text-muted`,children:[`Updated `,f(e.summaryTime,o),` ago`]})]}),e.connected&&(0,R.jsx)(_,{title:`Connected`,region:!0,children:(0,R.jsx)(M,{refs:e.connected,unread:t})}),e.connectors&&(0,R.jsx)(_,{title:`Principal`,region:!0,children:(0,R.jsxs)(g,{children:[(0,R.jsx)(h,{label:`Principal`,children:(0,R.jsx)(`span`,{className:`font-mono text-xs break-all`,children:e.connectors.principal??`Not written yet`})}),(0,R.jsx)(h,{label:`ServiceAccount`,children:(0,R.jsx)(`span`,{className:`font-mono text-xs break-all`,children:e.connectors.serviceAccount??`Not set`})})]})}),i&&(0,R.jsxs)(_,{title:`Grants`,note:e.clusterGrants?`Every grant of the cluster`:void 0,region:!0,children:[(a||c)&&(0,R.jsx)(l,{kinds:[...a?[`Grant`]:[],...c?[`PluginSection`]:[]]}),r&&e.grants.length>0&&(0,R.jsx)(l,{kinds:[`PluginRegistration`]}),(0,R.jsx)(N,{grants:e.grants.filter(e=>r||!e.templateGone),withRequest:e.clusterGrants,unread:a,templatesUnread:r,now:o}),!r&&e.grants.some(e=>e.templateGone)&&(0,R.jsxs)(`div`,{className:`flex flex-col gap-2 border-t border-border pt-3`,children:[(0,R.jsx)(`p`,{className:`text-sm font-medium text-text`,children:`Grants of a template the registration no longer has`}),(0,R.jsx)(`p`,{className:`text-sm text-text-2`,children:`The role keeps the statement of each of these Grants until the controller of this registration deletes that Grant.`}),(0,R.jsx)(N,{grants:e.grants.filter(e=>e.templateGone),withRequest:e.clusterGrants,unread:a,templatesUnread:!1,now:o})]})]}),e.outputs.length>0&&(0,R.jsx)(_,{title:`Outputs`,region:!0,children:(0,R.jsx)(ut,{detail:e,unread:c||d(`CamundaClusterClaim`)})}),(e.inputs.length>0||r)&&(0,R.jsxs)(_,{title:`Inputs`,region:!0,children:[r&&(0,R.jsx)(l,{kinds:[`PluginRegistration`]}),e.inputs.length>0&&(0,R.jsx)(dt,{detail:e})]}),(e.usedBy.length>0||r)&&(0,R.jsxs)(_,{title:`Used by`,region:!0,children:[r&&(0,R.jsx)(l,{kinds:[`PluginRegistration`]}),e.usedBy.length>0&&(0,R.jsx)(`ul`,{className:`flex flex-wrap gap-1.5`,children:e.usedBy.map(e=>(0,R.jsx)(`li`,{className:`rounded border border-border px-2 py-0.5 text-sm text-text`,children:e},e))})]}),e.links.length>0&&(0,R.jsx)(_,{title:`Links`,region:!0,children:(0,R.jsx)(`ul`,{className:`flex flex-col gap-2`,children:e.links.map((e,t)=>(0,R.jsx)(`li`,{className:`text-sm`,children:`error`in e?(0,R.jsx)(L,{row:e}):(0,R.jsx)(`a`,{href:e.url,target:`_blank`,rel:`noreferrer`,className:`relative font-medium text-text underline underline-offset-4 hit-area hover:text-accent`,children:e.name})},t))})}),e.resources.length>0&&(0,R.jsx)(_,{title:`Resources`,region:!0,children:(0,R.jsx)(en,{detail:e,claimUnread:d(`CamundaClusterClaim`)})})]})}function A({rows:e}){let t=e.filter(e=>!p(e));return(0,R.jsxs)(R.Fragment,{children:[e.filter(p).map((e,t)=>(0,R.jsx)(`p`,{className:`text-sm text-bad`,children:e.error},t)),t.length>0&&(0,R.jsx)(`dl`,{className:`grid grid-cols-[max-content_1fr] gap-x-4 gap-y-2 text-sm`,children:t.map((e,t)=>(0,R.jsx)(j,{row:e},t))})]})}function j({row:e}){let o=e.severity===`Info`?void 0:e.severity,d=o===`Error`?`text-bad`:o===`Warning`?`text-warn`:``;return(0,R.jsxs)(R.Fragment,{children:[(0,R.jsx)(`dt`,{className:`text-muted`,children:e.label}),(0,R.jsxs)(`dd`,{className:t(`min-w-0 break-words`,d),children:[o&&(0,R.jsx)(T,{severity:o}),(0,R.jsx)(`span`,{className:t(`text-text`,d),children:e.value})]})]})}function M({refs:e,unread:t}){return(0,R.jsxs)(`table`,{className:`w-full text-sm`,children:[(0,R.jsx)(w,{children:(0,R.jsxs)(s,{children:[(0,R.jsx)(F,{children:`Kind`}),(0,R.jsx)(F,{children:`Name`}),(0,R.jsx)(F,{children:`Ready`})]})}),(0,R.jsx)(n,{children:e.map(e=>(0,R.jsxs)(s,{children:[(0,R.jsx)(P,{children:e.kind}),(0,R.jsx)(P,{mono:!0,children:e.name}),(0,R.jsx)(P,{children:t.includes(e.kind)?(0,R.jsx)(oe,{type:`Ready`,unknown:!0}):e.found?(0,R.jsx)(ie,{condition:e.ready}):(0,R.jsx)(`span`,{className:`text-warn`,children:`Not in the namespace`})})]},`${e.kind}/${e.name}`))})]})}function N({grants:e,withRequest:t,unread:o,templatesUnread:d,now:r}){return e.length===0?null:(0,R.jsx)(`ul`,{className:`flex flex-col divide-y divide-border`,children:e.map(e=>(0,R.jsxs)(`li`,{className:`flex min-w-0 flex-col gap-2 py-3 first:pt-0 last:pb-0`,children:[(0,R.jsx)(`span`,{className:`font-mono text-sm break-all text-text`,children:e.name}),(0,R.jsxs)(g,{children:[(0,R.jsx)(h,{label:`Template`,children:e.template||`-`}),t&&(0,R.jsx)(h,{label:`Request`,children:(0,R.jsx)(`span`,{className:`font-mono break-all`,children:e.request??`-`})})]}),!o&&!e.error&&(0,R.jsx)(lt,{grant:e,templatesUnread:d}),e.errors.map(e=>(0,R.jsx)(`p`,{className:`text-sm text-bad`,children:e},e)),e.statement!==void 0&&(0,R.jsx)(`pre`,{"aria-label":`Statement of ${e.name}`,tabIndex:0,className:`overflow-x-auto rounded-md bg-panel-2 p-3 text-xs outline-none focus-visible:ring-3 focus-visible:ring-ring/50`,children:(0,R.jsx)(`code`,{children:e.statement})}),o?(0,R.jsx)(O,{}):!e.error&&(0,R.jsx)(ne,{label:`Conditions of ${e.name}`,conditions:e.conditions,now:r})]},e.name))})}function lt({grant:e,templatesUnread:t}){switch(e.state){case`oldTemplate`:return e.templateGone||t?null:(0,R.jsx)(`p`,{className:`text-sm text-text-2`,children:tt.TemplateChanged});case`refused`:{let t=et(e);return t?(0,R.jsx)(`p`,{className:`text-sm text-warn`,children:t}):null}case`waiting`:return(0,R.jsx)(`p`,{className:`text-sm text-muted`,children:`Not applied yet.`});default:return null}}function ut({detail:e,unread:t}){return(0,R.jsxs)(`table`,{className:`w-full text-sm`,children:[(0,R.jsx)(w,{children:(0,R.jsxs)(s,{children:[(0,R.jsx)(F,{children:`Output`}),(0,R.jsx)(F,{children:`Value`}),(0,R.jsx)(F,{children:`Fills`})]})}),(0,R.jsx)(n,{children:e.outputs.map((e,o)=>`error`in e?(0,R.jsx)(I,{row:e,span:3},o):(0,R.jsxs)(s,{children:[(0,R.jsx)(P,{mono:!0,children:e.key}),(0,R.jsx)(P,{mono:!0,children:e.value}),(0,R.jsx)(P,{children:t?`Not known`:e.fills.length>0?e.fills.join(`, `):`No field`})]},e.key))})]})}function dt({detail:e}){return(0,R.jsxs)(`table`,{className:`w-full text-sm`,children:[(0,R.jsx)(w,{children:(0,R.jsxs)(s,{children:[(0,R.jsx)(F,{children:`Input`}),(0,R.jsx)(F,{children:`From`}),(0,R.jsx)(F,{children:`Value`})]})}),(0,R.jsx)(n,{children:e.inputs.map(e=>(0,R.jsxs)(s,{children:[(0,R.jsx)(P,{mono:!0,children:e.name}),(0,R.jsx)(P,{children:`${e.sectionLabel} / ${e.output}`}),(0,R.jsx)(P,{mono:e.value!==void 0,children:e.selected?e.value??`Waiting`:`The claim selects no option for ${e.sectionLabel}.`})]},e.name))})]})}function en({detail:e,claimUnread:t}){let o=t&&!e.deleting;return(0,R.jsxs)(R.Fragment,{children:[(0,R.jsx)(`p`,{className:`text-xs text-muted`,children:o?`Not known: the fleet manager has no current list of CamundaClusterClaim, so it cannot say what happens to each resource when the claim is deleted.`:e.controlled?`When the claim is deleted: ${ce[e.policy]}.`:`The claim does not control this request, so its deletion does not decide what happens to these resources.`}),(0,R.jsxs)(`table`,{className:`w-full text-sm`,children:[(0,R.jsx)(w,{children:(0,R.jsxs)(s,{children:[(0,R.jsx)(F,{children:`Kind`}),(0,R.jsx)(F,{children:`Name`}),(0,R.jsx)(F,{children:`ID`}),(0,R.jsx)(F,{children:`Location`}),(0,R.jsx)(F,{children:`Role`}),(0,R.jsx)(F,{children:`After the claim is deleted`})]})}),(0,R.jsx)(n,{children:e.resources.map((t,d)=>`error`in t?(0,R.jsx)(I,{row:t,span:6},d):(0,R.jsxs)(s,{children:[(0,R.jsx)(P,{children:t.kind}),(0,R.jsx)(P,{mono:!0,children:t.name}),(0,R.jsx)(P,{mono:!0,children:t.id??`-`}),(0,R.jsx)(P,{children:t.location??`-`}),(0,R.jsx)(P,{children:t.role??`-`}),(0,R.jsx)(P,{children:(t=>o?`Not known`:e.controlled?t??`-`:`Not controlled by this claim`)(t.fate)})]},`${t.kind}/${t.name}`))})]})]})}function P({mono:e=!1,children:o}){return(0,R.jsx)(i,{className:t(`align-top whitespace-normal wrap-anywhere`,e&&`font-mono text-xs`),children:o})}function F({children:e}){return(0,R.jsx)(a,{className:`h-auto py-2 align-bottom whitespace-normal`,children:e})}function I({row:e,span:t}){return(0,R.jsx)(s,{children:(0,R.jsx)(i,{colSpan:t,className:`whitespace-normal`,children:(0,R.jsx)(L,{row:e})})})}function L({row:e}){return(0,R.jsx)(`span`,{className:`text-sm text-bad`,children:e.error})}var R;function z(){return(z=e((()=>{R=d(),ee(),te(),m(),r(),re(),ae(),de(),D(),se(),c(),o(),le(),E(),ue()})))()}function B(e,t={}){let o=st(u,t.deletionPolicy),d=at.map(e=>t.request&&e.spec.section===t.request.spec.section?t.request:e),r=x(o,d);return ot({component:r.find(t=>t.section===e),claim:o,cluster:`orders`,sections:C,registrations:S,components:r,grants:t.grants??[],contracts:{SearchConfig:[nt(`orders-storage`)]}})}var V,H,U,W,G,K,q,J,Y,X,Z,Q;function $(){return($=e((()=>{z(),rt(),ct(),V=[y(`Applied`,`True`,`Healthy`),y(`MatchesTemplate`,`True`,`Healthy`),y(`Ready`,`True`,`Healthy`)],H={title:`cluster/RequestOverview`,component:k,args:{unread:[],now:it}},U={name:`Cloud identity with the grants of the cluster`,args:{detail:B(`cloud-identity`,{grants:[b(`orders-read`,`backup-storage`,V),b(`orders-key`,`encryption-key`)]})}},W={name:`Backup storage with a rejected grant`,args:{detail:B(`backup-storage`,{request:v(`backup-storage`,{summary:[{label:`Bucket`,value:`orders-backups`}],conditions:[y(`OutputsReady`,`True`,`Healthy`),y(`Ready`,`False`,`GrantRejected`,`Grant orders-read has Ready=False`)]}),grants:[b(`orders-read`,`backup-storage`,[y(`Applied`,`False`,`OverCeiling`,`s3:DeleteObject is not in the ceiling of the identity`),y(`MatchesTemplate`,`True`,`Healthy`),y(`Ready`,`False`,`OverCeiling`,`s3:DeleteObject is not in the ceiling of the identity`)])]})}},G={name:`A grant applied with the old template`,args:{detail:B(`backup-storage`,{grants:[b(`orders-read`,`backup-storage`,[y(`Applied`,`True`,`Healthy`),y(`MatchesTemplate`,`False`,`TemplateChanged`,`The fragment no longer matches its template`),y(`Ready`,`False`,`TemplateChanged`,`The fragment no longer matches its template`)])]})}},K={name:`Encryption key used by two sections`,args:{detail:B(`encryption-key`)}},q={name:`Connectors permissions`,args:{detail:B(`connectors-permissions`)}},J={name:`Access waiting for endpoints`,args:{detail:B(`access`,{request:v(`access`,{summary:[{label:`Host`,value:`Waiting for the Gateway`,severity:`Warning`}],conditions:[y(`OutputsReady`,`False`,`WaitingForEndpoints`),y(`Ready`,`False`,`WaitingForEndpoints`)]})})}},Y={name:`Existing search engine, connected`,args:{detail:B(`secondary-storage`)}},X={name:`Resources kept and deleted`,args:{detail:B(`backup-storage`,{deletionPolicy:`Orphan`})}},Z={name:`Grants and the claim not read`,args:{detail:B(`backup-storage`,{grants:[b(`orders-read`,`backup-storage`,V)]}),unread:[`Grant`,`CamundaClusterClaim`]}},Q=[`CloudIdentityWithGrants`,`BackupStorageWithARejectedGrant`,`GrantWithAnOldTemplate`,`EncryptionKeyUsedByTwoSections`,`ConnectorsPermissions`,`AccessWaitingForEndpoints`,`ExistingSecondaryStorageConnected`,`ResourcesKeptAndDeleted`,`NotRead`],U.parameters={...U.parameters,docs:{...U.parameters?.docs,source:{originalSource:`{
  name: "Cloud identity with the grants of the cluster",
  args: {
    detail: detailOf("cloud-identity", {
      grants: [
        fixtureGrant("orders-read", "backup-storage", ready),
        fixtureGrant("orders-key", "encryption-key"),
      ],
    }),
  },
}`,...U.parameters?.docs?.source}}},W.parameters={...W.parameters,docs:{...W.parameters?.docs,source:{originalSource:`{
  name: "Backup storage with a rejected grant",
  args: {
    detail: detailOf("backup-storage", {
      request: fixtureRequest("backup-storage", {
        summary: [{ label: "Bucket", value: "orders-backups" }],
        conditions: [
          fixtureCondition("OutputsReady", "True", "Healthy"),
          fixtureCondition(
            "Ready",
            "False",
            "GrantRejected",
            "Grant orders-read has Ready=False",
          ),
        ],
      }),
      grants: [
        fixtureGrant("orders-read", "backup-storage", [
          fixtureCondition(
            "Applied",
            "False",
            "OverCeiling",
            "s3:DeleteObject is not in the ceiling of the identity",
          ),
          fixtureCondition("MatchesTemplate", "True", "Healthy"),
          fixtureCondition(
            "Ready",
            "False",
            "OverCeiling",
            "s3:DeleteObject is not in the ceiling of the identity",
          ),
        ]),
      ],
    }),
  },
}`,...W.parameters?.docs?.source}}},G.parameters={...G.parameters,docs:{...G.parameters?.docs,source:{originalSource:`{
  name: "A grant applied with the old template",
  args: {
    detail: detailOf("backup-storage", {
      grants: [
        fixtureGrant("orders-read", "backup-storage", [
          fixtureCondition("Applied", "True", "Healthy"),
          fixtureCondition(
            "MatchesTemplate",
            "False",
            "TemplateChanged",
            "The fragment no longer matches its template",
          ),
          fixtureCondition(
            "Ready",
            "False",
            "TemplateChanged",
            "The fragment no longer matches its template",
          ),
        ]),
      ],
    }),
  },
}`,...G.parameters?.docs?.source}}},K.parameters={...K.parameters,docs:{...K.parameters?.docs,source:{originalSource:`{
  name: "Encryption key used by two sections",
  args: { detail: detailOf("encryption-key") },
}`,...K.parameters?.docs?.source}}},q.parameters={...q.parameters,docs:{...q.parameters?.docs,source:{originalSource:`{
  name: "Connectors permissions",
  args: { detail: detailOf("connectors-permissions") },
}`,...q.parameters?.docs?.source}}},J.parameters={...J.parameters,docs:{...J.parameters?.docs,source:{originalSource:`{
  name: "Access waiting for endpoints",
  args: {
    detail: detailOf("access", {
      request: fixtureRequest("access", {
        summary: [
          {
            label: "Host",
            value: "Waiting for the Gateway",
            severity: "Warning",
          },
        ],
        conditions: [
          fixtureCondition("OutputsReady", "False", "WaitingForEndpoints"),
          fixtureCondition("Ready", "False", "WaitingForEndpoints"),
        ],
      }),
    }),
  },
}`,...J.parameters?.docs?.source}}},Y.parameters={...Y.parameters,docs:{...Y.parameters?.docs,source:{originalSource:`{
  name: "Existing search engine, connected",
  args: { detail: detailOf("secondary-storage") },
}`,...Y.parameters?.docs?.source}}},X.parameters={...X.parameters,docs:{...X.parameters?.docs,source:{originalSource:`{
  name: "Resources kept and deleted",
  args: { detail: detailOf("backup-storage", { deletionPolicy: "Orphan" }) },
}`,...X.parameters?.docs?.source}}},Z.parameters={...Z.parameters,docs:{...Z.parameters?.docs,source:{originalSource:`{
  name: "Grants and the claim not read",
  args: {
    detail: detailOf("backup-storage", {
      grants: [fixtureGrant("orders-read", "backup-storage", ready)],
    }),
    unread: ["Grant", "CamundaClusterClaim"],
  },
}`,...Z.parameters?.docs?.source}}}})))()}$();export{J as AccessWaitingForEndpoints,W as BackupStorageWithARejectedGrant,U as CloudIdentityWithGrants,q as ConnectorsPermissions,K as EncryptionKeyUsedByTwoSections,Y as ExistingSecondaryStorageConnected,G as GrantWithAnOldTemplate,Z as NotRead,X as ResourcesKeptAndDeleted,Q as __namedExportsOrder,H as default};