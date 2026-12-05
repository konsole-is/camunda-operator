import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./react-DZrhAQ_7.js";import{t as n}from"./jsx-runtime-CndCZlyt.js";import{P as ee,t as r}from"./policy-Dfz8pksl.js";import{r as i,t as te}from"./typed-confirm-NWRFni6p.js";import{r as a,t as ne}from"./not-read-C3y41HUw.js";import{a as o,n as s,o as c,s as l}from"./claim-tab-C846DBhB.js";import{n as u,r as re,t as ie}from"./toast-BOFrBApz.js";import{n as ae,t as oe}from"./status-chip-CSIQo3KN.js";import{n as se,t as ce}from"./change-review-ugu6bFLF.js";import{n as d,t as le}from"./change-bar-C3Fn1lPf.js";import"./claim-edit-CTXXmDHN.js";import{c as ue,i as f,l as p,s as de}from"./unread-K7aHi6-q.js";import{n as m}from"./cluster-edit-BNbDy6nN.js";import{E as fe,O as h,S as pe,T as me,b as he,k as ge,t as g,w as _e,x as ve}from"./usage-DttiiUzf.js";import{i as _,n as v,r as y}from"./namespaced-secret-ref-picker-C5nCobQI.js";import{o as b,t as ye}from"./form-parts-CclEW8U6.js";import{n as be,t as x}from"./use-setup-editor-5vRFpjxt.js";import{a as xe,f as Se,h as S,l as Ce,m as we,n as C,o as w,p as Te,t as T,x as Ee}from"./fixtures-BInzeuJF.js";import{a as E,c as D,i as De,o as O,r as Oe,t as ke}from"./tabs-DzP1M-8V.js";import{i as Ae,r as k}from"./connection-list-B8V0FcNx.js";import{n as A,t as je}from"./contract-form-BmSId7Qs.js";import{n as j,r as Me}from"./impact-4qzWg68d.js";import{n as M,t as Ne}from"./users-table-C0VCy5uN.js";function N({secret:e}){return(0,P.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-1`,children:[(0,P.jsx)(`span`,{className:`font-mono text-sm [overflow-wrap:anywhere]`,children:e.namespace?`${e.namespace}/${e.name}`:e.name}),(0,P.jsx)(`dl`,{className:`grid grid-cols-[max-content_1fr] gap-x-3 gap-y-0.5 text-xs`,children:e.keys.map(([e,t])=>(0,P.jsxs)(`div`,{className:`contents`,children:[(0,P.jsx)(`dt`,{className:`text-muted`,children:e}),(0,P.jsx)(`dd`,{className:`font-mono text-text-2 [overflow-wrap:anywhere]`,children:t})]},e))})]})}var P;function F(){return(F=e((()=>{P=n(),N.__docgenInfo={description:`SecretRefView shows one Secret reference: the Secret, with its namespace
when it has one, and each key that the contract reads. It shows names
and keys only, never a value.`,methods:[],displayName:`SecretRefView`,props:{secret:{required:!0,tsType:{name:`signature`,type:`object`,raw:`{
  namespace?: string;
  name: string;
  keys: readonly (readonly [label: string, key: string])[];
}`,signature:{properties:[{key:`namespace`,value:{name:`string`,required:!1}},{key:`name`,value:{name:`string`,required:!0}},{key:`keys`,value:{name:`unknown`,required:!0}}]}},description:``}}}})))()}function I({target:e,sources:t,mode:n,actions:r}){let i=E(t,e.kind),a=i.find(t=>t.metadata.name===e.name&&(e.namespace===void 0||t.metadata.namespace===e.namespace)),l=ke.find(t=>t.kind===e.kind),u=be({live:a,isNew:!1,listed:i.filter(t=>t.metadata.namespace===e.namespace).map(e=>e.metadata.name??``),draftOf:we,listHref:Oe(l.value),hrefOf:(t,n)=>De({kind:e.kind,namespace:n,name:t})}),[ae,se]=(0,Pe.useState)(!1),{toast:d,show:f,dismiss:m}=re(),g=_e(e.kind,p(t)),_=fe(e,t,p(t)),v=ve(t).get(he(e))??[],y=_e(e.kind,t.unfresh??[]).length>0,{base:b,draft:x,reviewing:S,locked:C}=u,w=a??b,T=w&&pe(w,Ae(t),t.planes),D=r!==void 0&&T!==void 0&&h(T),O=S?.kind===`delete`;S&&!ae&&(!D||g.length>0||O&&(v.length>0||_.length>0||y))&&u.cancel();let k=t.errors.map(e=>(0,L.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`Could not read `,e.kind,`: `,e.message]},e.kind));if(!w){let n=p(t).includes(e.kind);return(0,L.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[n&&(0,L.jsxs)(`header`,{className:`flex flex-col gap-2`,children:[(0,L.jsx)(`p`,{className:`text-sm text-muted`,children:l.label}),(0,L.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em] [overflow-wrap:anywhere]`,children:e.name})]}),k,n?(0,L.jsx)(ne,{kinds:[e.kind]}):(0,L.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`The contract `,e.name,` does not exist.`]})]})}let A=ee(w.status?.conditions),j=Te(e.kind,x),M=g.length>0?de(g):void 0,P=b?Ce(b,x):0;return(0,L.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[(0,L.jsxs)(`header`,{className:`flex flex-col gap-2`,children:[(0,L.jsx)(`p`,{className:`text-sm text-muted`,children:l.label}),(0,L.jsxs)(`div`,{className:`flex flex-wrap items-center gap-3`,children:[(0,L.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em] [overflow-wrap:anywhere]`,children:e.name}),(0,L.jsx)(oe,{condition:A})]}),e.namespace!==void 0&&(0,L.jsx)(`p`,{className:`font-mono text-sm text-muted`,children:e.namespace})]}),D&&!n&&(0,L.jsx)(`p`,{role:`alert`,className:`text-sm text-bad`,children:`Changes are off: the fleet manager could not read its settings.`}),k,!a&&(0,L.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`The contract `,e.name,` was deleted.`]}),(0,L.jsxs)(`div`,{className:`grid gap-4 lg:grid-cols-2`,children:[(0,L.jsx)(s,{label:`Status`,children:A?(0,L.jsxs)(c,{children:[(0,L.jsx)(o,{label:`Reason`,children:A.reason||`None`}),(0,L.jsx)(o,{label:`Message`,children:A.message||`None`})]}):(0,L.jsx)(`p`,{className:`text-sm text-muted`,children:`No status yet`})}),(0,L.jsx)(s,{label:`Writer`,children:(0,L.jsxs)(`div`,{className:`flex flex-col gap-1 text-sm`,children:[T&&(0,L.jsx)(`p`,{children:ge(T)}),T&&!h(T)&&(0,L.jsxs)(`p`,{className:`text-muted`,children:[`Managed by `,ge(T),`. Change it there.`]})]})})]}),D?(0,L.jsx)(`fieldset`,{disabled:C||!a||!n,className:`flex min-w-0 flex-col gap-4`,children:(0,L.jsxs)(ye,{title:`Settings`,children:[M&&(0,L.jsx)(`p`,{className:`text-sm text-muted`,children:M}),(0,L.jsx)(je,{kind:e.kind,namespace:e.namespace,draft:x,errors:j,namespaces:t.namespaces.map(e=>e.metadata?.name??``),databaseServerConfigs:p(t).includes(`DatabaseServerConfig`)?void 0:E(t,`DatabaseServerConfig`).filter(t=>t.metadata.namespace===e.namespace).map(e=>e.metadata.name??``),onChange:e=>u.setDraft(()=>e)})]})},`settings-${u.generation}`):(0,L.jsx)(s,{label:`Settings`,children:(0,L.jsx)(c,{children:xe(w).map(e=>(0,L.jsx)(o,{label:e.label,note:e.note,children:e.secret?(0,L.jsx)(N,{secret:e.secret}):e.value},e.label))})}),(0,L.jsx)(s,{label:`Used by`,children:(0,L.jsx)(Ne,{users:v,unread:g,waiting:_})}),D&&a&&(0,L.jsx)(`fieldset`,{disabled:C||!n,className:`flex min-w-0 flex-col gap-4`,children:(0,L.jsx)(ye,{title:`Delete the contract`,children:g.length>0?(0,L.jsx)(`p`,{className:`text-sm text-muted`,children:ue(g)}):v.length>0?(0,L.jsx)(`p`,{className:`text-sm text-muted`,children:`Delete is possible when no resource uses this contract.`}):_.length>0?(0,L.jsx)(`p`,{className:`text-sm text-muted`,children:me(_)}):y?(0,L.jsx)(`p`,{className:`text-sm text-muted`,children:`Delete is possible when the fleet manager has the current lists.`}):(0,L.jsxs)(te,{name:e.name,confirmLabel:`Review the delete`,onConfirm:()=>u.review({change:Se(a),kind:`delete`}),children:[`The contract `,e.name,` is deleted.`]})})},`delete-${u.generation}`),D&&S&&n?(0,L.jsx)(`section`,{"aria-label":O?`Review the delete`:`Review the contract`,className:`rounded-md border border-border bg-panel p-5`,children:(0,L.jsx)(ce,{change:S.change,mode:n,diffLabel:`Changes to the contract`,effects:O?[`The contract ${e.name} is deleted.`,...n===`git`?[`In Git mode the delete is a commit that removes the file of the contract. GitOps must prune the ${e.kind} to delete it from the cluster.`]:[]]:Me(e.kind,v),confirm:O?{label:`Delete the contract`,gitLabel:`Push the delete to Git`,danger:!0}:{label:`Save`},savedMessage:O?`The contract ${e.name} is deleted.`:`The contract ${e.name} is saved.`,preview:r.previewChange,apply:r.applyChange,show:(t,n)=>{f(t,n),u.written(t,e.name,e.namespace)},onCancel:u.cancel,onWriting:se})}):D&&P>0&&!C&&b&&(0,L.jsx)(le,{count:P,blocked:M??j[0]?.message,onDiscard:u.discard,onReview:()=>u.review({change:Ee(b,x),kind:`save`})}),d&&(0,L.jsx)(`div`,{className:`fixed right-4 bottom-4 z-20`,children:(0,L.jsx)(ie,{result:d,onDismiss:m})})]})}var L,Pe;function Fe(){return(Fe=e((()=>{L=n(),Pe=t(),l(),m(),d(),se(),a(),ae(),u(),i(),b(),x(),f(),g(),k(),A(),S(),w(),r(),j(),F(),D(),O(),M(),I.__docgenInfo={description:`ConnectionDetail is the page of one contract: its own Ready, its writer,
its settings, and the objects that use it. A contract that sources does
not hold shows as missing, or as not known while its kind is not read.
One that leaves sources while the page shows it keeps its last copy and
shows as deleted.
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
}`,signature:{properties:[{key:`previewChange`,value:{name:`signature`,type:`function`,raw:`(change: Change) => Promise<Preview>`,signature:{arguments:[{type:{name:`Change`},name:`change`}],return:{name:`Promise`,elements:[{name:`Preview`}],raw:`Promise<Preview>`}},required:!0}},{key:`applyChange`,value:{name:`signature`,type:`function`,raw:`(change: Change) => Promise<WriteResult>`,signature:{arguments:[{type:{name:`Change`},name:`change`}],return:{name:`Promise`,elements:[{name:`WriteResult`}],raw:`Promise<WriteResult>`}},required:!0}}]}},description:``}}}})))()}var R,Ie,z,B,Le,Re,V,ze,H,U,W,G,K,q,J,Be,Y,X,Z,Q,Ve;function $(){return($=e((()=>{R=n(),y(),Fe(),C(),{expect:Ie,fn:z,userEvent:B,within:Le}=__STORYBOOK_MODULE_TEST__,Re=_({"team-a":[{name:`postgres-admin`,keys:[`username`,`password`]},{name:`orders-db`,keys:[`user`,`pass`]}]}),V={previewChange:z(async e=>({objects:[...e.apply,...e.delete??[]].map(e=>{let t=`metadata`in e?{...e.metadata,apiVersion:e.apiVersion,kind:e.kind}:e;return{ref:{apiVersion:t.apiVersion,kind:t.kind,namespace:t.namespace,name:t.name},diff:[{op:`added`,text:`host: pg-2.team-a`}]}}),errors:[]})),applyChange:z(async()=>({ok:!0,mode:`direct`}))},ze={title:`setup/connections/ConnectionDetail`,component:I,args:{target:{kind:`SearchConfig`,namespace:`team-a`,name:`shared-es`},sources:{...T(),errors:[]}},decorators:[e=>(0,R.jsx)(v.Provider,{value:Re,children:(0,R.jsx)(e,{})})]},H={name:`Created by hand`},U={name:`Managed by an Elasticsearch cluster`,args:{target:{kind:`SearchConfig`,namespace:`team-a`,name:`orders-es`}}},W={name:`Written by a registration`,args:{target:{kind:`ObjectStorageConfig`,namespace:`team-a`,name:`orders-backup`}}},G={name:`Kept from a registration`,args:{target:{kind:`ObjectStorageConfig`,namespace:`team-a`,name:`old-backup`}}},K={name:`Management Identity of a plane`,args:{target:{kind:`ManagementAuthConfig`,name:`plane-a-optimize`}}},q={name:`Database server with default keys`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`}}},J={name:`Not ready`,args:{target:{kind:`DatabaseConfig`,namespace:`team-a`,name:`orders-db`},sources:{...T(),databaseConfigs:T().databaseConfigs.map(e=>e.metadata.name===`orders-db`?{...e,status:{conditions:[{type:`Ready`,status:`False`,reason:`MissingSecret`,message:`Secret "orders-db" has no key "pass"`,lastTransitionTime:`2026-11-10T09:00:00Z`}]}}:e),errors:[]}}},Be={...T(),databaseConfigs:[],errors:[]},Y={name:`Editing a contract created by hand`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`},mode:`direct`,actions:V}},X={name:`Review of a save`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`},mode:`direct`,actions:V},play:async({canvasElement:e})=>{let t=Le(e),n=t.getByLabelText(`Host`);await B.clear(n),await B.type(n,`pg-2.team-a`),await B.click(t.getByRole(`button`,{name:`Review`})),await Ie(await t.findByRole(`region`,{name:`Review the contract`})).toBeVisible()}},Z={name:`Delete of an unused contract`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`},sources:Be,mode:`direct`,actions:V}},Q={name:`Delete refused for a used contract`,args:{target:{kind:`DatabaseConfig`,namespace:`team-a`,name:`orders-db`},sources:{...T(),clusters:[...T().clusters,{apiVersion:`core.camunda.io/v1`,kind:`CamundaCluster`,metadata:{namespace:`team-a`,name:`orders-rdbms`},spec:{storage:{database:`orders-db`}}}],errors:[]},mode:`direct`,actions:V}},Ve=[`CreatedByHand`,`ManagedByAnElasticsearchCluster`,`WrittenByARegistration`,`KeptFromARegistration`,`ManagementIdentityOfAPlane`,`DatabaseServerWithDefaultKeys`,`NotReady`,`EditingAContractCreatedByHand`,`ReviewOfASave`,`DeleteOfAnUnusedContract`,`DeleteRefusedForAUsedContract`],H.parameters={...H.parameters,docs:{...H.parameters?.docs,source:{originalSource:`{
  name: "Created by hand"
}`,...H.parameters?.docs?.source}}},U.parameters={...U.parameters,docs:{...U.parameters?.docs,source:{originalSource:`{
  name: "Managed by an Elasticsearch cluster",
  args: {
    target: {
      kind: "SearchConfig",
      namespace: "team-a",
      name: "orders-es"
    }
  }
}`,...U.parameters?.docs?.source}}},W.parameters={...W.parameters,docs:{...W.parameters?.docs,source:{originalSource:`{
  name: "Written by a registration",
  args: {
    target: {
      kind: "ObjectStorageConfig",
      namespace: "team-a",
      name: "orders-backup"
    }
  }
}`,...W.parameters?.docs?.source}}},G.parameters={...G.parameters,docs:{...G.parameters?.docs,source:{originalSource:`{
  name: "Kept from a registration",
  args: {
    target: {
      kind: "ObjectStorageConfig",
      namespace: "team-a",
      name: "old-backup"
    }
  }
}`,...G.parameters?.docs?.source}}},K.parameters={...K.parameters,docs:{...K.parameters?.docs,source:{originalSource:`{
  name: "Management Identity of a plane",
  args: {
    target: {
      kind: "ManagementAuthConfig",
      name: "plane-a-optimize"
    }
  }
}`,...K.parameters?.docs?.source}}},q.parameters={...q.parameters,docs:{...q.parameters?.docs,source:{originalSource:`{
  name: "Database server with default keys",
  args: {
    target: {
      kind: "DatabaseServerConfig",
      namespace: "team-a",
      name: "postgres"
    }
  }
}`,...q.parameters?.docs?.source}}},J.parameters={...J.parameters,docs:{...J.parameters?.docs,source:{originalSource:`{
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
}`,...J.parameters?.docs?.source}}},Y.parameters={...Y.parameters,docs:{...Y.parameters?.docs,source:{originalSource:`{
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
}`,...Y.parameters?.docs?.source}}},X.parameters={...X.parameters,docs:{...X.parameters?.docs,source:{originalSource:`{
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
}`,...X.parameters?.docs?.source}}},Z.parameters={...Z.parameters,docs:{...Z.parameters?.docs,source:{originalSource:`{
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
}`,...Z.parameters?.docs?.source}}},Q.parameters={...Q.parameters,docs:{...Q.parameters?.docs,source:{originalSource:`{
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
}`,...Q.parameters?.docs?.source}}}})))()}$();export{H as CreatedByHand,q as DatabaseServerWithDefaultKeys,Z as DeleteOfAnUnusedContract,Q as DeleteRefusedForAUsedContract,Y as EditingAContractCreatedByHand,G as KeptFromARegistration,U as ManagedByAnElasticsearchCluster,K as ManagementIdentityOfAPlane,J as NotReady,X as ReviewOfASave,W as WrittenByARegistration,Ve as __namedExportsOrder,ze as default};