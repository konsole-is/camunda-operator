import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./react-DZrhAQ_7.js";import{t as n}from"./jsx-runtime-CndCZlyt.js";import{P as ee,t as r}from"./policy-CS2hN4V8.js";import{r as i,t as te}from"./typed-confirm-BpNgaYad.js";import{a as ne,i as a,n as o,o as s}from"./claim-tab-Cb207WO1.js";import{n as c,r as re,t as ie}from"./toast-CVulO_ie.js";import{n as l,t as ae}from"./status-chip-BNh_825V.js";import{n as u,t as oe}from"./change-review-CpcF6bqG.js";import{n as d,t as se}from"./change-bar-CAJMXuA6.js";import"./claim-edit-ZQJWSnRD.js";import{a as ce,i as le,o as f}from"./unread-Do34-4tt.js";import{n as p}from"./cluster-edit-Bk2hVSdD.js";import{C as ue,D as de,O as fe,T as pe,b as me,t as he,w as ge,x as _e,y as ve}from"./usage-CzGvU4OQ.js";import{i as ye,n as m,r as h}from"./namespaced-secret-ref-picker-DtvGrS_7.js";import{o as g,t as _}from"./form-parts-Ch6AS1Ul.js";import{n as be,t as v}from"./use-setup-editor-IEElKOqc.js";import{a as xe,f as Se,h as y,l as Ce,m as we,n as b,o as x,p as Te,t as S,x as Ee}from"./fixtures-_viGzYzc.js";import{a as De,c as C,i as Oe,o as w,r as ke,t as Ae}from"./tabs-0QXZ_Qit.js";import{i as je,r as T}from"./connection-list-B0C61S_d.js";import{n as E,t as Me}from"./contract-form-V5JWLwGd.js";import{n as D,r as Ne}from"./impact-4qzWg68d.js";import{n as O,t as Pe}from"./users-table-DWJrkbrb.js";function k({secret:e}){return(0,A.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-1`,children:[(0,A.jsx)(`span`,{className:`font-mono text-sm [overflow-wrap:anywhere]`,children:e.namespace?`${e.namespace}/${e.name}`:e.name}),(0,A.jsx)(`dl`,{className:`grid grid-cols-[max-content_1fr] gap-x-3 gap-y-0.5 text-xs`,children:e.keys.map(([e,t])=>(0,A.jsxs)(`div`,{className:`contents`,children:[(0,A.jsx)(`dt`,{className:`text-muted`,children:e}),(0,A.jsx)(`dd`,{className:`font-mono text-text-2 [overflow-wrap:anywhere]`,children:t})]},e))})]})}var A;function j(){return(j=e((()=>{A=n(),k.__docgenInfo={description:`SecretRefView shows one Secret reference: the Secret, with its namespace
when it has one, and each key that the contract reads. It shows names
and keys only, never a value.`,methods:[],displayName:`SecretRefView`,props:{secret:{required:!0,tsType:{name:`signature`,type:`object`,raw:`{
  namespace?: string;
  name: string;
  keys: readonly (readonly [label: string, key: string])[];
}`,signature:{properties:[{key:`namespace`,value:{name:`string`,required:!1}},{key:`name`,value:{name:`string`,required:!0}},{key:`keys`,value:{name:`unknown`,required:!0}}]}},description:``}}}})))()}function M({target:e,sources:t,mode:n,actions:r}){let i=De(t,e.kind),s=i.find(t=>t.metadata.name===e.name&&(e.namespace===void 0||t.metadata.namespace===e.namespace)),c=Ae.find(t=>t.kind===e.kind),l=be({live:s,isNew:!1,listed:i.filter(t=>t.metadata.namespace===e.namespace).map(e=>e.metadata.name??``),draftOf:we,listHref:ke(c.value),hrefOf:(t,n)=>Oe({kind:e.kind,namespace:n,name:t})}),[u,d]=(0,P.useState)(!1),{toast:p,show:he,dismiss:ye}=re(),m=ue(e.kind,f(t)),h=pe(e,t,f(t)),g=me(t).get(ve(e))??[],{base:v,draft:y,reviewing:b,locked:x}=l,S=s??v,C=S&&_e(S,je(t),t.planes),w=r!==void 0&&C!==void 0&&de(C),T=b?.kind===`delete`;b&&!u&&(!w||m.length>0||T&&(g.length>0||h.length>0))&&l.cancel();let E=t.errors.map(e=>(0,N.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`Could not read `,e.kind,`: `,e.message]},e.kind));if(!S)return(0,N.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[E,!f(t).includes(e.kind)&&(0,N.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`The contract `,e.name,` does not exist.`]})]});let D=ee(S.status?.conditions),O=Te(e.kind,y),A=m.length>0?le(m):void 0,j=v?Ce(v,y):0;return(0,N.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[(0,N.jsxs)(`header`,{className:`flex flex-col gap-2`,children:[(0,N.jsx)(`p`,{className:`text-sm text-muted`,children:c.label}),(0,N.jsxs)(`div`,{className:`flex flex-wrap items-center gap-3`,children:[(0,N.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em] [overflow-wrap:anywhere]`,children:e.name}),(0,N.jsx)(ae,{condition:D})]}),e.namespace!==void 0&&(0,N.jsx)(`p`,{className:`font-mono text-sm text-muted`,children:e.namespace})]}),w&&!n&&(0,N.jsx)(`p`,{role:`alert`,className:`text-sm text-bad`,children:`Changes are off: the fleet manager could not read its settings.`}),E,!s&&(0,N.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`The contract `,e.name,` was deleted.`]}),(0,N.jsxs)(`div`,{className:`grid gap-4 lg:grid-cols-2`,children:[(0,N.jsx)(o,{label:`Status`,children:D?(0,N.jsxs)(ne,{children:[(0,N.jsx)(a,{label:`Reason`,children:D.reason||`None`}),(0,N.jsx)(a,{label:`Message`,children:D.message||`None`})]}):(0,N.jsx)(`p`,{className:`text-sm text-muted`,children:`No status yet`})}),(0,N.jsx)(o,{label:`Writer`,children:(0,N.jsxs)(`div`,{className:`flex flex-col gap-1 text-sm`,children:[C&&(0,N.jsx)(`p`,{children:fe(C)}),C&&!de(C)&&(0,N.jsxs)(`p`,{className:`text-muted`,children:[`Managed by `,fe(C),`. Change it there.`]})]})})]}),w?(0,N.jsx)(`fieldset`,{disabled:x||!s||!n,className:`flex min-w-0 flex-col gap-4`,children:(0,N.jsxs)(_,{title:`Settings`,children:[A&&(0,N.jsx)(`p`,{className:`text-sm text-muted`,children:A}),(0,N.jsx)(Me,{kind:e.kind,namespace:e.namespace,draft:y,errors:O,namespaces:t.namespaces.map(e=>e.metadata?.name??``),databaseServerConfigs:f(t).includes(`DatabaseServerConfig`)?void 0:De(t,`DatabaseServerConfig`).filter(t=>t.metadata.namespace===e.namespace).map(e=>e.metadata.name??``),onChange:e=>l.setDraft(()=>e)})]})},`settings-${l.generation}`):(0,N.jsx)(o,{label:`Settings`,children:(0,N.jsx)(ne,{children:xe(S).map(e=>(0,N.jsx)(a,{label:e.label,note:e.note,children:e.secret?(0,N.jsx)(k,{secret:e.secret}):e.value},e.label))})}),(0,N.jsx)(o,{label:`Used by`,children:(0,N.jsx)(Pe,{users:g,unread:m,waiting:h})}),w&&s&&(0,N.jsx)(`fieldset`,{disabled:x||!n,className:`flex min-w-0 flex-col gap-4`,children:(0,N.jsx)(_,{title:`Delete the contract`,children:m.length>0?(0,N.jsx)(`p`,{className:`text-sm text-muted`,children:ce(m)}):g.length>0?(0,N.jsx)(`p`,{className:`text-sm text-muted`,children:`Delete is possible when no resource uses this contract.`}):h.length>0?(0,N.jsx)(`p`,{className:`text-sm text-muted`,children:ge(h)}):(0,N.jsxs)(te,{name:e.name,confirmLabel:`Review the delete`,onConfirm:()=>l.review({change:Se(s),kind:`delete`}),children:[`The contract `,e.name,` is deleted.`]})})},`delete-${l.generation}`),w&&b&&n?(0,N.jsx)(`section`,{"aria-label":T?`Review the delete`:`Review the contract`,className:`rounded-md border border-border bg-panel p-5`,children:(0,N.jsx)(oe,{change:b.change,mode:n,diffLabel:`Changes to the contract`,effects:T?[`The contract ${e.name} is deleted.`,...n===`git`?[`In Git mode the delete is a commit that removes the file of the contract. GitOps must prune the ${e.kind} to delete it from the cluster.`]:[]]:Ne(e.kind,g),confirm:T?{label:`Delete the contract`,gitLabel:`Push the delete to Git`,danger:!0}:{label:`Save`},savedMessage:T?`The contract ${e.name} is deleted.`:`The contract ${e.name} is saved.`,preview:r.previewChange,apply:r.applyChange,show:(t,n)=>{he(t,n),l.written(t,e.name,e.namespace)},onCancel:l.cancel,onWriting:d})}):w&&j>0&&!x&&v&&(0,N.jsx)(se,{count:j,blocked:A??O[0]?.message,onDiscard:l.discard,onReview:()=>l.review({change:Ee(v,y),kind:`save`})}),p&&(0,N.jsx)(`div`,{className:`fixed right-4 bottom-4 z-20`,children:(0,N.jsx)(ie,{result:p,onDismiss:ye})})]})}var N,P;function F(){return(F=e((()=>{N=n(),P=t(),s(),p(),d(),u(),l(),c(),i(),g(),v(),he(),T(),E(),y(),x(),r(),D(),j(),C(),w(),O(),M.__docgenInfo={description:`ConnectionDetail is the page of one contract: its own Ready, its writer,
its settings, and the objects that use it. A contract that sources does
not hold shows as missing, unless its kind is not read. One that leaves
sources while the page shows it keeps its last copy and shows as deleted.
Each of the read errors shows above.

With actions, a contract that a person may change (writerEditable) has a
form with the form state of useSetupEditor, and a delete. A save and a
delete each show a review with a dry run before the write. Without mode
the form is disabled. Any other contract keeps the read view.`,methods:[],displayName:`ConnectionDetail`,props:{target:{required:!0,tsType:{name:`ContractRef`},description:``},sources:{required:!0,tsType:{name:`intersection`,raw:`ConnectionSources & { errors: ReadError[] } & SourceReads`,elements:[{name:`intersection`,raw:`ContractUserSources & {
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
}`,signature:{properties:[{key:`previewChange`,value:{name:`signature`,type:`function`,raw:`(change: Change) => Promise<Preview>`,signature:{arguments:[{type:{name:`Change`},name:`change`}],return:{name:`Promise`,elements:[{name:`Preview`}],raw:`Promise<Preview>`}},required:!0}},{key:`applyChange`,value:{name:`signature`,type:`function`,raw:`(change: Change) => Promise<WriteResult>`,signature:{arguments:[{type:{name:`Change`},name:`change`}],return:{name:`Promise`,elements:[{name:`WriteResult`}],raw:`Promise<WriteResult>`}},required:!0}}]}},description:``}}}})))()}var I,L,R,z,B,V,H,Fe,U,W,G,K,q,J,Y,Ie,X,Z,Q,$,Le;function Re(){return(Re=e((()=>{I=n(),h(),F(),b(),{expect:L,fn:R,userEvent:z,within:B}=__STORYBOOK_MODULE_TEST__,V=ye({"team-a":[{name:`postgres-admin`,keys:[`username`,`password`]},{name:`orders-db`,keys:[`user`,`pass`]}]}),H={previewChange:R(async e=>({objects:[...e.apply,...e.delete??[]].map(e=>{let t=`metadata`in e?{...e.metadata,apiVersion:e.apiVersion,kind:e.kind}:e;return{ref:{apiVersion:t.apiVersion,kind:t.kind,namespace:t.namespace,name:t.name},diff:[{op:`added`,text:`host: pg-2.team-a`}]}}),errors:[]})),applyChange:R(async()=>({ok:!0,mode:`direct`}))},Fe={title:`setup/connections/ConnectionDetail`,component:M,args:{target:{kind:`SearchConfig`,namespace:`team-a`,name:`shared-es`},sources:{...S(),errors:[]}},decorators:[e=>(0,I.jsx)(m.Provider,{value:V,children:(0,I.jsx)(e,{})})]},U={name:`Created by hand`},W={name:`Managed by an Elasticsearch cluster`,args:{target:{kind:`SearchConfig`,namespace:`team-a`,name:`orders-es`}}},G={name:`Written by a registration`,args:{target:{kind:`ObjectStorageConfig`,namespace:`team-a`,name:`orders-backup`}}},K={name:`Kept from a registration`,args:{target:{kind:`ObjectStorageConfig`,namespace:`team-a`,name:`old-backup`}}},q={name:`Management Identity of a plane`,args:{target:{kind:`ManagementAuthConfig`,name:`plane-a-optimize`}}},J={name:`Database server with default keys`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`}}},Y={name:`Not ready`,args:{target:{kind:`DatabaseConfig`,namespace:`team-a`,name:`orders-db`},sources:{...S(),databaseConfigs:S().databaseConfigs.map(e=>e.metadata.name===`orders-db`?{...e,status:{conditions:[{type:`Ready`,status:`False`,reason:`MissingSecret`,message:`Secret "orders-db" has no key "pass"`,lastTransitionTime:`2026-11-10T09:00:00Z`}]}}:e),errors:[]}}},Ie={...S(),databaseConfigs:[],errors:[]},X={name:`Editing a contract created by hand`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`},mode:`direct`,actions:H}},Z={name:`Review of a save`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`},mode:`direct`,actions:H},play:async({canvasElement:e})=>{let t=B(e),n=t.getByLabelText(`Host`);await z.clear(n),await z.type(n,`pg-2.team-a`),await z.click(t.getByRole(`button`,{name:`Review`})),await L(await t.findByRole(`region`,{name:`Review the contract`})).toBeVisible()}},Q={name:`Delete of an unused contract`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`},sources:Ie,mode:`direct`,actions:H}},$={name:`Delete refused for a used contract`,args:{target:{kind:`DatabaseConfig`,namespace:`team-a`,name:`orders-db`},sources:{...S(),clusters:[...S().clusters,{apiVersion:`core.camunda.io/v1`,kind:`CamundaCluster`,metadata:{namespace:`team-a`,name:`orders-rdbms`},spec:{storage:{database:`orders-db`}}}],errors:[]},mode:`direct`,actions:H}},Le=[`CreatedByHand`,`ManagedByAnElasticsearchCluster`,`WrittenByARegistration`,`KeptFromARegistration`,`ManagementIdentityOfAPlane`,`DatabaseServerWithDefaultKeys`,`NotReady`,`EditingAContractCreatedByHand`,`ReviewOfASave`,`DeleteOfAnUnusedContract`,`DeleteRefusedForAUsedContract`],U.parameters={...U.parameters,docs:{...U.parameters?.docs,source:{originalSource:`{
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
}`,...$.parameters?.docs?.source}}}})))()}Re();export{U as CreatedByHand,J as DatabaseServerWithDefaultKeys,Q as DeleteOfAnUnusedContract,$ as DeleteRefusedForAUsedContract,X as EditingAContractCreatedByHand,K as KeptFromARegistration,W as ManagedByAnElasticsearchCluster,q as ManagementIdentityOfAPlane,Y as NotReady,Z as ReviewOfASave,G as WrittenByARegistration,Le as __namedExportsOrder,Fe as default};