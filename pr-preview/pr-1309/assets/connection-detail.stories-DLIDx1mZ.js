import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./react-DZrhAQ_7.js";import{t as i}from"./jsx-runtime-CndCZlyt.js";import{P as ee,t as a}from"./policy-CxKhFhjl.js";import{r as o,t as te}from"./typed-confirm-DGus3VPE.js";import{n as ne,r as s,t as re}from"./not-read-S-1StbkR.js";import{r as c,t as ie}from"./status-chip-Beg0a7as.js";import{a as l,n as u,o as d,s as f}from"./claim-tab-4B29Hhhs.js";import{n as p,r as ae,t as oe}from"./toast-Bl8WA5_X.js";import{n as se,t as ce}from"./change-review-Bx4lOIkW.js";import{n as le,t as ue}from"./change-bar-CjOgC0MT.js";import"./claim-edit-BoX_HAHV.js";import{c as m,i as h,o as de,s as fe}from"./unread-CYVjxmMR.js";import{n as g}from"./cluster-edit-B5DzHzUl.js";import{E as pe,O as _,S as me,T as he,b as ge,k as _e,t as v,w as ve,x as ye}from"./usage-wpKqLFOx.js";import{i as y,n as b,r as x}from"./namespaced-secret-ref-picker-IK4TPz9d.js";import{o as S,t as be}from"./form-parts-DU-sWmAA.js";import{n as xe,t as C}from"./use-setup-editor-ChYThOtM.js";import{a as Se,f as Ce,h as w,l as we,m as Te,n as T,o as E,p as Ee,t as D,x as De}from"./fixtures-BKgfsjxV.js";import{a as O,c as k,i as Oe,o as A,r as ke,t as Ae}from"./tabs-D0ERXbqx.js";import{i as je,r as j}from"./connection-list-DcJFEaqp.js";import{n as M,t as Me}from"./contract-form-B46HDZOK.js";import{n as N,r as Ne}from"./impact-4qzWg68d.js";import{n as Pe,t as Fe}from"./users-table-BMYjAVU7.js";function Ie({secret:e}){return(0,P.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-1`,children:[(0,P.jsx)(`span`,{className:`font-mono text-sm [overflow-wrap:anywhere]`,children:e.namespace?`${e.namespace}/${e.name}`:e.name}),(0,P.jsx)(`dl`,{className:`grid grid-cols-[max-content_1fr] gap-x-3 gap-y-0.5 text-xs`,children:e.keys.map(([e,t])=>(0,P.jsxs)(`div`,{className:`contents`,children:[(0,P.jsx)(`dt`,{className:`text-muted`,children:e}),(0,P.jsx)(`dd`,{className:`font-mono text-text-2 [overflow-wrap:anywhere]`,children:t})]},e))})]})}var P;function F(){return(F=e((()=>{P=i()})))()}function Le({target:e,sources:t,mode:n,actions:r}){let i=O(t,e.kind),a=i.find(t=>t.metadata.name===e.name&&(e.namespace===void 0||t.metadata.namespace===e.namespace)),o=Ae.find(t=>t.kind===e.kind),s=xe({live:a,isNew:!1,listed:i.filter(t=>t.metadata.namespace===e.namespace).map(e=>e.metadata.name??``),draftOf:Te,listHref:ke(o.value),hrefOf:(t,n)=>Oe({kind:e.kind,namespace:n,name:t})}),[c,f]=(0,L.useState)(!1),{toast:p,show:se,dismiss:le}=ae(),h=ve(e.kind,m(t)),g=pe(e,t,m(t)),v=ye(t).get(ge(e))??[],y=ve(e.kind,t.unfresh??[]).length>0,{base:b,draft:x,reviewing:S,locked:C}=s,w=a??b,T=w&&me(w,je(t),t.planes),E=r!==void 0&&T!==void 0&&_(T),D=S?.kind===`delete`;S&&!c&&(!E||h.length>0||D&&(!a||v.length>0||g.length>0||y))&&s.cancel();let k=t.errors.map(e=>(0,I.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`Could not read `,e.kind,`: `,e.message]},e.kind));if(!w){let n=m(t).includes(e.kind);return(0,I.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[n&&(0,I.jsxs)(`header`,{className:`flex flex-col gap-2`,children:[(0,I.jsx)(`p`,{className:`text-sm text-muted`,children:o.label}),(0,I.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em] [overflow-wrap:anywhere]`,children:e.name})]}),k,n?(0,I.jsx)(re,{kinds:[e.kind]}):(0,I.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`The contract `,e.name,` does not exist.`]})]})}let A=ee(w.status?.conditions),j=Ee(e.kind,x),M=h.length>0?de(h):void 0,N=b?we(b,x):0;return(0,I.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[(0,I.jsxs)(`header`,{className:`flex flex-col gap-2`,children:[(0,I.jsx)(`p`,{className:`text-sm text-muted`,children:o.label}),(0,I.jsxs)(`div`,{className:`flex flex-wrap items-center gap-3`,children:[(0,I.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em] [overflow-wrap:anywhere]`,children:e.name}),(0,I.jsx)(ie,{condition:A})]}),e.namespace!==void 0&&(0,I.jsx)(`p`,{className:`font-mono text-sm text-muted`,children:e.namespace})]}),E&&!n&&(0,I.jsx)(`p`,{role:`alert`,className:`text-sm text-bad`,children:`Changes are off: the fleet manager could not read its settings.`}),k,!a&&(0,I.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`The contract `,e.name,` was deleted.`]}),a&&m(t).includes(e.kind)&&(0,I.jsx)(ne,{noun:`contract`}),(0,I.jsxs)(`div`,{className:`grid gap-4 lg:grid-cols-2`,children:[(0,I.jsx)(u,{label:`Status`,children:A?(0,I.jsxs)(d,{children:[(0,I.jsx)(l,{label:`Reason`,children:A.reason||`None`}),(0,I.jsx)(l,{label:`Message`,children:A.message||`None`})]}):(0,I.jsx)(`p`,{className:`text-sm text-muted`,children:`No status yet`})}),(0,I.jsx)(u,{label:`Writer`,children:(0,I.jsxs)(`div`,{className:`flex flex-col gap-1 text-sm`,children:[T&&(0,I.jsx)(`p`,{children:_e(T)}),T&&!_(T)&&(0,I.jsxs)(`p`,{className:`text-muted`,children:[`Managed by `,_e(T),`. Change it there.`]})]})})]}),E?(0,I.jsx)(`fieldset`,{disabled:C||!a||!n,className:`flex min-w-0 flex-col gap-4`,children:(0,I.jsxs)(be,{title:`Settings`,children:[M&&(0,I.jsx)(`p`,{className:`text-sm text-muted`,children:M}),(0,I.jsx)(Me,{kind:e.kind,namespace:e.namespace,draft:x,errors:j,namespaces:t.namespaces.map(e=>e.metadata?.name??``),databaseServerConfigs:m(t).includes(`DatabaseServerConfig`)?void 0:O(t,`DatabaseServerConfig`).filter(t=>t.metadata.namespace===e.namespace).map(e=>e.metadata.name??``),onChange:e=>s.setDraft(()=>e)})]})},`settings-${s.generation}`):(0,I.jsx)(u,{label:`Settings`,children:(0,I.jsx)(d,{children:Se(w).map(e=>(0,I.jsx)(l,{label:e.label,note:e.note,children:e.secret?(0,I.jsx)(Ie,{secret:e.secret}):e.value},e.label))})}),(0,I.jsx)(u,{label:`Used by`,children:(0,I.jsx)(Fe,{users:v,unread:h,waiting:g})}),E&&a&&(0,I.jsx)(`fieldset`,{disabled:C||!n,className:`flex min-w-0 flex-col gap-4`,children:(0,I.jsx)(be,{title:`Delete the contract`,children:h.length>0?(0,I.jsx)(`p`,{className:`text-sm text-muted`,children:fe(h)}):v.length>0?(0,I.jsx)(`p`,{className:`text-sm text-muted`,children:`Delete is possible when no resource uses this contract.`}):g.length>0?(0,I.jsx)(`p`,{className:`text-sm text-muted`,children:he(g)}):y?(0,I.jsx)(`p`,{className:`text-sm text-muted`,children:`Delete is possible when the fleet manager has the current lists.`}):(0,I.jsxs)(te,{name:e.name,confirmLabel:`Review the delete`,onConfirm:()=>s.review({change:Ce(a),kind:`delete`}),children:[`The contract `,e.name,` is deleted.`]})})},`delete-${s.generation}`),E&&S&&n?(0,I.jsx)(`section`,{"aria-label":D?`Review the delete`:`Review the contract`,className:`rounded-md border border-border bg-panel p-5`,children:(0,I.jsx)(ce,{change:S.change,mode:n,diffLabel:`Changes to the contract`,effects:D?[`The contract ${e.name} is deleted.`,...n===`git`?[`In Git mode the delete is a commit that removes the file of the contract. GitOps must prune the ${e.kind} to delete it from the cluster.`]:[]]:Ne(e.kind,v),confirm:D?{label:`Delete the contract`,gitLabel:`Push the delete to Git`,danger:!0}:{label:`Save`},savedMessage:D?`The contract ${e.name} is deleted.`:`The contract ${e.name} is saved.`,preview:r.previewChange,apply:r.applyChange,show:(t,n)=>{se(t,n),s.written(t,e.name,e.namespace)},onCancel:s.cancel,onWriting:f})}):E&&N>0&&!C&&b&&(0,I.jsx)(ue,{count:N,blocked:M??j[0]?.message,onDiscard:s.discard,onReview:()=>s.review({change:De(b,x),kind:`save`})}),p&&(0,I.jsx)(`div`,{className:`fixed right-4 bottom-4 z-20`,children:(0,I.jsx)(oe,{result:p,onDismiss:le})})]})}var I,L;function R(){return(R=e((()=>{I=i(),L=r(),f(),g(),le(),se(),s(),c(),p(),o(),S(),C(),h(),v(),j(),M(),w(),E(),a(),N(),F(),k(),A(),Pe()})))()}var z,Re,B,V,ze,Be,H,Ve,U,W,G,K,q,J,Y,He,X,Z,Q,$,Ue;function We(){return(We=e((()=>{n(),z=i(),x(),R(),T(),t(),{expect:Re,fn:B,userEvent:V,within:ze}=__STORYBOOK_MODULE_TEST__,Be=y({"team-a":[{name:`postgres-admin`,keys:[`username`,`password`]},{name:`orders-db`,keys:[`user`,`pass`]}]}),H={previewChange:B(async e=>({objects:[...e.apply,...e.delete??[]].map(e=>{let t=`metadata`in e?{...e.metadata,apiVersion:e.apiVersion,kind:e.kind}:e;return{ref:{apiVersion:t.apiVersion,kind:t.kind,namespace:t.namespace,name:t.name},diff:[{op:`added`,text:`host: pg-2.team-a`}]}}),errors:[]})),applyChange:B(async()=>({ok:!0,mode:`direct`}))},Ve={title:`setup/connections/ConnectionDetail`,component:Le,args:{target:{kind:`SearchConfig`,namespace:`team-a`,name:`shared-es`},sources:{...D(),errors:[]}},decorators:[e=>(0,z.jsx)(b.Provider,{value:Be,children:(0,z.jsx)(e,{})})]},U={name:`Created by hand`},W={name:`Managed by an Elasticsearch cluster`,args:{target:{kind:`SearchConfig`,namespace:`team-a`,name:`orders-es`}}},G={name:`Written by a registration`,args:{target:{kind:`ObjectStorageConfig`,namespace:`team-a`,name:`orders-backup`}}},K={name:`Kept from a registration`,args:{target:{kind:`ObjectStorageConfig`,namespace:`team-a`,name:`old-backup`}}},q={name:`Management Identity of a plane`,args:{target:{kind:`ManagementAuthConfig`,name:`plane-a-optimize`}}},J={name:`Database server with default keys`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`}}},Y={name:`Not ready`,args:{target:{kind:`DatabaseConfig`,namespace:`team-a`,name:`orders-db`},sources:{...D(),databaseConfigs:D().databaseConfigs.map(e=>e.metadata.name===`orders-db`?{...e,status:{conditions:[{type:`Ready`,status:`False`,reason:`MissingSecret`,message:`Secret "orders-db" has no key "pass"`,lastTransitionTime:`2026-11-10T09:00:00Z`}]}}:e),errors:[]}}},He={...D(),databaseConfigs:[],errors:[]},X={name:`Editing a contract created by hand`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`},mode:`direct`,actions:H}},Z={name:`Review of a save`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`},mode:`direct`,actions:H},play:async({canvasElement:e})=>{let t=ze(e),n=t.getByLabelText(`Host`);await V.clear(n),await V.type(n,`pg-2.team-a`),await V.click(t.getByRole(`button`,{name:`Review`})),await Re(await t.findByRole(`region`,{name:`Review the contract`})).toBeVisible()}},Q={name:`Delete of an unused contract`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`},sources:He,mode:`direct`,actions:H}},$={name:`Delete refused for a used contract`,args:{target:{kind:`DatabaseConfig`,namespace:`team-a`,name:`orders-db`},sources:{...D(),clusters:[...D().clusters,{apiVersion:`core.camunda.io/v1`,kind:`CamundaCluster`,metadata:{namespace:`team-a`,name:`orders-rdbms`},spec:{storage:{database:`orders-db`}}}],errors:[]},mode:`direct`,actions:H}},Ue=[`CreatedByHand`,`ManagedByAnElasticsearchCluster`,`WrittenByARegistration`,`KeptFromARegistration`,`ManagementIdentityOfAPlane`,`DatabaseServerWithDefaultKeys`,`NotReady`,`EditingAContractCreatedByHand`,`ReviewOfASave`,`DeleteOfAnUnusedContract`,`DeleteRefusedForAUsedContract`],U.parameters={...U.parameters,docs:{...U.parameters?.docs,source:{originalSource:`{ name: "Created by hand" }`,...U.parameters?.docs?.source}}},W.parameters={...W.parameters,docs:{...W.parameters?.docs,source:{originalSource:`{
  name: "Managed by an Elasticsearch cluster",
  args: {
    target: {
      kind: "SearchConfig",
      namespace: "team-a",
      name: "orders-es",
    },
  },
}`,...W.parameters?.docs?.source}}},G.parameters={...G.parameters,docs:{...G.parameters?.docs,source:{originalSource:`{
  name: "Written by a registration",
  args: {
    target: {
      kind: "ObjectStorageConfig",
      namespace: "team-a",
      name: "orders-backup",
    },
  },
}`,...G.parameters?.docs?.source}}},K.parameters={...K.parameters,docs:{...K.parameters?.docs,source:{originalSource:`{
  name: "Kept from a registration",
  args: {
    target: {
      kind: "ObjectStorageConfig",
      namespace: "team-a",
      name: "old-backup",
    },
  },
}`,...K.parameters?.docs?.source}}},q.parameters={...q.parameters,docs:{...q.parameters?.docs,source:{originalSource:`{
  name: "Management Identity of a plane",
  args: { target: { kind: "ManagementAuthConfig", name: "plane-a-optimize" } },
}`,...q.parameters?.docs?.source}}},J.parameters={...J.parameters,docs:{...J.parameters?.docs,source:{originalSource:`{
  name: "Database server with default keys",
  args: {
    target: {
      kind: "DatabaseServerConfig",
      namespace: "team-a",
      name: "postgres",
    },
  },
}`,...J.parameters?.docs?.source}}},Y.parameters={...Y.parameters,docs:{...Y.parameters?.docs,source:{originalSource:`{
  name: "Not ready",
  args: {
    target: { kind: "DatabaseConfig", namespace: "team-a", name: "orders-db" },
    sources: {
      ...connectionFixtures(),
      databaseConfigs: connectionFixtures().databaseConfigs.map((c) =>
        c.metadata.name === "orders-db"
          ? {
              ...c,
              status: {
                conditions: [
                  {
                    type: "Ready",
                    status: "False" as const,
                    reason: "MissingSecret",
                    message: 'Secret "orders-db" has no key "pass"',
                    lastTransitionTime: "2026-11-10T09:00:00Z",
                  },
                ],
              },
            }
          : c,
      ),
      errors: [],
    },
  },
}`,...Y.parameters?.docs?.source}}},X.parameters={...X.parameters,docs:{...X.parameters?.docs,source:{originalSource:`{
  name: "Editing a contract created by hand",
  args: {
    target: {
      kind: "DatabaseServerConfig",
      namespace: "team-a",
      name: "postgres",
    },
    mode: "direct",
    actions,
  },
}`,...X.parameters?.docs?.source}}},Z.parameters={...Z.parameters,docs:{...Z.parameters?.docs,source:{originalSource:`{
  name: "Review of a save",
  args: {
    target: {
      kind: "DatabaseServerConfig",
      namespace: "team-a",
      name: "postgres",
    },
    mode: "direct",
    actions,
  },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    const host = canvas.getByLabelText("Host");
    await userEvent.clear(host);
    await userEvent.type(host, "pg-2.team-a");
    await userEvent.click(canvas.getByRole("button", { name: "Review" }));
    await expect(
      await canvas.findByRole("region", { name: "Review the contract" }),
    ).toBeVisible();
  },
}`,...Z.parameters?.docs?.source}}},Q.parameters={...Q.parameters,docs:{...Q.parameters?.docs,source:{originalSource:`{
  name: "Delete of an unused contract",
  args: {
    target: {
      kind: "DatabaseServerConfig",
      namespace: "team-a",
      name: "postgres",
    },
    sources: unusedServer,
    mode: "direct",
    actions,
  },
}`,...Q.parameters?.docs?.source}}},$.parameters={...$.parameters,docs:{...$.parameters?.docs,source:{originalSource:`{
  name: "Delete refused for a used contract",
  args: {
    target: { kind: "DatabaseConfig", namespace: "team-a", name: "orders-db" },
    sources: {
      ...connectionFixtures(),
      clusters: [
        ...connectionFixtures().clusters,
        {
          apiVersion: "core.camunda.io/v1",
          kind: "CamundaCluster",
          metadata: { namespace: "team-a", name: "orders-rdbms" },
          spec: { storage: { database: "orders-db" } },
        },
      ],
      errors: [],
    },
    mode: "direct",
    actions,
  },
}`,...$.parameters?.docs?.source}}}})))()}We();export{U as CreatedByHand,J as DatabaseServerWithDefaultKeys,Q as DeleteOfAnUnusedContract,$ as DeleteRefusedForAUsedContract,X as EditingAContractCreatedByHand,K as KeptFromARegistration,W as ManagedByAnElasticsearchCluster,q as ManagementIdentityOfAPlane,Y as NotReady,Z as ReviewOfASave,G as WrittenByARegistration,Ue as __namedExportsOrder,Ve as default};