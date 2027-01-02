import{n as e}from"./rolldown-runtime-BFuRBzZv.js";import{n as t,t as u}from"./runtime-JFDTvmPg.js";import{t as d}from"./react-CZ2p1054.js";import{t as w}from"./jsx-runtime-CGaD2xCj.js";import{P as ee,t as l}from"./policy-DUBUUyf0.js";import{r,t as te}from"./typed-confirm-oiCqKjqc.js";import{n as ne,r as f,t as re}from"./not-read-D38qe2O2.js";import{r as m,t as ie}from"./status-chip-dqfuZ35I.js";import{a,n,o,s}from"./claim-tab-TGfY54Gh.js";import{n as p,r as ae,t as oe}from"./toast-BdakcCjc.js";import{n as se,t as ce}from"./change-review-BO7iG6ge.js";import{n as le,t as ue}from"./change-bar-sJizHN2L.js";import"./claim-edit-yh4FAdad.js";import{c,i,o as de,s as et}from"./unread-ByNnYbew.js";import{n as g}from"./cluster-edit-K4Dv5Nkx.js";import{A,C as tt,D as nt,E as rt,S as it,T as at,k as ot,t as v,x as st}from"./usage-BKDAwcF6.js";import{i as y,n as b,r as x}from"./namespaced-secret-ref-picker-BCA9txI5.js";import{o as S,t as ct}from"./form-parts-ayffPPb9.js";import{n as lt,t as C}from"./use-setup-editor-VFa81pxw.js";import{a as ut,f as dt,h,l as en,m as tn,n as T,o as E,p as nn,t as D,x as rn}from"./fixtures-BhCn7LH2.js";import{a as O,c as k,i as an,o as _,r as on,t as sn}from"./tabs-CKV1Gw_c.js";import{i as cn,r as j}from"./connection-list-0KGsUJ7z.js";import{n as M,t as ln}from"./contract-form-Gln6S35s.js";import{n as N,r as un}from"./impact-D-pcNfp0.js";import{n as dn,t as er}from"./users-table-CGxb2qal.js";function tr({secret:e}){return(0,P.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-1`,children:[(0,P.jsx)(`span`,{className:`font-mono text-sm [overflow-wrap:anywhere]`,children:e.namespace?`${e.namespace}/${e.name}`:e.name}),(0,P.jsx)(`dl`,{className:`grid grid-cols-[max-content_1fr] gap-x-3 gap-y-0.5 text-xs`,children:e.keys.map(([e,t])=>(0,P.jsxs)(`div`,{className:`contents`,children:[(0,P.jsx)(`dt`,{className:`text-muted`,children:e}),(0,P.jsx)(`dd`,{className:`font-mono text-text-2 [overflow-wrap:anywhere]`,children:t})]},e))})]})}var P;function F(){return(F=e((()=>{P=w()})))()}function nr({target:e,sources:t,mode:u,actions:d}){let w=O(t,e.kind),l=w.find(t=>t.metadata.name===e.name&&(e.namespace===void 0||t.metadata.namespace===e.namespace)),r=sn.find(t=>t.kind===e.kind),f=lt({live:l,isNew:!1,listed:w.filter(t=>t.metadata.namespace===e.namespace).map(e=>e.metadata.name??``),draftOf:tn,listHref:on(r.value),hrefOf:(t,u)=>an({kind:e.kind,namespace:u,name:t})}),[m,s]=(0,L.useState)(!1),{toast:p,show:se,dismiss:le}=ae(),i=at(e.kind,c(t)),g=nt(e,t,c(t)),v=it(t).get(st(e))??[],y=at(e.kind,t.unfresh??[]).length>0,{base:b,draft:x,reviewing:S,locked:C}=f,h=l??b,T=h&&tt(h,cn(t),t.planes),E=d!==void 0&&T!==void 0&&ot(T),D=S?.kind===`delete`;S&&!m&&(!E||i.length>0||D&&(!l||v.length>0||g.length>0||y))&&f.cancel();let k=t.errors.map(e=>(0,I.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`Could not read `,e.kind,`: `,e.message]},e.kind));if(!h){let u=c(t).includes(e.kind);return(0,I.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[u&&(0,I.jsxs)(`header`,{className:`flex flex-col gap-2`,children:[(0,I.jsx)(`p`,{className:`text-sm text-muted`,children:r.label}),(0,I.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em] [overflow-wrap:anywhere]`,children:e.name})]}),k,u?(0,I.jsx)(re,{kinds:[e.kind]}):(0,I.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`The contract `,e.name,` does not exist.`]})]})}let _=ee(h.status?.conditions),j=nn(e.kind,x),M=i.length>0?de(i):void 0,N=b?en(b,x):0;return(0,I.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[(0,I.jsxs)(`header`,{className:`flex flex-col gap-2`,children:[(0,I.jsx)(`p`,{className:`text-sm text-muted`,children:r.label}),(0,I.jsxs)(`div`,{className:`flex flex-wrap items-center gap-3`,children:[(0,I.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em] [overflow-wrap:anywhere]`,children:e.name}),(0,I.jsx)(ie,{condition:_})]}),e.namespace!==void 0&&(0,I.jsx)(`p`,{className:`font-mono text-sm text-muted`,children:e.namespace})]}),E&&!u&&(0,I.jsx)(`p`,{role:`alert`,className:`text-sm text-bad`,children:`Changes are off: the fleet manager could not read its settings.`}),k,!l&&(0,I.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`The contract `,e.name,` was deleted.`]}),l&&c(t).includes(e.kind)&&(0,I.jsx)(ne,{noun:`contract`}),(0,I.jsxs)(`div`,{className:`grid gap-4 lg:grid-cols-2`,children:[(0,I.jsx)(n,{label:`Status`,children:_?(0,I.jsxs)(o,{children:[(0,I.jsx)(a,{label:`Reason`,children:_.reason||`None`}),(0,I.jsx)(a,{label:`Message`,children:_.message||`None`})]}):(0,I.jsx)(`p`,{className:`text-sm text-muted`,children:`No status yet`})}),(0,I.jsx)(n,{label:`Writer`,children:(0,I.jsxs)(`div`,{className:`flex flex-col gap-1 text-sm`,children:[T&&(0,I.jsx)(`p`,{children:A(T)}),T&&!ot(T)&&(0,I.jsxs)(`p`,{className:`text-muted`,children:[`Managed by `,A(T),`. Change it there.`]})]})})]}),E?(0,I.jsx)(`fieldset`,{disabled:C||!l||!u,className:`flex min-w-0 flex-col gap-4`,children:(0,I.jsxs)(ct,{title:`Settings`,children:[M&&(0,I.jsx)(`p`,{className:`text-sm text-muted`,children:M}),(0,I.jsx)(ln,{kind:e.kind,namespace:e.namespace,draft:x,errors:j,namespaces:t.namespaces.map(e=>e.metadata?.name??``),databaseServerConfigs:c(t).includes(`DatabaseServerConfig`)?void 0:O(t,`DatabaseServerConfig`).filter(t=>t.metadata.namespace===e.namespace).map(e=>e.metadata.name??``),onChange:e=>f.setDraft(()=>e)})]})},`settings-${f.generation}`):(0,I.jsx)(n,{label:`Settings`,children:(0,I.jsx)(o,{children:ut(h).map(e=>(0,I.jsx)(a,{label:e.label,note:e.note,children:e.secret?(0,I.jsx)(tr,{secret:e.secret}):e.value},e.label))})}),(0,I.jsx)(n,{label:`Used by`,children:(0,I.jsx)(er,{users:v,unread:i,waiting:g})}),E&&l&&(0,I.jsx)(`fieldset`,{disabled:C||!u,className:`flex min-w-0 flex-col gap-4`,children:(0,I.jsx)(ct,{title:`Delete the contract`,children:i.length>0?(0,I.jsx)(`p`,{className:`text-sm text-muted`,children:et(i)}):v.length>0?(0,I.jsx)(`p`,{className:`text-sm text-muted`,children:`Delete is possible when no resource uses this contract.`}):g.length>0?(0,I.jsx)(`p`,{className:`text-sm text-muted`,children:rt(g)}):y?(0,I.jsx)(`p`,{className:`text-sm text-muted`,children:`Delete is possible when the fleet manager has the current lists.`}):(0,I.jsxs)(te,{name:e.name,confirmLabel:`Review the delete`,onConfirm:()=>f.review({change:dt(l),kind:`delete`}),children:[`The contract `,e.name,` is deleted.`]})})},`delete-${f.generation}`),E&&S&&u?(0,I.jsx)(`section`,{"aria-label":D?`Review the delete`:`Review the contract`,className:`rounded-md border border-border bg-panel p-5`,children:(0,I.jsx)(ce,{change:S.change,mode:u,diffLabel:`Changes to the contract`,effects:D?[`The contract ${e.name} is deleted.`,...u===`git`?[`In Git mode the delete is a commit that removes the file of the contract. GitOps must prune the ${e.kind} to delete it from the cluster.`]:[]]:un(e.kind,v),confirm:D?{label:`Delete the contract`,gitLabel:`Push the delete to Git`,danger:!0}:{label:`Save`},savedMessage:D?`The contract ${e.name} is deleted.`:`The contract ${e.name} is saved.`,preview:d.previewChange,apply:d.applyChange,show:(t,u)=>{se(t,u),f.written(t,e.name,e.namespace)},onCancel:f.cancel,onWriting:s})}):E&&N>0&&!C&&b&&(0,I.jsx)(ue,{count:N,blocked:M??j[0]?.message,onDiscard:f.discard,onReview:()=>f.review({change:rn(b,x),kind:`save`})}),p&&(0,I.jsx)(`div`,{className:`fixed right-4 bottom-4 z-20`,children:(0,I.jsx)(oe,{result:p,onDismiss:le})})]})}var I,L;function R(){return(R=e((()=>{I=w(),L=d(),s(),g(),le(),se(),f(),m(),p(),r(),S(),C(),i(),v(),j(),M(),h(),E(),l(),N(),F(),k(),_(),dn()})))()}var z,rr,B,V,ir,ar,H,or,U,W,G,K,q,J,Y,sr,X,Z,Q,$,cr;function lr(){return(lr=e((()=>{u(),z=w(),x(),R(),T(),t(),{expect:rr,fn:B,userEvent:V,within:ir}=__STORYBOOK_MODULE_TEST__,ar=y({"team-a":[{name:`postgres-admin`,keys:[`username`,`password`]},{name:`orders-db`,keys:[`user`,`pass`]}]}),H={previewChange:B(async e=>({objects:[...e.apply,...e.delete??[]].map(e=>{let t=`metadata`in e?{...e.metadata,apiVersion:e.apiVersion,kind:e.kind}:e;return{ref:{apiVersion:t.apiVersion,kind:t.kind,namespace:t.namespace,name:t.name},diff:[{op:`added`,text:`host: pg-2.team-a`}]}}),errors:[]})),applyChange:B(async()=>({ok:!0,mode:`direct`}))},or={title:`setup/connections/ConnectionDetail`,component:nr,args:{target:{kind:`SearchConfig`,namespace:`team-a`,name:`shared-es`},sources:{...D(),errors:[]}},decorators:[e=>(0,z.jsx)(b.Provider,{value:ar,children:(0,z.jsx)(e,{})})]},U={name:`Created by hand`},W={name:`Managed by a search server`,args:{target:{kind:`SearchConfig`,namespace:`team-a`,name:`orders-search`}}},G={name:`Written by a registration`,args:{target:{kind:`ObjectStorageConfig`,namespace:`team-a`,name:`orders-backup`}}},K={name:`Kept from a registration`,args:{target:{kind:`ObjectStorageConfig`,namespace:`team-a`,name:`old-backup`}}},q={name:`Management Identity of a plane`,args:{target:{kind:`ManagementAuthConfig`,name:`plane-a-optimize`}}},J={name:`Database server with default keys`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`}}},Y={name:`Not ready`,args:{target:{kind:`DatabaseConfig`,namespace:`team-a`,name:`orders-db`},sources:{...D(),databaseConfigs:D().databaseConfigs.map(e=>e.metadata.name===`orders-db`?{...e,status:{conditions:[{type:`Ready`,status:`False`,reason:`MissingSecret`,message:`Secret "orders-db" has no key "pass"`,lastTransitionTime:`2026-11-10T09:00:00Z`}]}}:e),errors:[]}}},sr={...D(),databaseConfigs:[],errors:[]},X={name:`Editing a contract created by hand`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`},mode:`direct`,actions:H}},Z={name:`Review of a save`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`},mode:`direct`,actions:H},play:async({canvasElement:e})=>{let t=ir(e),u=t.getByLabelText(`Host`);await V.clear(u),await V.type(u,`pg-2.team-a`),await V.click(t.getByRole(`button`,{name:`Review`})),await rr(await t.findByRole(`region`,{name:`Review the contract`})).toBeVisible()}},Q={name:`Delete of an unused contract`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`},sources:sr,mode:`direct`,actions:H}},$={name:`Delete refused for a used contract`,args:{target:{kind:`DatabaseConfig`,namespace:`team-a`,name:`orders-db`},sources:{...D(),clusters:[...D().clusters,{apiVersion:`core.camunda.io/v1`,kind:`CamundaCluster`,metadata:{namespace:`team-a`,name:`orders-rdbms`},spec:{storage:{database:`orders-db`}}}],errors:[]},mode:`direct`,actions:H}},cr=[`CreatedByHand`,`ManagedByASearchServer`,`WrittenByARegistration`,`KeptFromARegistration`,`ManagementIdentityOfAPlane`,`DatabaseServerWithDefaultKeys`,`NotReady`,`EditingAContractCreatedByHand`,`ReviewOfASave`,`DeleteOfAnUnusedContract`,`DeleteRefusedForAUsedContract`],U.parameters={...U.parameters,docs:{...U.parameters?.docs,source:{originalSource:`{ name: "Created by hand" }`,...U.parameters?.docs?.source}}},W.parameters={...W.parameters,docs:{...W.parameters?.docs,source:{originalSource:`{
  name: "Managed by a search server",
  args: {
    target: {
      kind: "SearchConfig",
      namespace: "team-a",
      name: "orders-search",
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
}`,...$.parameters?.docs?.source}}}})))()}lr();export{U as CreatedByHand,J as DatabaseServerWithDefaultKeys,Q as DeleteOfAnUnusedContract,$ as DeleteRefusedForAUsedContract,X as EditingAContractCreatedByHand,K as KeptFromARegistration,W as ManagedByASearchServer,q as ManagementIdentityOfAPlane,Y as NotReady,Z as ReviewOfASave,G as WrittenByARegistration,cr as __namedExportsOrder,or as default};