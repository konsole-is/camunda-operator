import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./react-DZrhAQ_7.js";import{t as n}from"./jsx-runtime-CndCZlyt.js";import{n as r}from"./json-Ch039IR8.js";import{t as i}from"./policy-BE1eVqb-.js";import{n as a,r as o,t as ee}from"./toast-yBFdJUUs.js";import{n as s,t as te}from"./change-review-DmIsjffO.js";import{n as c,t as ne}from"./change-bar-CyFs09Kl.js";import"./claim-edit-SRGCVeiW.js";import{i as l,l as re}from"./unread-K7aHi6-q.js";import{n as u}from"./cluster-edit-BW54gG_l.js";import{i as d,n as f,r as p}from"./namespaced-secret-ref-picker-KXd3lRkS.js";import{a as ie,i as m,o as h,t as g}from"./form-parts-ChuPuowy.js";import{n as ae,t as _}from"./use-setup-editor-CbuC0DBW.js";import{_ as oe,b as se,d as ce,g as le,h as v,l as y,n as b,p as x,t as S,u as C,v as ue,y as w}from"./fixtures-CCTL5cHE.js";import{a as T,c as E,i as D,o as O,r as k,t as A}from"./tabs-BIX9x73o.js";import{n as j,t as M}from"./contract-form-CkwOvntM.js";import{n as N,t as de}from"./impact-4qzWg68d.js";function P({tab:e,sources:t,mode:n,actions:i}){let a=A.find(t=>t.value===e),s=a.kind,c=s!==`ManagementAuthConfig`,l=T(t,s),u=e=>c?`${e.metadata.namespace??``}/${e.metadata.name??``}`:e.metadata.name??``,d=e=>l.filter(t=>!c||t.metadata.namespace===e).map(e=>e.metadata.name??``),[f,p]=(0,I.useState)(``),h=()=>C(s,l.find(e=>u(e)===f),{name:``,namespace:``,spec:w(s)}),[_,v]=(0,I.useState)(``),b=ae({live:void 0,isNew:!0,listed:d(_),draftOf:()=>({name:``,spec:h().spec}),listHref:k(a.value),hrefOf:(e,t)=>D({kind:s,namespace:t,name:e}),onReset:()=>v(h().namespace)}),{reviewing:S,locked:E}=b,O={...b.draft,namespace:_},{toast:j,show:N,dismiss:P}=o(),L=[...oe(s,O.name,d(O.namespace),c?void 0:se(O.name,t.planes,t.planeClaims)),...ue(s,O.namespace),...x(s,O)],R=e=>L.find(t=>t.path===e)?.message,z=y({spec:w(s)},O)+(O.name===``?0:1)+(O.namespace===``?0:1),B=t.namespaces.map(e=>e.metadata?.name??``).sort(r),V=()=>re(t).includes(`DatabaseServerConfig`)?void 0:T(t,`DatabaseServerConfig`).filter(e=>e.metadata.namespace===O.namespace).map(e=>e.metadata.name??``),H=l.map(u).sort(r);return(0,F.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[(0,F.jsxs)(`header`,{className:`flex flex-col gap-2`,children:[(0,F.jsx)(`p`,{className:`text-sm text-muted`,children:a.label}),(0,F.jsxs)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em]`,children:[`New `,le(s),` contract`]})]}),!n&&(0,F.jsx)(`p`,{role:`alert`,className:`text-sm text-bad`,children:`Changes are off: the fleet manager could not read its settings.`}),t.errors.map(e=>(0,F.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`Could not read `,e.kind,`: `,e.message]},e.kind)),(0,F.jsxs)(`fieldset`,{disabled:E||!n,className:`flex min-w-0 flex-col gap-4`,children:[(0,F.jsxs)(g,{title:`Basics`,children:[(0,F.jsx)(m,{label:`Copy from`,value:f,options:[[``,`Nothing, start empty`],...H.map(e=>[e,e])],onChange:e=>{p(e);let t=C(s,l.find(t=>u(t)===e),O);v(t.namespace),b.setDraft(()=>({name:t.name,spec:t.spec}))}}),(0,F.jsx)(ie,{label:`Name`,value:O.name,mono:!0,hint:`Lowercase letters, digits, and hyphens. It cannot change later.`,error:R(`name`),onChange:e=>b.setDraft(t=>({...t,name:e}))}),c&&(0,F.jsx)(m,{label:`Namespace`,value:O.namespace,options:[[``,`Pick a namespace`],...B.map(e=>[e,e])],error:R(`namespace`),onChange:v})]}),(0,F.jsx)(I.Fragment,{children:(0,F.jsx)(g,{title:`Settings`,children:c&&O.namespace===``?(0,F.jsx)(`p`,{className:`text-sm text-muted`,children:`Pick the namespace of the contract first.`}):(0,F.jsx)(M,{kind:s,namespace:O.namespace,draft:O,errors:L,namespaces:B,databaseServerConfigs:V(),choose:!0,onChange:e=>b.setDraft(t=>({...t,spec:e.spec}))})})},`${b.generation}-${f}`)]}),S&&n?(0,F.jsx)(`section`,{"aria-label":`Review the contract`,className:`rounded-md border border-border bg-panel p-5`,children:(0,F.jsx)(te,{change:S.change,mode:n,diffLabel:`Changes to the contract`,effects:[de],confirm:{label:`Create`},savedMessage:`The contract ${O.name} is created.`,preview:i.previewChange,apply:i.applyChange,show:(e,t)=>{N(e,t),b.written(e,O.name,c?O.namespace:void 0)},onCancel:b.cancel})}):z>0&&!E&&(0,F.jsx)(ne,{count:z,blocked:L[0]?.message,onDiscard:b.discard,onReview:()=>b.review({change:ce(s,O.namespace,O.name,O),kind:`save`})}),j&&(0,F.jsx)(`div`,{className:`fixed right-4 bottom-4 z-20`,children:(0,F.jsx)(ee,{result:j,onDismiss:P})})]})}var F,I;function L(){return(L=e((()=>{F=n(),I=t(),u(),c(),s(),a(),h(),_(),l(),i(),j(),v(),N(),E(),O(),P.__docgenInfo={description:`ContractCreate is the create page of a contract of the kind of tab on
sources. It starts with the new spec of the kind, or as a copy of the
spec of the contract that Copy from names. The create shows a review with
a dry run before the write, and the page moves to the new contract once
the list shows it. Without mode the form is disabled.`,methods:[],displayName:`ContractCreate`,props:{tab:{required:!0,tsType:{name:`union`,raw:`| "object-storage"
| "search"
| "database-servers"
| "databases"
| "management-identity"`,elements:[{name:`literal`,value:`"object-storage"`},{name:`literal`,value:`"search"`},{name:`literal`,value:`"database-servers"`},{name:`literal`,value:`"databases"`},{name:`literal`,value:`"management-identity"`}]},description:``},sources:{required:!0,tsType:{name:`intersection`,raw:`ConnectionSources & { errors: ReadError[] } & SourceReads`,elements:[{name:`intersection`,raw:`ContractUserSources & {
  objectStorageConfigs: ObjectStorageConfig[];
  databaseServerConfigs: DatabaseServerConfig[];
  managementAuthConfigs: ManagementAuthConfig[];
  requests: PluginRequest[];
  planeClaims: CamundaManagementClusterClaim[];
  registrations: PluginRegistration[];
}`,elements:[{name:`ContractUserSources`},{name:`signature`,type:`object`,raw:`{
  objectStorageConfigs: ObjectStorageConfig[];
  databaseServerConfigs: DatabaseServerConfig[];
  managementAuthConfigs: ManagementAuthConfig[];
  requests: PluginRequest[];
  planeClaims: CamundaManagementClusterClaim[];
  registrations: PluginRegistration[];
}`,signature:{properties:[{key:`objectStorageConfigs`,value:{name:`Array`,elements:[{name:`ObjectStorageConfig`}],raw:`ObjectStorageConfig[]`,required:!0}},{key:`databaseServerConfigs`,value:{name:`Array`,elements:[{name:`DatabaseServerConfig`}],raw:`DatabaseServerConfig[]`,required:!0}},{key:`managementAuthConfigs`,value:{name:`Array`,elements:[{name:`ManagementAuthConfig`}],raw:`ManagementAuthConfig[]`,required:!0}},{key:`requests`,value:{name:`Array`,elements:[{name:`PluginRequest`}],raw:`PluginRequest[]`,required:!0}},{key:`planeClaims`,value:{name:`Array`,elements:[{name:`CamundaManagementClusterClaim`}],raw:`CamundaManagementClusterClaim[]`,required:!0}},{key:`registrations`,value:{name:`Array`,elements:[{name:`PluginRegistration`}],raw:`PluginRegistration[]`,required:!0}}]}}]},{name:`signature`,type:`object`,raw:`{ errors: ReadError[] }`,signature:{properties:[{key:`errors`,value:{name:`Array`,elements:[{name:`ReadError`}],raw:`ReadError[]`,required:!0}}]}},{name:`SourceReads`}]},description:``},mode:{required:!1,tsType:{name:`WriteMode`},description:``},actions:{required:!0,tsType:{name:`signature`,type:`object`,raw:`{
  previewChange: (change: Change) => Promise<Preview>;
  applyChange: (change: Change) => Promise<WriteResult>;
}`,signature:{properties:[{key:`previewChange`,value:{name:`signature`,type:`function`,raw:`(change: Change) => Promise<Preview>`,signature:{arguments:[{type:{name:`Change`},name:`change`}],return:{name:`Promise`,elements:[{name:`Preview`}],raw:`Promise<Preview>`}},required:!0}},{key:`applyChange`,value:{name:`signature`,type:`function`,raw:`(change: Change) => Promise<WriteResult>`,signature:{arguments:[{type:{name:`Change`},name:`change`}],return:{name:`Promise`,elements:[{name:`WriteResult`}],raw:`Promise<WriteResult>`}},required:!0}}]}},description:``}}}})))()}var R,z,B,V,H,U,W,G,K,q,J,Y,X,Z,Q;function $(){return($=e((()=>{R=n(),p(),L(),b(),{expect:z,fn:B,userEvent:V,within:H}=__STORYBOOK_MODULE_TEST__,U=d({"team-a":[{name:`gcs`,keys:[`key.json`]},{name:`postgres-admin`,keys:[`username`,`password`]}],platform:[{name:`plane-a-optimize-client`,keys:[`client-secret`]}]}),W={title:`setup/connections/ContractCreate`,component:P,args:{tab:`object-storage`,sources:{...S(),errors:[]},mode:`direct`,actions:{previewChange:B(async()=>({objects:[],errors:[]})),applyChange:B(async()=>({ok:!0,mode:`direct`}))}},decorators:[e=>(0,R.jsx)(f.Provider,{value:U,children:(0,R.jsx)(e,{})})]},G=async({canvasElement:e})=>{await V.selectOptions(H(e).getByLabelText(`Namespace`,{exact:!0}),`team-a`)},K={name:`Object storage`,play:async e=>{await G(e);let t=H(e.canvasElement);await V.click(t.getByRole(`radio`,{name:`GCS`})),await z(t.getByLabelText(`Bucket name`)).toBeVisible(),await z(t.queryByLabelText(`Region`)).toBeNull()}},q={name:`Search engine`,args:{tab:`search`},play:G},J={name:`Database server`,args:{tab:`database-servers`},play:G},Y={name:`Database`,args:{tab:`databases`},play:G},X={name:`Management Identity`,args:{tab:`management-identity`}},Z={name:`Changes off`,args:{mode:void 0}},Q=[`ObjectStorage`,`SearchEngine`,`DatabaseServer`,`Database`,`ManagementIdentity`,`ChangesOff`],K.parameters={...K.parameters,docs:{...K.parameters?.docs,source:{originalSource:`{
  name: "Object storage",
  play: async context => {
    await inTeamA(context);
    const canvas = within(context.canvasElement);
    await userEvent.click(canvas.getByRole("radio", {
      name: "GCS"
    }));
    await expect(canvas.getByLabelText("Bucket name")).toBeVisible();
    await expect(canvas.queryByLabelText("Region")).toBeNull();
  }
}`,...K.parameters?.docs?.source}}},q.parameters={...q.parameters,docs:{...q.parameters?.docs,source:{originalSource:`{
  name: "Search engine",
  args: {
    tab: "search"
  },
  play: inTeamA
}`,...q.parameters?.docs?.source}}},J.parameters={...J.parameters,docs:{...J.parameters?.docs,source:{originalSource:`{
  name: "Database server",
  args: {
    tab: "database-servers"
  },
  play: inTeamA
}`,...J.parameters?.docs?.source}}},Y.parameters={...Y.parameters,docs:{...Y.parameters?.docs,source:{originalSource:`{
  name: "Database",
  args: {
    tab: "databases"
  },
  play: inTeamA
}`,...Y.parameters?.docs?.source}}},X.parameters={...X.parameters,docs:{...X.parameters?.docs,source:{originalSource:`{
  name: "Management Identity",
  args: {
    tab: "management-identity"
  }
}`,...X.parameters?.docs?.source}}},Z.parameters={...Z.parameters,docs:{...Z.parameters?.docs,source:{originalSource:`{
  name: "Changes off",
  args: {
    mode: undefined
  }
}`,...Z.parameters?.docs?.source}}}})))()}$();export{Z as ChangesOff,Y as Database,J as DatabaseServer,X as ManagementIdentity,K as ObjectStorage,q as SearchEngine,Q as __namedExportsOrder,W as default};