import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./react-DZrhAQ_7.js";import{t as n}from"./jsx-runtime-CndCZlyt.js";import{r,t as ee}from"./typed-confirm-BJxIMW7e.js";import{n as te,r as i,t as ne}from"./not-read-C3y41HUw.js";import{n as a,r as o,t as re}from"./toast-B-2jBVgh.js";import{n as s,t as c}from"./change-review-NLyO1B_U.js";import{n as l,t as ie}from"./change-bar-DxURxqph.js";import"./claim-edit-Kn69RQKU.js";import{i as u,l as ae}from"./unread-K7aHi6-q.js";import{n as d}from"./cluster-edit-DKO6vrSx.js";import{o as f,t as p}from"./form-parts-BmO-QgGy.js";import{n as oe,t as m}from"./use-setup-editor-CqWF2caP.js";import{n as h,t as se}from"./cannot-set-section-D7itXDB_.js";import{a as ce,i as le,n as g,o as _,s as v,t as ue}from"./rows-DB-i-qVa.js";import{n as y,t as b}from"./fixtures-Buwfy0_U.js";import{a as de,i as fe,o as x,r as S,s as pe,t as me}from"./kinds-BtltGSEx.js";import{a as he,i as C,n as w,r as ge,t as _e}from"./impact-preview-BkWoS2wt.js";import{a as T,i as ve,n as E,r as ye,t as D}from"./inheriting-table-Xmw9mu1B.js";import{a as be,o as xe,r as O,s as k}from"./draft-DEMaoN8A.js";import{n as A,t as j}from"./preset-editor-CG2DASHe.js";import{t as M}from"./sources-BWVkyn_P.js";import{a as Se,i as N,r as P}from"./preset-list-DDExzUc4.js";import{i as Ce,n as F,r as I,t as we}from"./rotate-action-BSfSJZji.js";function L({sources:e,kind:t,name:n,secrets:r,secretsUnread:i,mode:a,actions:s}){let l=pe(t,e),u=l.find(e=>e.metadata.name===n),[d,f]=(0,z.useState)(!1),[m,h]=(0,z.useState)(!1),[g,v]=(0,z.useState)([]),y=oe({live:u,isNew:!1,listed:l.map(e=>e.metadata.name??``),draftOf:xe,listHref:me,hrefOf:e=>de(t,e),onReset:()=>v([])}),{base:b,draft:S,reviewing:C,locked:w,trackInput:T}=y,{toast:E,show:O,dismiss:A}=o(),M=le(e,e.errors,e.unfresh??e.pending).find(e=>e.kind===t&&e.name===n),N=u??b,P=be(b,S),F=C?.kind===`delete`,I=ge(t,e.errors,e.pending);F&&!d&&!M?.deletable&&y.cancel();let L=ae({errors:e.errors,stale:e.pending}).includes(t);return N?(0,R.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[(0,R.jsxs)(`header`,{className:`flex flex-col gap-3`,children:[(0,R.jsxs)(`div`,{className:`flex flex-col gap-1`,children:[(0,R.jsxs)(`p`,{className:`text-sm text-muted`,children:[x(t),` preset`]}),(0,R.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em] break-all`,children:n}),M?.description&&(0,R.jsx)(`p`,{className:`max-w-2xl text-text-2`,children:M.description})]}),M&&(0,R.jsxs)(`dl`,{className:`grid max-w-3xl gap-x-8 gap-y-3 text-sm sm:grid-cols-[auto_1fr]`,children:[M.facts.length>0&&(0,R.jsxs)(R.Fragment,{children:[(0,R.jsx)(`dt`,{className:`text-muted`,children:`Key facts`}),(0,R.jsx)(`dd`,{children:(0,R.jsx)(_,{facts:M.facts})})]}),(0,R.jsx)(`dt`,{className:`text-muted`,children:`Allowed in`}),(0,R.jsx)(`dd`,{children:M.allowedUnknown?`Unknown`:M.allowedIn.length>0?M.allowedIn.join(`, `):`Nowhere`}),(0,R.jsx)(`dt`,{className:`text-muted`,children:`Used by`}),(0,R.jsxs)(`dd`,{className:`flex flex-col gap-1`,children:[(0,R.jsx)(`span`,{children:M.usersUnknown?`Unknown`:ce(M.users)}),!M.usersUnknown&&M.users.length>0&&(0,R.jsx)(`ul`,{className:`flex flex-wrap gap-x-4 gap-y-0.5 font-mono text-xs text-text-2`,children:M.users.map(e=>(0,R.jsxs)(`li`,{children:[e.namespace,`/`,e.name]},`${e.kind}/${e.namespace}/${e.name}`))})]}),(0,R.jsx)(`dt`,{className:`text-muted`,children:`Last changed`}),(0,R.jsx)(`dd`,{children:M.lastChanged?(0,R.jsx)(`time`,{dateTime:M.lastChanged,className:`tabular-nums`,children:ue(M.lastChanged)}):`Unknown`})]})]}),!a&&(0,R.jsx)(`p`,{role:`alert`,className:`text-sm text-bad`,children:`Changes are off: the fleet manager could not read its settings.`}),e.errors.map(e=>(0,R.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`Could not read `,e.kind,`: `,e.message]},e.kind)),!u&&(0,R.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`The preset `,n,` was deleted.`]}),u&&L&&(0,R.jsx)(te,{noun:`preset`}),(0,R.jsx)(`fieldset`,{...T,disabled:w||m||!u||!a,className:`flex min-w-0 flex-col gap-4`,children:(0,R.jsx)(j,{kind:t,draft:S,live:fe(N),secrets:r,secretsUnread:i,onDraft:y.setDraft,onErrors:v},y.generation)}),(0,R.jsx)(se,{kind:t}),(0,R.jsx)(p,{title:`Inheriting resources`,children:(0,R.jsx)(D,{rows:ye(N,e),unread:ve(t,e.errors,e.pending)})}),u?.kind===`CamundaClusterPreset`&&(0,R.jsx)(p,{title:`Admin password`,children:(0,R.jsx)(we,{preset:u,sources:e,unread:Ce(e.errors,e.pending),mode:a,disabled:P>0||g.length>0||C!==void 0||w,actions:s,show:(e,t)=>{O(e,t),y.written(e,n)},onReviewing:h})}),u&&M&&(0,R.jsx)(`fieldset`,{disabled:w||m||!a,className:`min-w-0`,children:(0,R.jsx)(p,{title:`Delete the preset`,children:M.deletable?(0,R.jsx)(ee,{name:n,confirmLabel:`Review the delete`,onConfirm:()=>y.review({change:Se([u]),kind:`delete`}),children:`No resource, claim, or request uses this preset, and no environment allows it.`}):(0,R.jsx)(`p`,{className:`text-sm text-muted`,children:M.blockedBy})})}),C&&!F&&a&&b&&(0,R.jsx)(`section`,{"aria-label":`Review the preset`,className:`rounded-md border border-border bg-panel p-5`,children:(0,R.jsx)(c,{change:C.change,mode:a,diffLabel:`Changes to the preset`,effects:r=>[(0,R.jsx)(_e,{impact:he({kind:t,name:n,...Te(r,b,C.change),sources:e,unread:I})},`impact`)],hold:I.length>0,confirm:{label:`Save`},savedMessage:`The preset ${n} is saved.`,preview:s.previewChange,apply:s.applyChange,show:(e,t)=>{O(e,t),y.written(e,n)},onCancel:y.cancel,onWriting:f})}),!C&&P>0&&!w&&!m&&b&&(0,R.jsx)(ie,{count:P,blocked:g[0],onDiscard:y.discard,onReview:()=>y.review({change:k(b,S),kind:`save`})}),F&&a&&(0,R.jsx)(`section`,{"aria-label":`Review the delete`,className:`rounded-md border border-border bg-panel p-5`,children:(0,R.jsx)(c,{change:C.change,mode:a,diffLabel:`Presets to delete`,effects:[`The preset ${n} is deleted.`,...a===`git`?[`In Git mode the delete is a commit that removes the file of each preset. GitOps must prune the presets to delete them from the cluster.`]:[]],confirm:{label:`Delete the preset`,gitLabel:`Push the delete to Git`,danger:!0},savedMessage:`The preset ${n} is deleted.`,preview:s.previewChange,apply:s.applyChange,show:(e,t)=>{O(e,t),y.written(e,n)},onCancel:y.cancel,onWriting:f})}),E&&(0,R.jsx)(`div`,{className:`fixed right-4 bottom-4 z-20`,children:(0,R.jsx)(re,{result:E,onDismiss:A})})]}):L?(0,R.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[(0,R.jsxs)(`header`,{className:`flex flex-col gap-1`,children:[(0,R.jsxs)(`p`,{className:`text-sm text-muted`,children:[x(t),` preset`]}),(0,R.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em] break-all`,children:n})]}),e.errors.map(e=>(0,R.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`Could not read `,e.kind,`: `,e.message]},e.kind)),(0,R.jsx)(ne,{kinds:[t]})]}):(0,R.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`The preset `,n,` does not exist.`]})}function Te(e,t,n){let r=e.objects.find(e=>e.ref.kind===t.kind&&e.ref.name===t.metadata.name);return{before:r?.before?.spec??t.spec,after:r?.after?.spec??n.apply[0]?.spec??t.spec}}var R,z;function B(){return(B=e((()=>{R=n(),z=t(),d(),l(),s(),i(),a(),r(),f(),m(),u(),h(),N(),O(),v(),C(),w(),T(),E(),S(),A(),P(),F(),I(),g(),M(),L.__docgenInfo={description:`PresetDetail shows the preset name of kind, an editor of its fields and
description, and the resources that inherit it. A save and a delete each
open a review before they write. The delete waits while a list of users
is in sources.unfresh, else in sources.pending. secrets are the Secret
refs of each namespace whose Secrets the body can name, and secretsUnread
names the lists that they need and that were not read. Without mode
nothing can change. While the presets of kind are not read, the page says
that the preset can be old when the list has it, and shows no editor and
says that it has no current list of those presets when the page has no
copy of it.`,methods:[],displayName:`PresetDetail`,props:{sources:{required:!0,tsType:{name:`intersection`,raw:`PresetSources & {
  errors: ReadError[];
  pending: KindName[];
  unfresh?: KindName[];
}`,elements:[{name:`signature`,type:`object`,raw:`{
  -readonly [K in keyof typeof PRESET_SOURCE_KINDS]: Resource<
    (typeof PRESET_SOURCE_KINDS)[K]
  >[];
}`,signature:{properties:[{key:{name:`unknown`,required:!0},value:{name:`Array`,elements:[{name:`Resource`,elements:[{name:`unknown[K]`,raw:`(typeof PRESET_SOURCE_KINDS)[K]`}],raw:`Resource<
  (typeof PRESET_SOURCE_KINDS)[K]
>`}],raw:`Resource<
  (typeof PRESET_SOURCE_KINDS)[K]
>[]`}}]}},{name:`signature`,type:`object`,raw:`{
  errors: ReadError[];
  pending: KindName[];
  unfresh?: KindName[];
}`,signature:{properties:[{key:`errors`,value:{name:`Array`,elements:[{name:`ReadError`}],raw:`ReadError[]`,required:!0}},{key:`pending`,value:{name:`Array`,elements:[{name:`KindName`}],raw:`KindName[]`,required:!0}},{key:`unfresh`,value:{name:`Array`,elements:[{name:`KindName`}],raw:`KindName[]`,required:!1}}]}}]},description:``},kind:{required:!0,tsType:{name:`PresetKind`},description:``},name:{required:!0,tsType:{name:`string`},description:``},secrets:{required:!0,tsType:{name:`Readonly`,elements:[{name:`Record`,elements:[{name:`string`},{name:`SecretRefs`}],raw:`Record<string, SecretRefs>`}],raw:`Readonly<Record<string, SecretRefs>>`},description:``},secretsUnread:{required:!0,tsType:{name:`unknown`},description:``},mode:{required:!1,tsType:{name:`WriteMode`},description:``},actions:{required:!0,tsType:{name:`signature`,type:`object`,raw:`{
  previewChange: (change: Change) => Promise<Preview>;
  applyChange: (change: Change) => Promise<WriteResult>;
}`,signature:{properties:[{key:`previewChange`,value:{name:`signature`,type:`function`,raw:`(change: Change) => Promise<Preview>`,signature:{arguments:[{type:{name:`Change`},name:`change`}],return:{name:`Promise`,elements:[{name:`Preview`}],raw:`Promise<Preview>`}},required:!0}},{key:`applyChange`,value:{name:`signature`,type:`function`,raw:`(change: Change) => Promise<WriteResult>`,signature:{arguments:[{type:{name:`Change`},name:`change`}],return:{name:`Promise`,elements:[{name:`WriteResult`}],raw:`Promise<WriteResult>`}},required:!0}}]}},description:``}}}})))()}var V,H,U,W,G,K,q,J,Y,X,Z,Q;function $(){return($=e((()=>{b(),B(),{expect:V,fn:H,userEvent:U,within:W}=__STORYBOOK_MODULE_TEST__,G={title:`setup/presets/PresetDetail`,component:L,args:{sources:{...y(),errors:[],pending:[]},kind:`CamundaClusterPreset`,name:`medium`,secrets:{},secretsUnread:[],mode:`direct`,actions:{previewChange:H(async e=>({objects:e.apply.map(e=>({ref:{apiVersion:e.apiVersion,kind:e.kind,name:e.metadata.name},after:e,diff:[{op:`added`,text:`(changed)`}]})),errors:[]})),applyChange:H(async()=>({ok:!0,mode:`direct`}))}}},K={name:`Used cluster preset`},q={name:`Used cluster preset with an edit under review`,play:async({canvasElement:e})=>{let t=W(e),n=W(t.getByRole(`region`,{name:`Brokers settings`})),r=W(n.getByRole(`group`,{name:`replicas`})).getByRole(`spinbutton`);await U.clear(r),await U.type(r,`5`),await U.click(t.getByRole(`button`,{name:`Review`})),await V(await t.findByText(`Pods roll`)).toBeVisible()}},J={name:`Unused Elasticsearch preset, with delete`,args:{kind:`ElasticsearchClusterPreset`,name:`standard`}},Y={name:`Git mode`,args:{mode:`git`,name:`spare`}},X={name:`Preset whose list stopped being read`,args:{sources:{...y(),errors:[{kind:`CamundaClusterPreset`,message:`watch failed`}],pending:[]}}},Z={name:`Presets that could not be read`,args:{sources:{...y(),clusterPresets:[],errors:[{kind:`CamundaClusterPreset`,message:`forbidden`}],pending:[]},secretsUnread:[`CamundaClusterPreset`]}},Q=[`UsedClusterPreset`,`UsedClusterPresetWithAnEditUnderReview`,`UnusedElasticsearchPresetWithDelete`,`GitMode`,`OldCopy`,`NotRead`],K.parameters={...K.parameters,docs:{...K.parameters?.docs,source:{originalSource:`{
  name: "Used cluster preset"
}`,...K.parameters?.docs?.source}}},q.parameters={...q.parameters,docs:{...q.parameters?.docs,source:{originalSource:`{
  name: "Used cluster preset with an edit under review",
  play: async ({
    canvasElement
  }) => {
    const canvas = within(canvasElement);
    const brokers = within(canvas.getByRole("region", {
      name: "Brokers settings"
    }));
    const replicas = within(brokers.getByRole("group", {
      name: "replicas"
    })).getByRole("spinbutton");
    await userEvent.clear(replicas);
    await userEvent.type(replicas, "5");
    await userEvent.click(canvas.getByRole("button", {
      name: "Review"
    }));
    await expect(await canvas.findByText("Pods roll")).toBeVisible();
  }
}`,...q.parameters?.docs?.source}}},J.parameters={...J.parameters,docs:{...J.parameters?.docs,source:{originalSource:`{
  name: "Unused Elasticsearch preset, with delete",
  args: {
    kind: "ElasticsearchClusterPreset",
    name: "standard"
  }
}`,...J.parameters?.docs?.source}}},Y.parameters={...Y.parameters,docs:{...Y.parameters?.docs,source:{originalSource:`{
  name: "Git mode",
  args: {
    mode: "git",
    name: "spare"
  }
}`,...Y.parameters?.docs?.source}}},X.parameters={...X.parameters,docs:{...X.parameters?.docs,source:{originalSource:`{
  name: "Preset whose list stopped being read",
  args: {
    sources: {
      ...presetFixtures(),
      errors: [{
        kind: "CamundaClusterPreset",
        message: "watch failed"
      }],
      pending: []
    }
  }
}`,...X.parameters?.docs?.source}}},Z.parameters={...Z.parameters,docs:{...Z.parameters?.docs,source:{originalSource:`{
  name: "Presets that could not be read",
  args: {
    sources: {
      ...presetFixtures(),
      clusterPresets: [],
      errors: [{
        kind: "CamundaClusterPreset",
        message: "forbidden"
      }],
      pending: []
    },
    secretsUnread: ["CamundaClusterPreset"]
  }
}`,...Z.parameters?.docs?.source}}}})))()}$();export{Y as GitMode,Z as NotRead,X as OldCopy,J as UnusedElasticsearchPresetWithDelete,K as UsedClusterPreset,q as UsedClusterPresetWithAnEditUnderReview,Q as __namedExportsOrder,G as default};