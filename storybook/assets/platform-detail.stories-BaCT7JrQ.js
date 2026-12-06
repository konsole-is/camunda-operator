import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./react-DZrhAQ_7.js";import{t as n}from"./jsx-runtime-CndCZlyt.js";import{n as r,t as ee}from"./circle-exclamation-point-jpEoxFxv.js";import{a as te,t as i}from"./merge-psC106W-.js";import{r as a,t as ne}from"./typed-confirm-BYqa2QED.js";import{n as re,r as o,t as ie}from"./not-read-C3y41HUw.js";import{n as s,r as ae,t as oe}from"./toast-yBFdJUUs.js";import{n as c,t as l}from"./status-chip-DJksXK3U.js";import{n as u,t as se}from"./change-review-DmIsjffO.js";import{n as d,t as ce}from"./change-bar-CyFs09Kl.js";import"./claim-edit-SRGCVeiW.js";import{i as f,l as p,r as le}from"./unread-K7aHi6-q.js";import{n as m}from"./cluster-edit-BW54gG_l.js";import{a as ue,o as de,r as fe,t as h}from"./usage-BfKVrkWY.js";import{i as g,n as _,r as v}from"./namespaced-secret-ref-picker-KXd3lRkS.js";import{o as y,t as b}from"./form-parts-ChuPuowy.js";import{n as pe,t as x}from"./use-setup-editor-CbuC0DBW.js";import{a as me,c as S,d as he,n as C,o as ge,r as _e,s as w,t as ve,u as T}from"./auth-section-CLyYE9hQ.js";import{i as E,n as D,r as O,t as k}from"./fixtures-BHk_K5MN.js";import{n as A,t as j}from"./images-section-FN8AsmdT.js";import{a as M,c as N,d as P,i as F,l as ye,n as I,o as be,r as xe,u as Se}from"./model-o5VM5Its.js";import{t as Ce}from"./sources-C7SBwggp.js";import{n as we,t as Te}from"./users-section-BQ5v1VzH.js";function L({sources:e,imagesTable:t,name:n,mode:r,actions:i}){let a=e.platformConfigs.find(e=>e.metadata.name===n),[o,s]=(0,z.useState)(!1),c=pe({live:a,isNew:!1,listed:e.platformConfigs.map(e=>e.metadata.name??``),draftOf:w,listHref:xe,hrefOf:be}),{base:u,draft:d,reviewing:f,locked:m,trackInput:h}=c,{toast:g,show:_,dismiss:v}=ae(),y=P(n,e),x=ye(e),S=de(n,e,x)??ue(le(e,fe)),C=ge(d),E=_e(T(w(u)),T(d)),D=f?.kind===`delete`;if(D&&!o&&(S||!a)&&c.cancel(),!a&&!u)return p(e).includes(`CamundaPlatformConfig`)?(0,R.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[(0,R.jsx)(`header`,{children:(0,R.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em] break-all`,children:n})}),e.errors.map(e=>(0,R.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`Could not read `,e.kind,`: `,e.message]},e.kind)),(0,R.jsx)(ie,{kinds:[`CamundaPlatformConfig`]})]}):(0,R.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`The platform config `,n,` does not exist.`]});let O=a?.status?.conditions?.find(e=>e.type===`Ready`),k=e=>c.setDraft(()=>e),A=e.namespaces.map(e=>e.metadata?.name??``);return(0,R.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[(0,R.jsxs)(`header`,{className:`flex flex-wrap items-center gap-3`,children:[(0,R.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em] break-all`,children:n}),O&&(0,R.jsx)(l,{condition:O})]}),!r&&(0,R.jsx)(`p`,{role:`alert`,className:`text-sm text-bad`,children:`Changes are off: the fleet manager could not read its settings.`}),e.errors.map(e=>(0,R.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`Could not read `,e.kind,`: `,e.message]},e.kind)),O?.status===`False`&&(0,R.jsxs)(`div`,{role:`alert`,className:`flex gap-3 rounded-md border border-bad/40 bg-bad/10 p-3 text-sm text-text`,children:[(0,R.jsx)(ee,{"aria-hidden":!0,className:`mt-0.5 size-4 shrink-0 text-bad`}),(0,R.jsx)(`p`,{className:`break-words`,children:O.message})]}),!a&&(0,R.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`The platform config `,n,` was deleted.`]}),a&&p(e).includes(`CamundaPlatformConfig`)&&(0,R.jsx)(re,{noun:`platform config`}),(0,R.jsx)(`p`,{role:`note`,className:`rounded-md border border-warn/40 bg-warn/10 p-3 text-sm text-text`,children:F}),(0,R.jsxs)(`fieldset`,{...h,disabled:m||!a||!r,className:`flex min-w-0 flex-col gap-4`,children:[(0,R.jsx)(ve,{draft:d,namespaces:A,errors:C,onChange:k}),(0,R.jsx)(j,{images:d.images,defaults:te(t,Se(y,e)),errors:C,usersKnown:x.length===0,unreadMinorKinds:N(e,y),versionsUnresolved:y.clusters.length+y.planes.length>0,onChange:e=>k({...d,images:e})}),(0,R.jsx)(Te,{users:y,unread:x}),a&&(0,R.jsx)(b,{title:`Delete the platform config`,children:S?(0,R.jsx)(`p`,{className:`text-sm text-muted`,children:S.reason}):(0,R.jsx)(ne,{name:n,confirmLabel:`Review the delete`,onConfirm:()=>c.review({change:me(a),kind:`delete`}),children:`Users of a deleted config report InvalidReference and keep running.`})})]},c.generation),f&&r?(0,R.jsx)(`section`,{"aria-label":D?`Review the delete`:`Review the platform config`,className:`rounded-md border border-border bg-panel p-5`,children:(0,R.jsx)(se,{change:f.change,mode:r,diffLabel:`Changes to the platform config`,effects:D?[`The platform config ${n} is deleted.`,I,...r===`git`?[`In Git mode the delete is a commit that removes the file of the platform config. GitOps must prune the CamundaPlatformConfig to delete it from the cluster.`]:[]]:[F],confirm:D?{label:`Delete the platform config`,gitLabel:`Push the delete to Git`,danger:!0}:{label:`Save`},savedMessage:D?`The platform config ${n} is deleted.`:`The platform config ${n} is saved.`,preview:i.previewChange,apply:i.applyChange,show:(e,t)=>{_(e,t),c.written(e,n)},onCancel:c.cancel,onWriting:s})}):E>0&&!m&&u&&(0,R.jsx)(ce,{count:E,blocked:C[0]?.message,onDiscard:c.discard,onReview:()=>c.review({change:he(u,d),kind:`save`})}),g&&(0,R.jsx)(`div`,{className:`fixed right-4 bottom-4 z-20`,children:(0,R.jsx)(oe,{result:g,onDismiss:v})})]})}var R,z;function B(){return(B=e((()=>{R=n(),r(),z=t(),m(),d(),u(),o(),c(),s(),a(),y(),x(),f(),i(),h(),C(),S(),A(),M(),Ce(),we(),L.__docgenInfo={description:`PlatformDetail edits the platform config name of sources with the form
state of useSetupEditor. A save and a delete each show a review with a dry
run before the write. The delete is offered only while nothing uses the
config and no list of a kind that can use it failed, is stale, or waits
for its first snapshot (deleteWaits). Without mode the form is disabled.
While CamundaPlatformConfig is not read, the page says that the config can
be old when the list has it, and shows no form and says that it has no
current list of CamundaPlatformConfig when the page has no copy of it.`,methods:[],displayName:`PlatformDetail`,props:{sources:{required:!0,tsType:{name:`intersection`,raw:`PlatformSources & { errors: ReadError[] } & SourceReads`,elements:[{name:`signature`,type:`object`,raw:`{
  platformConfigs: CamundaPlatformConfig[];
  environments: Environment[];
  namespaces: V1Namespace[];
  clusters: CamundaCluster[];
  planes: CamundaManagementCluster[];
  clusterPresets: CamundaClusterPreset[];
  releases: CamundaRelease[];
  clusterClaims: CamundaClusterClaim[];
  planeClaims: CamundaManagementClusterClaim[];
}`,signature:{properties:[{key:`platformConfigs`,value:{name:`Array`,elements:[{name:`CamundaPlatformConfig`}],raw:`CamundaPlatformConfig[]`,required:!0}},{key:`environments`,value:{name:`Array`,elements:[{name:`Environment`}],raw:`Environment[]`,required:!0}},{key:`namespaces`,value:{name:`Array`,elements:[{name:`V1Namespace`}],raw:`V1Namespace[]`,required:!0}},{key:`clusters`,value:{name:`Array`,elements:[{name:`CamundaCluster`}],raw:`CamundaCluster[]`,required:!0}},{key:`planes`,value:{name:`Array`,elements:[{name:`CamundaManagementCluster`}],raw:`CamundaManagementCluster[]`,required:!0}},{key:`clusterPresets`,value:{name:`Array`,elements:[{name:`CamundaClusterPreset`}],raw:`CamundaClusterPreset[]`,required:!0}},{key:`releases`,value:{name:`Array`,elements:[{name:`CamundaRelease`}],raw:`CamundaRelease[]`,required:!0}},{key:`clusterClaims`,value:{name:`Array`,elements:[{name:`CamundaClusterClaim`}],raw:`CamundaClusterClaim[]`,required:!0}},{key:`planeClaims`,value:{name:`Array`,elements:[{name:`CamundaManagementClusterClaim`}],raw:`CamundaManagementClusterClaim[]`,required:!0}}]}},{name:`signature`,type:`object`,raw:`{ errors: ReadError[] }`,signature:{properties:[{key:`errors`,value:{name:`Array`,elements:[{name:`ReadError`}],raw:`ReadError[]`,required:!0}}]}},{name:`SourceReads`}]},description:``},imagesTable:{required:!0,tsType:{name:`ImagesTable`},description:``},name:{required:!0,tsType:{name:`string`},description:``},mode:{required:!1,tsType:{name:`WriteMode`},description:``},actions:{required:!0,tsType:{name:`signature`,type:`object`,raw:`{
  previewChange: (change: Change) => Promise<Preview>;
  applyChange: (change: Change) => Promise<WriteResult>;
}`,signature:{properties:[{key:`previewChange`,value:{name:`signature`,type:`function`,raw:`(change: Change) => Promise<Preview>`,signature:{arguments:[{type:{name:`Change`},name:`change`}],return:{name:`Promise`,elements:[{name:`Preview`}],raw:`Promise<Preview>`}},required:!0}},{key:`applyChange`,value:{name:`signature`,type:`function`,raw:`(change: Change) => Promise<WriteResult>`,signature:{arguments:[{type:{name:`Change`},name:`change`}],return:{name:`Promise`,elements:[{name:`WriteResult`}],raw:`Promise<WriteResult>`}},required:!0}}]}},description:``}}}})))()}var V,H,U,W,G,K,q,J,Y,X,Z,Q;function $(){return($=e((()=>{V=n(),v(),k(),B(),{fn:H}=__STORYBOOK_MODULE_TEST__,U=g({"camunda-system":[{name:`oidc-credentials`,keys:[`client-secret`,`identity-secret`]}]}),W={title:`setup/platform/PlatformDetail`,component:L,args:{sources:{...D(),errors:[]},imagesTable:O,name:`oidc-prod`,mode:`direct`,actions:{previewChange:H(async()=>({objects:[],errors:[]})),applyChange:H(async()=>({ok:!0,mode:`direct`}))}},decorators:[e=>(0,V.jsx)(_.Provider,{value:U,children:(0,V.jsx)(e,{})})],render:e=>(0,V.jsx)(L,{...e},`${e.name}:${JSON.stringify(e.sources.platformConfigs.find(t=>t.metadata.name===e.name))}`)},G={name:`OIDC with management plane clients`},K={name:`Missing Secret`,args:{name:`broken`}},q={name:`Users on two minors`,args:{sources:{...E(D()),errors:[]}}},J={name:`Unused, ready to delete`,args:{name:`basic-lab`}},Y={name:`Users not known`,args:{name:`basic-lab`,sources:{...D(),errors:[{kind:`DatabaseServer`,message:`forbidden`}],stale:[`Environment`]}}},X={name:`Config whose list stopped being read`,args:{sources:{...D(),errors:[{kind:`CamundaPlatformConfig`,message:`watch failed`}],stale:[`CamundaPlatformConfig`]}}},Z={name:`Platform configs that could not be read`,args:{sources:{...D(),platformConfigs:[],errors:[{kind:`CamundaPlatformConfig`,message:`forbidden`}],stale:[`CamundaPlatformConfig`]}}},Q=[`OidcWithClients`,`MissingSecret`,`UsersOnTwoMinors`,`UnusedReadyToDelete`,`UsersNotKnown`,`OldCopy`,`NotRead`],G.parameters={...G.parameters,docs:{...G.parameters?.docs,source:{originalSource:`{
  name: "OIDC with management plane clients"
}`,...G.parameters?.docs?.source}}},K.parameters={...K.parameters,docs:{...K.parameters?.docs,source:{originalSource:`{
  name: "Missing Secret",
  args: {
    name: "broken"
  }
}`,...K.parameters?.docs?.source}}},q.parameters={...q.parameters,docs:{...q.parameters?.docs,source:{originalSource:`{
  name: "Users on two minors",
  args: {
    sources: {
      ...withNextMinor(platformFixtures()),
      errors: []
    }
  }
}`,...q.parameters?.docs?.source}}},J.parameters={...J.parameters,docs:{...J.parameters?.docs,source:{originalSource:`{
  name: "Unused, ready to delete",
  args: {
    name: "basic-lab"
  }
}`,...J.parameters?.docs?.source}}},Y.parameters={...Y.parameters,docs:{...Y.parameters?.docs,source:{originalSource:`{
  name: "Users not known",
  args: {
    name: "basic-lab",
    sources: {
      ...platformFixtures(),
      errors: [{
        kind: "DatabaseServer",
        message: "forbidden"
      }],
      stale: ["Environment"]
    }
  }
}`,...Y.parameters?.docs?.source}}},X.parameters={...X.parameters,docs:{...X.parameters?.docs,source:{originalSource:`{
  name: "Config whose list stopped being read",
  args: {
    sources: {
      ...platformFixtures(),
      errors: [{
        kind: "CamundaPlatformConfig",
        message: "watch failed"
      }],
      stale: ["CamundaPlatformConfig"]
    }
  }
}`,...X.parameters?.docs?.source}}},Z.parameters={...Z.parameters,docs:{...Z.parameters?.docs,source:{originalSource:`{
  name: "Platform configs that could not be read",
  args: {
    sources: {
      ...platformFixtures(),
      platformConfigs: [],
      errors: [{
        kind: "CamundaPlatformConfig",
        message: "forbidden"
      }],
      stale: ["CamundaPlatformConfig"]
    }
  }
}`,...Z.parameters?.docs?.source}}}})))()}$();export{K as MissingSecret,Z as NotRead,G as OidcWithClients,X as OldCopy,J as UnusedReadyToDelete,Y as UsersNotKnown,q as UsersOnTwoMinors,Q as __namedExportsOrder,W as default};