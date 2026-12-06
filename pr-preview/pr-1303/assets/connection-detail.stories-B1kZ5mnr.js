import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./react-DZrhAQ_7.js";import{t as n}from"./jsx-runtime-CndCZlyt.js";import{P as ee,t as r}from"./policy-BE1eVqb-.js";import{r as i,t as te}from"./typed-confirm-RDkZef2P.js";import{n as ne,r as a,t as re}from"./not-read-C3y41HUw.js";import{r as o,t as ie}from"./status-chip-D46gt3xW.js";import{a as s,n as c,o as ae,s as l}from"./claim-tab-krUWvuKS.js";import{n as u,r as oe,t as se}from"./toast-CCDii9Bu.js";import{n as ce,t as le}from"./change-review-DChGNz7u.js";import{n as d,t as ue}from"./change-bar-Cfg6R2kR.js";import"./claim-edit-VhHDhDQB.js";import{c as de,i as fe,l as f,s as pe}from"./unread-K7aHi6-q.js";import{n as me}from"./cluster-edit-DxXAKmoo.js";import{E as he,O as ge,S as _e,T as ve,b as ye,k as be,t as p,w as m,x as xe}from"./usage-BfKVrkWY.js";import{i as h,n as g,r as _}from"./namespaced-secret-ref-picker-a2ZHphsl.js";import{o as v,t as Se}from"./form-parts-CwLyMXo9.js";import{n as Ce,t as y}from"./use-setup-editor-CYTLyMG0.js";import{a as we,f as Te,h as b,l as Ee,m as De,n as x,o as S,p as Oe,t as C,x as ke}from"./fixtures-CCTL5cHE.js";import{a as Ae,c as w,i as je,o as T,r as Me,t as Ne}from"./tabs-BIX9x73o.js";import{i as Pe,r as E}from"./connection-list-aYj-BdF9.js";import{n as D,t as Fe}from"./contract-form-BCRPC7ap.js";import{n as O,r as Ie}from"./impact-4qzWg68d.js";import{n as k,t as Le}from"./users-table-DwJ7Ylni.js";function A({secret:e}){return(0,j.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-1`,children:[(0,j.jsx)(`span`,{className:`font-mono text-sm [overflow-wrap:anywhere]`,children:e.namespace?`${e.namespace}/${e.name}`:e.name}),(0,j.jsx)(`dl`,{className:`grid grid-cols-[max-content_1fr] gap-x-3 gap-y-0.5 text-xs`,children:e.keys.map(([e,t])=>(0,j.jsxs)(`div`,{className:`contents`,children:[(0,j.jsx)(`dt`,{className:`text-muted`,children:e}),(0,j.jsx)(`dd`,{className:`font-mono text-text-2 [overflow-wrap:anywhere]`,children:t})]},e))})]})}var j;function M(){return(M=e((()=>{j=n(),A.__docgenInfo={description:`SecretRefView shows one Secret reference: the Secret, with its namespace
when it has one, and each key that the contract reads. It shows names
and keys only, never a value.`,methods:[],displayName:`SecretRefView`,props:{secret:{required:!0,tsType:{name:`signature`,type:`object`,raw:`{
  namespace?: string;
  name: string;
  keys: readonly (readonly [label: string, key: string])[];
}`,signature:{properties:[{key:`namespace`,value:{name:`string`,required:!1}},{key:`name`,value:{name:`string`,required:!0}},{key:`keys`,value:{name:`unknown`,required:!0}}]}},description:``}}}})))()}function N({target:e,sources:t,mode:n,actions:r}){let i=Ae(t,e.kind),a=i.find(t=>t.metadata.name===e.name&&(e.namespace===void 0||t.metadata.namespace===e.namespace)),o=Ne.find(t=>t.kind===e.kind),l=Ce({live:a,isNew:!1,listed:i.filter(t=>t.metadata.namespace===e.namespace).map(e=>e.metadata.name??``),draftOf:De,listHref:Me(o.value),hrefOf:(t,n)=>je({kind:e.kind,namespace:n,name:t})}),[u,ce]=(0,F.useState)(!1),{toast:d,show:fe,dismiss:me}=oe(),p=m(e.kind,f(t)),h=he(e,t,f(t)),g=xe(t).get(ye(e))??[],_=m(e.kind,t.unfresh??[]).length>0,{base:v,draft:y,reviewing:b,locked:x}=l,S=a??v,C=S&&_e(S,Pe(t),t.planes),w=r!==void 0&&C!==void 0&&ge(C),T=b?.kind===`delete`;b&&!u&&(!w||p.length>0||T&&(!a||g.length>0||h.length>0||_))&&l.cancel();let E=t.errors.map(e=>(0,P.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`Could not read `,e.kind,`: `,e.message]},e.kind));if(!S){let n=f(t).includes(e.kind);return(0,P.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[n&&(0,P.jsxs)(`header`,{className:`flex flex-col gap-2`,children:[(0,P.jsx)(`p`,{className:`text-sm text-muted`,children:o.label}),(0,P.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em] [overflow-wrap:anywhere]`,children:e.name})]}),E,n?(0,P.jsx)(re,{kinds:[e.kind]}):(0,P.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`The contract `,e.name,` does not exist.`]})]})}let D=ee(S.status?.conditions),O=Oe(e.kind,y),k=p.length>0?pe(p):void 0,j=v?Ee(v,y):0;return(0,P.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[(0,P.jsxs)(`header`,{className:`flex flex-col gap-2`,children:[(0,P.jsx)(`p`,{className:`text-sm text-muted`,children:o.label}),(0,P.jsxs)(`div`,{className:`flex flex-wrap items-center gap-3`,children:[(0,P.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em] [overflow-wrap:anywhere]`,children:e.name}),(0,P.jsx)(ie,{condition:D})]}),e.namespace!==void 0&&(0,P.jsx)(`p`,{className:`font-mono text-sm text-muted`,children:e.namespace})]}),w&&!n&&(0,P.jsx)(`p`,{role:`alert`,className:`text-sm text-bad`,children:`Changes are off: the fleet manager could not read its settings.`}),E,!a&&(0,P.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`The contract `,e.name,` was deleted.`]}),a&&f(t).includes(e.kind)&&(0,P.jsx)(ne,{noun:`contract`}),(0,P.jsxs)(`div`,{className:`grid gap-4 lg:grid-cols-2`,children:[(0,P.jsx)(c,{label:`Status`,children:D?(0,P.jsxs)(ae,{children:[(0,P.jsx)(s,{label:`Reason`,children:D.reason||`None`}),(0,P.jsx)(s,{label:`Message`,children:D.message||`None`})]}):(0,P.jsx)(`p`,{className:`text-sm text-muted`,children:`No status yet`})}),(0,P.jsx)(c,{label:`Writer`,children:(0,P.jsxs)(`div`,{className:`flex flex-col gap-1 text-sm`,children:[C&&(0,P.jsx)(`p`,{children:be(C)}),C&&!ge(C)&&(0,P.jsxs)(`p`,{className:`text-muted`,children:[`Managed by `,be(C),`. Change it there.`]})]})})]}),w?(0,P.jsx)(`fieldset`,{disabled:x||!a||!n,className:`flex min-w-0 flex-col gap-4`,children:(0,P.jsxs)(Se,{title:`Settings`,children:[k&&(0,P.jsx)(`p`,{className:`text-sm text-muted`,children:k}),(0,P.jsx)(Fe,{kind:e.kind,namespace:e.namespace,draft:y,errors:O,namespaces:t.namespaces.map(e=>e.metadata?.name??``),databaseServerConfigs:f(t).includes(`DatabaseServerConfig`)?void 0:Ae(t,`DatabaseServerConfig`).filter(t=>t.metadata.namespace===e.namespace).map(e=>e.metadata.name??``),onChange:e=>l.setDraft(()=>e)})]})},`settings-${l.generation}`):(0,P.jsx)(c,{label:`Settings`,children:(0,P.jsx)(ae,{children:we(S).map(e=>(0,P.jsx)(s,{label:e.label,note:e.note,children:e.secret?(0,P.jsx)(A,{secret:e.secret}):e.value},e.label))})}),(0,P.jsx)(c,{label:`Used by`,children:(0,P.jsx)(Le,{users:g,unread:p,waiting:h})}),w&&a&&(0,P.jsx)(`fieldset`,{disabled:x||!n,className:`flex min-w-0 flex-col gap-4`,children:(0,P.jsx)(Se,{title:`Delete the contract`,children:p.length>0?(0,P.jsx)(`p`,{className:`text-sm text-muted`,children:de(p)}):g.length>0?(0,P.jsx)(`p`,{className:`text-sm text-muted`,children:`Delete is possible when no resource uses this contract.`}):h.length>0?(0,P.jsx)(`p`,{className:`text-sm text-muted`,children:ve(h)}):_?(0,P.jsx)(`p`,{className:`text-sm text-muted`,children:`Delete is possible when the fleet manager has the current lists.`}):(0,P.jsxs)(te,{name:e.name,confirmLabel:`Review the delete`,onConfirm:()=>l.review({change:Te(a),kind:`delete`}),children:[`The contract `,e.name,` is deleted.`]})})},`delete-${l.generation}`),w&&b&&n?(0,P.jsx)(`section`,{"aria-label":T?`Review the delete`:`Review the contract`,className:`rounded-md border border-border bg-panel p-5`,children:(0,P.jsx)(le,{change:b.change,mode:n,diffLabel:`Changes to the contract`,effects:T?[`The contract ${e.name} is deleted.`,...n===`git`?[`In Git mode the delete is a commit that removes the file of the contract. GitOps must prune the ${e.kind} to delete it from the cluster.`]:[]]:Ie(e.kind,g),confirm:T?{label:`Delete the contract`,gitLabel:`Push the delete to Git`,danger:!0}:{label:`Save`},savedMessage:T?`The contract ${e.name} is deleted.`:`The contract ${e.name} is saved.`,preview:r.previewChange,apply:r.applyChange,show:(t,n)=>{fe(t,n),l.written(t,e.name,e.namespace)},onCancel:l.cancel,onWriting:ce})}):w&&j>0&&!x&&v&&(0,P.jsx)(ue,{count:j,blocked:k??O[0]?.message,onDiscard:l.discard,onReview:()=>l.review({change:ke(v,y),kind:`save`})}),d&&(0,P.jsx)(`div`,{className:`fixed right-4 bottom-4 z-20`,children:(0,P.jsx)(se,{result:d,onDismiss:me})})]})}var P,F;function I(){return(I=e((()=>{P=n(),F=t(),l(),me(),d(),ce(),a(),o(),u(),i(),v(),y(),fe(),p(),E(),D(),b(),S(),r(),O(),M(),w(),T(),k(),N.__docgenInfo={description:`ConnectionDetail is the page of one contract: its own Ready, its writer,
its settings, and the objects that use it. A contract that sources does
not hold shows as missing, or as not known while its kind is not read.
One that leaves sources while the page shows it keeps its last copy and
shows as deleted. While its kind is not read, the page says that the
contract can be old when the list has it.
Each of the read errors shows above.

With actions, a contract that a person may change (writerEditable) has a
form with the form state of useSetupEditor, and a delete. A save and a
delete each show a review with a dry run before the write. The delete
also waits while the watch of a kind that can use the contract is not
fresh (unfresh of SourceReads). Without mode the form is disabled. Any
other contract keeps the read view.`,methods:[],displayName:`ConnectionDetail`,props:{target:{required:!0,tsType:{name:`ContractRef`},description:``},sources:{required:!0,tsType:{name:`intersection`,raw:`ConnectionSources & { errors: ReadError[] } & SourceReads`,elements:[{name:`intersection`,raw:`ContractUserSources & {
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
}`,signature:{properties:[{key:`objectStorageConfigs`,value:{name:`Array`,elements:[{name:`ObjectStorageConfig`}],raw:`ObjectStorageConfig[]`,required:!0}},{key:`databaseServerConfigs`,value:{name:`Array`,elements:[{name:`DatabaseServerConfig`}],raw:`DatabaseServerConfig[]`,required:!0}},{key:`managementAuthConfigs`,value:{name:`Array`,elements:[{name:`ManagementAuthConfig`}],raw:`ManagementAuthConfig[]`,required:!0}},{key:`requests`,value:{name:`Array`,elements:[{name:`PluginRequest`}],raw:`PluginRequest[]`,required:!0}},{key:`planeClaims`,value:{name:`Array`,elements:[{name:`CamundaManagementClusterClaim`}],raw:`CamundaManagementClusterClaim[]`,required:!0}},{key:`registrations`,value:{name:`Array`,elements:[{name:`PluginRegistration`}],raw:`PluginRegistration[]`,required:!0}}]}}]},{name:`signature`,type:`object`,raw:`{ errors: ReadError[] }`,signature:{properties:[{key:`errors`,value:{name:`Array`,elements:[{name:`ReadError`}],raw:`ReadError[]`,required:!0}}]}},{name:`SourceReads`}]},description:``},mode:{required:!1,tsType:{name:`WriteMode`},description:``},actions:{required:!1,tsType:{name:`signature`,type:`object`,raw:`{
  previewChange: (change: Change) => Promise<Preview>;
  applyChange: (change: Change) => Promise<WriteResult>;
}`,signature:{properties:[{key:`previewChange`,value:{name:`signature`,type:`function`,raw:`(change: Change) => Promise<Preview>`,signature:{arguments:[{type:{name:`Change`},name:`change`}],return:{name:`Promise`,elements:[{name:`Preview`}],raw:`Promise<Preview>`}},required:!0}},{key:`applyChange`,value:{name:`signature`,type:`function`,raw:`(change: Change) => Promise<WriteResult>`,signature:{arguments:[{type:{name:`Change`},name:`change`}],return:{name:`Promise`,elements:[{name:`WriteResult`}],raw:`Promise<WriteResult>`}},required:!0}}]}},description:``}}}})))()}var L,R,z,B,V,Re,H,ze,U,W,G,K,q,J,Y,Be,X,Z,Q,$,Ve;function He(){return(He=e((()=>{L=n(),_(),I(),x(),{expect:R,fn:z,userEvent:B,within:V}=__STORYBOOK_MODULE_TEST__,Re=h({"team-a":[{name:`postgres-admin`,keys:[`username`,`password`]},{name:`orders-db`,keys:[`user`,`pass`]}]}),H={previewChange:z(async e=>({objects:[...e.apply,...e.delete??[]].map(e=>{let t=`metadata`in e?{...e.metadata,apiVersion:e.apiVersion,kind:e.kind}:e;return{ref:{apiVersion:t.apiVersion,kind:t.kind,namespace:t.namespace,name:t.name},diff:[{op:`added`,text:`host: pg-2.team-a`}]}}),errors:[]})),applyChange:z(async()=>({ok:!0,mode:`direct`}))},ze={title:`setup/connections/ConnectionDetail`,component:N,args:{target:{kind:`SearchConfig`,namespace:`team-a`,name:`shared-es`},sources:{...C(),errors:[]}},decorators:[e=>(0,L.jsx)(g.Provider,{value:Re,children:(0,L.jsx)(e,{})})]},U={name:`Created by hand`},W={name:`Managed by an Elasticsearch cluster`,args:{target:{kind:`SearchConfig`,namespace:`team-a`,name:`orders-es`}}},G={name:`Written by a registration`,args:{target:{kind:`ObjectStorageConfig`,namespace:`team-a`,name:`orders-backup`}}},K={name:`Kept from a registration`,args:{target:{kind:`ObjectStorageConfig`,namespace:`team-a`,name:`old-backup`}}},q={name:`Management Identity of a plane`,args:{target:{kind:`ManagementAuthConfig`,name:`plane-a-optimize`}}},J={name:`Database server with default keys`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`}}},Y={name:`Not ready`,args:{target:{kind:`DatabaseConfig`,namespace:`team-a`,name:`orders-db`},sources:{...C(),databaseConfigs:C().databaseConfigs.map(e=>e.metadata.name===`orders-db`?{...e,status:{conditions:[{type:`Ready`,status:`False`,reason:`MissingSecret`,message:`Secret "orders-db" has no key "pass"`,lastTransitionTime:`2026-11-10T09:00:00Z`}]}}:e),errors:[]}}},Be={...C(),databaseConfigs:[],errors:[]},X={name:`Editing a contract created by hand`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`},mode:`direct`,actions:H}},Z={name:`Review of a save`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`},mode:`direct`,actions:H},play:async({canvasElement:e})=>{let t=V(e),n=t.getByLabelText(`Host`);await B.clear(n),await B.type(n,`pg-2.team-a`),await B.click(t.getByRole(`button`,{name:`Review`})),await R(await t.findByRole(`region`,{name:`Review the contract`})).toBeVisible()}},Q={name:`Delete of an unused contract`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`},sources:Be,mode:`direct`,actions:H}},$={name:`Delete refused for a used contract`,args:{target:{kind:`DatabaseConfig`,namespace:`team-a`,name:`orders-db`},sources:{...C(),clusters:[...C().clusters,{apiVersion:`core.camunda.io/v1`,kind:`CamundaCluster`,metadata:{namespace:`team-a`,name:`orders-rdbms`},spec:{storage:{database:`orders-db`}}}],errors:[]},mode:`direct`,actions:H}},Ve=[`CreatedByHand`,`ManagedByAnElasticsearchCluster`,`WrittenByARegistration`,`KeptFromARegistration`,`ManagementIdentityOfAPlane`,`DatabaseServerWithDefaultKeys`,`NotReady`,`EditingAContractCreatedByHand`,`ReviewOfASave`,`DeleteOfAnUnusedContract`,`DeleteRefusedForAUsedContract`],U.parameters={...U.parameters,docs:{...U.parameters?.docs,source:{originalSource:`{
  name: "Created by hand"
}`,...U.parameters?.docs?.source}}},W.parameters={...W.parameters,docs:{...W.parameters?.docs,source:{originalSource:`{
  name: "Managed by an Elasticsearch cluster",
  args: {
    target: {
      kind: "SearchConfig",
      namespace: "team-a",
      name: "orders-es"
    }
  }
}`,...W.parameters?.docs?.source}}},G.parameters={...G.parameters,docs:{...G.parameters?.docs,source:{originalSource:`{
  name: "Written by a registration",
  args: {
    target: {
      kind: "ObjectStorageConfig",
      namespace: "team-a",
      name: "orders-backup"
    }
  }
}`,...G.parameters?.docs?.source}}},K.parameters={...K.parameters,docs:{...K.parameters?.docs,source:{originalSource:`{
  name: "Kept from a registration",
  args: {
    target: {
      kind: "ObjectStorageConfig",
      namespace: "team-a",
      name: "old-backup"
    }
  }
}`,...K.parameters?.docs?.source}}},q.parameters={...q.parameters,docs:{...q.parameters?.docs,source:{originalSource:`{
  name: "Management Identity of a plane",
  args: {
    target: {
      kind: "ManagementAuthConfig",
      name: "plane-a-optimize"
    }
  }
}`,...q.parameters?.docs?.source}}},J.parameters={...J.parameters,docs:{...J.parameters?.docs,source:{originalSource:`{
  name: "Database server with default keys",
  args: {
    target: {
      kind: "DatabaseServerConfig",
      namespace: "team-a",
      name: "postgres"
    }
  }
}`,...J.parameters?.docs?.source}}},Y.parameters={...Y.parameters,docs:{...Y.parameters?.docs,source:{originalSource:`{
  name: "Not ready",
  args: {
    target: {
      kind: "DatabaseConfig",
      namespace: "team-a",
      name: "orders-db"
    },
    sources: {
      ...connectionFixtures(),
      databaseConfigs: connectionFixtures().databaseConfigs.map(c => c.metadata.name === "orders-db" ? {
        ...c,
        status: {
          conditions: [{
            type: "Ready",
            status: "False" as const,
            reason: "MissingSecret",
            message: 'Secret "orders-db" has no key "pass"',
            lastTransitionTime: "2026-11-10T09:00:00Z"
          }]
        }
      } : c),
      errors: []
    }
  }
}`,...Y.parameters?.docs?.source}}},X.parameters={...X.parameters,docs:{...X.parameters?.docs,source:{originalSource:`{
  name: "Editing a contract created by hand",
  args: {
    target: {
      kind: "DatabaseServerConfig",
      namespace: "team-a",
      name: "postgres"
    },
    mode: "direct",
    actions
  }
}`,...X.parameters?.docs?.source}}},Z.parameters={...Z.parameters,docs:{...Z.parameters?.docs,source:{originalSource:`{
  name: "Review of a save",
  args: {
    target: {
      kind: "DatabaseServerConfig",
      namespace: "team-a",
      name: "postgres"
    },
    mode: "direct",
    actions
  },
  play: async ({
    canvasElement
  }) => {
    const canvas = within(canvasElement);
    const host = canvas.getByLabelText("Host");
    await userEvent.clear(host);
    await userEvent.type(host, "pg-2.team-a");
    await userEvent.click(canvas.getByRole("button", {
      name: "Review"
    }));
    await expect(await canvas.findByRole("region", {
      name: "Review the contract"
    })).toBeVisible();
  }
}`,...Z.parameters?.docs?.source}}},Q.parameters={...Q.parameters,docs:{...Q.parameters?.docs,source:{originalSource:`{
  name: "Delete of an unused contract",
  args: {
    target: {
      kind: "DatabaseServerConfig",
      namespace: "team-a",
      name: "postgres"
    },
    sources: unusedServer,
    mode: "direct",
    actions
  }
}`,...Q.parameters?.docs?.source}}},$.parameters={...$.parameters,docs:{...$.parameters?.docs,source:{originalSource:`{
  name: "Delete refused for a used contract",
  args: {
    target: {
      kind: "DatabaseConfig",
      namespace: "team-a",
      name: "orders-db"
    },
    sources: {
      ...connectionFixtures(),
      clusters: [...connectionFixtures().clusters, {
        apiVersion: "core.camunda.io/v1",
        kind: "CamundaCluster",
        metadata: {
          namespace: "team-a",
          name: "orders-rdbms"
        },
        spec: {
          storage: {
            database: "orders-db"
          }
        }
      }],
      errors: []
    },
    mode: "direct",
    actions
  }
}`,...$.parameters?.docs?.source}}}})))()}He();export{U as CreatedByHand,J as DatabaseServerWithDefaultKeys,Q as DeleteOfAnUnusedContract,$ as DeleteRefusedForAUsedContract,X as EditingAContractCreatedByHand,K as KeptFromARegistration,W as ManagedByAnElasticsearchCluster,q as ManagementIdentityOfAPlane,Y as NotReady,Z as ReviewOfASave,G as WrittenByARegistration,Ve as __namedExportsOrder,ze as default};