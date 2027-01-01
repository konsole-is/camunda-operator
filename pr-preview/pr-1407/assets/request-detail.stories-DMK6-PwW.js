import{n as e}from"./rolldown-runtime-BFuRBzZv.js";import{a as t,o}from"./iframe-B19R_ouI.js";import{t as y}from"./jsx-runtime-CGaD2xCj.js";import{n,r}from"./component-card-BOb5zUbk.js";import{r as l,t as f}from"./not-read-D38qe2O2.js";import{a,c as ee,i,n as E,o as d,s}from"./table-xUhP2LZc.js";import{n as te,t as S}from"./age-XUuSX9sT.js";import{n as ne,t as re}from"./condition-list-CvnUZlpN.js";import{r as ie,t as ae}from"./status-chip-BxwH7rAk.js";import{n as oe,t as se}from"./condition-badge-Bl3LCIK7.js";import{n as m,t as h}from"./values-BP8uEyM0.js";import{a as ce,t as le}from"./deletion-choice-BSjpqLmd.js";import{a as g,o as _,s as ue}from"./claim-tab-BcUpPBUz.js";import{n as de,t as v}from"./detail-section-BImOhEIM.js";import{c as et,l as tt,n as nt}from"./grants-DKPq5Gzx.js";import{a as rt,c,d as it,f as at,i as b,l as ot,m as st,n as ct,o as x,p,r as C,s as w,t as T,u}from"./request-fixtures-BeNGoB4C.js";import{r as D,t as O}from"./grants-tab-B-AM9jfi.js";function k({detail:e,unread:t,now:o}){let y=e=>t.includes(e),n=y(`PluginRegistration`),r=y(`Grant`),l=y(`PluginSection`),a=e.grants.length>0||r||l;return(0,R.jsxs)(`div`,{className:`flex flex-col gap-4`,children:[e.summary.length>0&&(0,R.jsxs)(v,{title:`Summary`,region:!0,children:[(0,R.jsx)(A,{rows:e.summary}),e.summaryTime&&(0,R.jsxs)(`p`,{className:`text-xs text-muted`,children:[`Updated `,S(e.summaryTime,o),` ago`]})]}),e.connected&&(0,R.jsx)(v,{title:`Connected`,region:!0,children:(0,R.jsx)(M,{refs:e.connected,unread:t})}),e.connectors&&(0,R.jsx)(v,{title:`Principal`,region:!0,children:(0,R.jsxs)(_,{children:[(0,R.jsx)(g,{label:`Principal`,children:(0,R.jsx)(`span`,{className:`font-mono text-xs break-all`,children:e.connectors.principal??`Not written yet`})}),(0,R.jsx)(g,{label:`ServiceAccount`,children:(0,R.jsx)(`span`,{className:`font-mono text-xs break-all`,children:e.connectors.serviceAccount??`Not set`})})]})}),a&&(0,R.jsxs)(v,{title:`Grants`,note:e.clusterGrants?`Every grant of the cluster`:void 0,region:!0,children:[(r||l)&&(0,R.jsx)(f,{kinds:[...r?[`Grant`]:[],...l?[`PluginSection`]:[]]}),n&&e.grants.length>0&&(0,R.jsx)(f,{kinds:[`PluginRegistration`]}),(0,R.jsx)(N,{grants:e.grants.filter(e=>n||!e.templateGone),withRequest:e.clusterGrants,unread:r,templatesUnread:n,now:o}),!n&&e.grants.some(e=>e.templateGone)&&(0,R.jsxs)(`div`,{className:`flex flex-col gap-2 border-t border-border pt-3`,children:[(0,R.jsx)(`p`,{className:`text-sm font-medium text-text`,children:`Grants of a template the registration no longer has`}),(0,R.jsx)(`p`,{className:`text-sm text-text-2`,children:`The role keeps the statement of each of these Grants until the controller of this registration deletes that Grant.`}),(0,R.jsx)(N,{grants:e.grants.filter(e=>e.templateGone),withRequest:e.clusterGrants,unread:r,templatesUnread:!1,now:o})]})]}),e.outputs.length>0&&(0,R.jsx)(v,{title:`Outputs`,region:!0,children:(0,R.jsx)(ut,{detail:e,unread:l||y(`CamundaClusterClaim`)})}),(e.inputs.length>0||n)&&(0,R.jsxs)(v,{title:`Inputs`,region:!0,children:[n&&(0,R.jsx)(f,{kinds:[`PluginRegistration`]}),e.inputs.length>0&&(0,R.jsx)(dt,{detail:e})]}),(e.usedBy.length>0||n)&&(0,R.jsxs)(v,{title:`Used by`,region:!0,children:[n&&(0,R.jsx)(f,{kinds:[`PluginRegistration`]}),e.usedBy.length>0&&(0,R.jsx)(`ul`,{className:`flex flex-wrap gap-1.5`,children:e.usedBy.map(e=>(0,R.jsx)(`li`,{className:`rounded border border-border px-2 py-0.5 text-sm text-text`,children:e},e))})]}),e.links.length>0&&(0,R.jsx)(v,{title:`Links`,region:!0,children:(0,R.jsx)(`ul`,{className:`flex flex-col gap-2`,children:e.links.map((e,t)=>(0,R.jsx)(`li`,{className:`text-sm`,children:`error`in e?(0,R.jsx)(L,{row:e}):(0,R.jsx)(`a`,{href:e.url,target:`_blank`,rel:`noreferrer`,className:`relative font-medium text-text underline underline-offset-4 hit-area hover:text-accent`,children:e.name})},t))})}),e.resources.length>0&&(0,R.jsx)(v,{title:`Resources`,region:!0,children:(0,R.jsx)(en,{detail:e,claimUnread:y(`CamundaClusterClaim`)})})]})}function A({rows:e}){let t=e.filter(e=>!m(e));return(0,R.jsxs)(R.Fragment,{children:[e.filter(m).map((e,t)=>(0,R.jsx)(`p`,{className:`text-sm text-bad`,children:e.error},t)),t.length>0&&(0,R.jsx)(`dl`,{className:`grid grid-cols-[max-content_1fr] gap-x-4 gap-y-2 text-sm`,children:t.map((e,t)=>(0,R.jsx)(j,{row:e},t))})]})}function j({row:e}){let o=e.severity===`Info`?void 0:e.severity,y=o===`Error`?`text-bad`:o===`Warning`?`text-warn`:``;return(0,R.jsxs)(R.Fragment,{children:[(0,R.jsx)(`dt`,{className:`text-muted`,children:e.label}),(0,R.jsxs)(`dd`,{className:t(`min-w-0 break-words`,y),children:[o&&(0,R.jsx)(n,{severity:o}),(0,R.jsx)(`span`,{className:t(`text-text`,y),children:e.value})]})]})}function M({refs:e,unread:t}){return(0,R.jsxs)(`table`,{className:`w-full text-sm`,children:[(0,R.jsx)(d,{children:(0,R.jsxs)(s,{children:[(0,R.jsx)(F,{children:`Kind`}),(0,R.jsx)(F,{children:`Name`}),(0,R.jsx)(F,{children:`Ready`})]})}),(0,R.jsx)(E,{children:e.map(e=>(0,R.jsxs)(s,{children:[(0,R.jsx)(P,{children:e.kind}),(0,R.jsx)(P,{mono:!0,children:e.name}),(0,R.jsx)(P,{children:t.includes(e.kind)?(0,R.jsx)(se,{type:`Ready`,unknown:!0}):e.found?(0,R.jsx)(ae,{condition:e.ready}):(0,R.jsx)(`span`,{className:`text-warn`,children:`Not in the namespace`})})]},`${e.kind}/${e.name}`))})]})}function N({grants:e,withRequest:t,unread:o,templatesUnread:y,now:n}){return e.length===0?null:(0,R.jsx)(`ul`,{className:`flex flex-col divide-y divide-border`,children:e.map(e=>(0,R.jsxs)(`li`,{className:`flex min-w-0 flex-col gap-2 py-3 first:pt-0 last:pb-0`,children:[(0,R.jsx)(`span`,{className:`font-mono text-sm break-all text-text`,children:e.name}),(0,R.jsxs)(_,{children:[(0,R.jsx)(g,{label:`Template`,children:e.template||`-`}),t&&(0,R.jsx)(g,{label:`Request`,children:(0,R.jsx)(`span`,{className:`font-mono break-all`,children:e.request??`-`})})]}),!o&&!e.error&&(0,R.jsx)(lt,{grant:e,templatesUnread:y}),e.errors.map(e=>(0,R.jsx)(`p`,{className:`text-sm text-bad`,children:e},e)),e.statement!==void 0&&(0,R.jsx)(`pre`,{"aria-label":`Statement of ${e.name}`,tabIndex:0,className:`overflow-x-auto rounded-md bg-panel-2 p-3 text-xs outline-none focus-visible:ring-3 focus-visible:ring-ring/50`,children:(0,R.jsx)(`code`,{children:e.statement})}),o?(0,R.jsx)(O,{}):!e.error&&(0,R.jsx)(re,{label:`Conditions of ${e.name}`,conditions:e.conditions,now:n})]},e.name))})}function lt({grant:e,templatesUnread:t}){switch(e.state){case`oldTemplate`:return e.templateGone||t?null:(0,R.jsx)(`p`,{className:`text-sm text-text-2`,children:nt.TemplateChanged});case`refused`:{let t=tt(e);return t?(0,R.jsx)(`p`,{className:`text-sm text-warn`,children:t}):null}case`waiting`:return(0,R.jsx)(`p`,{className:`text-sm text-muted`,children:`Not applied yet.`});default:return null}}function ut({detail:e,unread:t}){return(0,R.jsxs)(`table`,{className:`w-full text-sm`,children:[(0,R.jsx)(d,{children:(0,R.jsxs)(s,{children:[(0,R.jsx)(F,{children:`Output`}),(0,R.jsx)(F,{children:`Value`}),(0,R.jsx)(F,{children:`Fills`})]})}),(0,R.jsx)(E,{children:e.outputs.map((e,o)=>`error`in e?(0,R.jsx)(I,{row:e,span:3},o):(0,R.jsxs)(s,{children:[(0,R.jsx)(P,{mono:!0,children:e.key}),(0,R.jsx)(P,{mono:!0,children:e.value}),(0,R.jsx)(P,{children:t?`Not known`:e.fills.length>0?e.fills.join(`, `):`No field`})]},e.key))})]})}function dt({detail:e}){return(0,R.jsxs)(`table`,{className:`w-full text-sm`,children:[(0,R.jsx)(d,{children:(0,R.jsxs)(s,{children:[(0,R.jsx)(F,{children:`Input`}),(0,R.jsx)(F,{children:`From`}),(0,R.jsx)(F,{children:`Value`})]})}),(0,R.jsx)(E,{children:e.inputs.map(e=>(0,R.jsxs)(s,{children:[(0,R.jsx)(P,{mono:!0,children:e.name}),(0,R.jsx)(P,{children:`${e.sectionLabel} / ${e.output}`}),(0,R.jsx)(P,{mono:e.value!==void 0,children:e.selected?e.value??`Waiting`:`The claim selects no option for ${e.sectionLabel}.`})]},e.name))})]})}function en({detail:e,claimUnread:t}){let o=t&&!e.deleting;return(0,R.jsxs)(R.Fragment,{children:[(0,R.jsx)(`p`,{className:`text-xs text-muted`,children:o?`Not known: the fleet manager has no current list of CamundaClusterClaim, so it cannot say what happens to each resource when the claim is deleted.`:e.controlled?`When the claim is deleted: ${le[e.policy]}.`:`The claim does not control this request, so its deletion does not decide what happens to these resources.`}),(0,R.jsxs)(`table`,{className:`w-full text-sm`,children:[(0,R.jsx)(d,{children:(0,R.jsxs)(s,{children:[(0,R.jsx)(F,{children:`Kind`}),(0,R.jsx)(F,{children:`Name`}),(0,R.jsx)(F,{children:`ID`}),(0,R.jsx)(F,{children:`Location`}),(0,R.jsx)(F,{children:`Role`}),(0,R.jsx)(F,{children:`After the claim is deleted`})]})}),(0,R.jsx)(E,{children:e.resources.map((t,y)=>`error`in t?(0,R.jsx)(I,{row:t,span:6},y):(0,R.jsxs)(s,{children:[(0,R.jsx)(P,{children:t.kind}),(0,R.jsx)(P,{mono:!0,children:t.name}),(0,R.jsx)(P,{mono:!0,children:t.id??`-`}),(0,R.jsx)(P,{children:t.location??`-`}),(0,R.jsx)(P,{children:t.role??`-`}),(0,R.jsx)(P,{children:(t=>o?`Not known`:e.controlled?t??`-`:`Not controlled by this claim`)(t.fate)})]},`${t.kind}/${t.name}`))})]})]})}function P({mono:e=!1,children:o}){return(0,R.jsx)(i,{className:t(`align-top whitespace-normal wrap-anywhere`,e&&`font-mono text-xs`),children:o})}function F({children:e}){return(0,R.jsx)(a,{className:`h-auto py-2 align-bottom whitespace-normal`,children:e})}function I({row:e,span:t}){return(0,R.jsx)(s,{children:(0,R.jsx)(i,{colSpan:t,className:`whitespace-normal`,children:(0,R.jsx)(L,{row:e})})})}function L({row:e}){return(0,R.jsx)(`span`,{className:`text-sm text-bad`,children:e.error})}var R;function z(){return(z=e((()=>{R=y(),te(),ne(),ce(),l(),ie(),oe(),et(),D(),h(),ee(),o(),ue(),r(),de()})))()}function B(e,t={}){let o=ct(u,t.deletionPolicy),y=ot.map(e=>t.request&&e.spec.section===t.request.spec.section?t.request:e),n=C(o,y);return st({component:n.find(t=>t.section===e),claim:o,cluster:`orders`,sections:T,registrations:w,components:n,grants:t.grants??[],contracts:{SearchConfig:[rt(`orders-storage`)]}})}var V,H,U,W,G,K,q,J,Y,X,Z,Q;function $(){return($=e((()=>{z(),it(),p(),V=[b(`Applied`,`True`,`Healthy`),b(`MatchesTemplate`,`True`,`Healthy`),b(`Ready`,`True`,`Healthy`)],H={title:`cluster/RequestOverview`,component:k,args:{unread:[],now:at}},U={name:`Cloud identity with the grants of the cluster`,args:{detail:B(`cloud-identity`,{grants:[x(`orders-read`,`backup-storage`,V),x(`orders-key`,`encryption-key`)]})}},W={name:`Backup storage with a rejected grant`,args:{detail:B(`backup-storage`,{request:c(`backup-storage`,{summary:[{label:`Bucket`,value:`orders-backups`}],conditions:[b(`OutputsReady`,`True`,`Healthy`),b(`Ready`,`False`,`GrantRejected`,`Grant orders-read has Ready=False`)]}),grants:[x(`orders-read`,`backup-storage`,[b(`Applied`,`False`,`OverCeiling`,`s3:DeleteObject is not in the ceiling of the identity`),b(`MatchesTemplate`,`True`,`Healthy`),b(`Ready`,`False`,`OverCeiling`,`s3:DeleteObject is not in the ceiling of the identity`)])]})}},G={name:`A grant applied with the old template`,args:{detail:B(`backup-storage`,{grants:[x(`orders-read`,`backup-storage`,[b(`Applied`,`True`,`Healthy`),b(`MatchesTemplate`,`False`,`TemplateChanged`,`The fragment no longer matches its template`),b(`Ready`,`False`,`TemplateChanged`,`The fragment no longer matches its template`)])]})}},K={name:`Encryption key used by two sections`,args:{detail:B(`encryption-key`)}},q={name:`Connectors permissions`,args:{detail:B(`connectors-permissions`)}},J={name:`Access waiting for endpoints`,args:{detail:B(`access`,{request:c(`access`,{summary:[{label:`Host`,value:`Waiting for the Gateway`,severity:`Warning`}],conditions:[b(`OutputsReady`,`False`,`WaitingForEndpoints`),b(`Ready`,`False`,`WaitingForEndpoints`)]})})}},Y={name:`Existing search engine, connected`,args:{detail:B(`secondary-storage`)}},X={name:`Resources kept and deleted`,args:{detail:B(`backup-storage`,{deletionPolicy:`Orphan`})}},Z={name:`Grants and the claim not read`,args:{detail:B(`backup-storage`,{grants:[x(`orders-read`,`backup-storage`,V)]}),unread:[`Grant`,`CamundaClusterClaim`]}},Q=[`CloudIdentityWithGrants`,`BackupStorageWithARejectedGrant`,`GrantWithAnOldTemplate`,`EncryptionKeyUsedByTwoSections`,`ConnectorsPermissions`,`AccessWaitingForEndpoints`,`ExistingSecondaryStorageConnected`,`ResourcesKeptAndDeleted`,`NotRead`],U.parameters={...U.parameters,docs:{...U.parameters?.docs,source:{originalSource:`{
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