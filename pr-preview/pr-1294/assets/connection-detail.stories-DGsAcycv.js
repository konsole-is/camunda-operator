import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./react-DZrhAQ_7.js";import{t as n}from"./jsx-runtime-CndCZlyt.js";import{P as ee,t as r}from"./policy-Dfz8pksl.js";import{r as i,t as te}from"./typed-confirm-DAbvbCGk.js";import{n as ne,r as a,t as re}from"./not-read-C3y41HUw.js";import{a as o,n as s,o as ie,s as c}from"./claim-tab--Tufdfjb.js";import{n as l,r as ae,t as oe}from"./toast-DVIlITzd.js";import{n as se,t as ce}from"./status-chip-BzbnrxkH.js";import{n as u,t as le}from"./change-review-D9NmFwB1.js";import{n as d,t as ue}from"./change-bar-B0QAMEsT.js";import"./claim-edit-BkjVqAE9.js";import{c as de,i as f,l as p,s as fe}from"./unread-K7aHi6-q.js";import{n as m}from"./cluster-edit-DP4xm5GO.js";import{E as pe,O as me,S as he,T as ge,b as _e,k as ve,t as h,w as ye,x as be}from"./usage-DttiiUzf.js";import{i as g,n as _,r as v}from"./namespaced-secret-ref-picker-CIWrMu7K.js";import{o as y,t as xe}from"./form-parts-DRQNuQRh.js";import{n as Se,t as b}from"./use-setup-editor-DqryASQV.js";import{a as Ce,f as we,h as x,l as Te,m as Ee,n as S,o as C,p as De,t as w,x as Oe}from"./fixtures-BInzeuJF.js";import{a as T,c as E,i as ke,o as D,r as Ae,t as je}from"./tabs-BIX9x73o.js";import{i as Me,r as O}from"./connection-list-Cp-tvMul.js";import{n as k,t as Ne}from"./contract-form-BHrQzgsv.js";import{n as A,r as Pe}from"./impact-4qzWg68d.js";import{n as j,t as Fe}from"./users-table-Bof5QKDi.js";function Ie({secret:e}){return(0,M.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-1`,children:[(0,M.jsx)(`span`,{className:`font-mono text-sm [overflow-wrap:anywhere]`,children:e.namespace?`${e.namespace}/${e.name}`:e.name}),(0,M.jsx)(`dl`,{className:`grid grid-cols-[max-content_1fr] gap-x-3 gap-y-0.5 text-xs`,children:e.keys.map(([e,t])=>(0,M.jsxs)(`div`,{className:`contents`,children:[(0,M.jsx)(`dt`,{className:`text-muted`,children:e}),(0,M.jsx)(`dd`,{className:`font-mono text-text-2 [overflow-wrap:anywhere]`,children:t})]},e))})]})}var M;function Le(){return(Le=e((()=>{M=n(),Ie.__docgenInfo={description:`SecretRefView shows one Secret reference: the Secret, with its namespace
when it has one, and each key that the contract reads. It shows names
and keys only, never a value.`,methods:[],displayName:`SecretRefView`,props:{secret:{required:!0,tsType:{name:`signature`,type:`object`,raw:`{
  namespace?: string;
  name: string;
  keys: readonly (readonly [label: string, key: string])[];
}`,signature:{properties:[{key:`namespace`,value:{name:`string`,required:!1}},{key:`name`,value:{name:`string`,required:!0}},{key:`keys`,value:{name:`unknown`,required:!0}}]}},description:``}}}})))()}function Re({target:e,sources:t,mode:n,actions:r}){let i=T(t,e.kind),a=i.find(t=>t.metadata.name===e.name&&(e.namespace===void 0||t.metadata.namespace===e.namespace)),c=je.find(t=>t.kind===e.kind),l=Se({live:a,isNew:!1,listed:i.filter(t=>t.metadata.namespace===e.namespace).map(e=>e.metadata.name??``),draftOf:Ee,listHref:Ae(c.value),hrefOf:(t,n)=>ke({kind:e.kind,namespace:n,name:t})}),[se,u]=(0,ze.useState)(!1),{toast:d,show:f,dismiss:m}=ae(),h=ye(e.kind,p(t)),g=pe(e,t,p(t)),_=be(t).get(_e(e))??[],v=ye(e.kind,t.unfresh??[]).length>0,{base:y,draft:b,reviewing:x,locked:S}=l,C=a??y,w=C&&he(C,Me(t),t.planes),E=r!==void 0&&w!==void 0&&me(w),D=x?.kind===`delete`;x&&!se&&(!E||h.length>0||D&&(!a||_.length>0||g.length>0||v))&&l.cancel();let O=t.errors.map(e=>(0,N.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`Could not read `,e.kind,`: `,e.message]},e.kind));if(!C){let n=p(t).includes(e.kind);return(0,N.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[n&&(0,N.jsxs)(`header`,{className:`flex flex-col gap-2`,children:[(0,N.jsx)(`p`,{className:`text-sm text-muted`,children:c.label}),(0,N.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em] [overflow-wrap:anywhere]`,children:e.name})]}),O,n?(0,N.jsx)(re,{kinds:[e.kind]}):(0,N.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`The contract `,e.name,` does not exist.`]})]})}let k=ee(C.status?.conditions),A=De(e.kind,b),j=h.length>0?fe(h):void 0,M=y?Te(y,b):0;return(0,N.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[(0,N.jsxs)(`header`,{className:`flex flex-col gap-2`,children:[(0,N.jsx)(`p`,{className:`text-sm text-muted`,children:c.label}),(0,N.jsxs)(`div`,{className:`flex flex-wrap items-center gap-3`,children:[(0,N.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em] [overflow-wrap:anywhere]`,children:e.name}),(0,N.jsx)(ce,{condition:k})]}),e.namespace!==void 0&&(0,N.jsx)(`p`,{className:`font-mono text-sm text-muted`,children:e.namespace})]}),E&&!n&&(0,N.jsx)(`p`,{role:`alert`,className:`text-sm text-bad`,children:`Changes are off: the fleet manager could not read its settings.`}),O,!a&&(0,N.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`The contract `,e.name,` was deleted.`]}),a&&p(t).includes(e.kind)&&(0,N.jsx)(ne,{noun:`contract`}),(0,N.jsxs)(`div`,{className:`grid gap-4 lg:grid-cols-2`,children:[(0,N.jsx)(s,{label:`Status`,children:k?(0,N.jsxs)(ie,{children:[(0,N.jsx)(o,{label:`Reason`,children:k.reason||`None`}),(0,N.jsx)(o,{label:`Message`,children:k.message||`None`})]}):(0,N.jsx)(`p`,{className:`text-sm text-muted`,children:`No status yet`})}),(0,N.jsx)(s,{label:`Writer`,children:(0,N.jsxs)(`div`,{className:`flex flex-col gap-1 text-sm`,children:[w&&(0,N.jsx)(`p`,{children:ve(w)}),w&&!me(w)&&(0,N.jsxs)(`p`,{className:`text-muted`,children:[`Managed by `,ve(w),`. Change it there.`]})]})})]}),E?(0,N.jsx)(`fieldset`,{disabled:S||!a||!n,className:`flex min-w-0 flex-col gap-4`,children:(0,N.jsxs)(xe,{title:`Settings`,children:[j&&(0,N.jsx)(`p`,{className:`text-sm text-muted`,children:j}),(0,N.jsx)(Ne,{kind:e.kind,namespace:e.namespace,draft:b,errors:A,namespaces:t.namespaces.map(e=>e.metadata?.name??``),databaseServerConfigs:p(t).includes(`DatabaseServerConfig`)?void 0:T(t,`DatabaseServerConfig`).filter(t=>t.metadata.namespace===e.namespace).map(e=>e.metadata.name??``),onChange:e=>l.setDraft(()=>e)})]})},`settings-${l.generation}`):(0,N.jsx)(s,{label:`Settings`,children:(0,N.jsx)(ie,{children:Ce(C).map(e=>(0,N.jsx)(o,{label:e.label,note:e.note,children:e.secret?(0,N.jsx)(Ie,{secret:e.secret}):e.value},e.label))})}),(0,N.jsx)(s,{label:`Used by`,children:(0,N.jsx)(Fe,{users:_,unread:h,waiting:g})}),E&&a&&(0,N.jsx)(`fieldset`,{disabled:S||!n,className:`flex min-w-0 flex-col gap-4`,children:(0,N.jsx)(xe,{title:`Delete the contract`,children:h.length>0?(0,N.jsx)(`p`,{className:`text-sm text-muted`,children:de(h)}):_.length>0?(0,N.jsx)(`p`,{className:`text-sm text-muted`,children:`Delete is possible when no resource uses this contract.`}):g.length>0?(0,N.jsx)(`p`,{className:`text-sm text-muted`,children:ge(g)}):v?(0,N.jsx)(`p`,{className:`text-sm text-muted`,children:`Delete is possible when the fleet manager has the current lists.`}):(0,N.jsxs)(te,{name:e.name,confirmLabel:`Review the delete`,onConfirm:()=>l.review({change:we(a),kind:`delete`}),children:[`The contract `,e.name,` is deleted.`]})})},`delete-${l.generation}`),E&&x&&n?(0,N.jsx)(`section`,{"aria-label":D?`Review the delete`:`Review the contract`,className:`rounded-md border border-border bg-panel p-5`,children:(0,N.jsx)(le,{change:x.change,mode:n,diffLabel:`Changes to the contract`,effects:D?[`The contract ${e.name} is deleted.`,...n===`git`?[`In Git mode the delete is a commit that removes the file of the contract. GitOps must prune the ${e.kind} to delete it from the cluster.`]:[]]:Pe(e.kind,_),confirm:D?{label:`Delete the contract`,gitLabel:`Push the delete to Git`,danger:!0}:{label:`Save`},savedMessage:D?`The contract ${e.name} is deleted.`:`The contract ${e.name} is saved.`,preview:r.previewChange,apply:r.applyChange,show:(t,n)=>{f(t,n),l.written(t,e.name,e.namespace)},onCancel:l.cancel,onWriting:u})}):E&&M>0&&!S&&y&&(0,N.jsx)(ue,{count:M,blocked:j??A[0]?.message,onDiscard:l.discard,onReview:()=>l.review({change:Oe(y,b),kind:`save`})}),d&&(0,N.jsx)(`div`,{className:`fixed right-4 bottom-4 z-20`,children:(0,N.jsx)(oe,{result:d,onDismiss:m})})]})}var N,ze;function Be(){return(Be=e((()=>{N=n(),ze=t(),c(),m(),d(),u(),a(),se(),l(),i(),y(),b(),f(),h(),O(),k(),x(),C(),r(),A(),Le(),E(),D(),j(),Re.__docgenInfo={description:`ConnectionDetail is the page of one contract: its own Ready, its writer,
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
}`,signature:{properties:[{key:`previewChange`,value:{name:`signature`,type:`function`,raw:`(change: Change) => Promise<Preview>`,signature:{arguments:[{type:{name:`Change`},name:`change`}],return:{name:`Promise`,elements:[{name:`Preview`}],raw:`Promise<Preview>`}},required:!0}},{key:`applyChange`,value:{name:`signature`,type:`function`,raw:`(change: Change) => Promise<WriteResult>`,signature:{arguments:[{type:{name:`Change`},name:`change`}],return:{name:`Promise`,elements:[{name:`WriteResult`}],raw:`Promise<WriteResult>`}},required:!0}}]}},description:``}}}})))()}var P,F,I,L,R,z,B,V,H,U,W,G,K,q,J,Y,X,Z,Q,$,Ve;function He(){return(He=e((()=>{P=n(),v(),Be(),S(),{expect:F,fn:I,userEvent:L,within:R}=__STORYBOOK_MODULE_TEST__,z=g({"team-a":[{name:`postgres-admin`,keys:[`username`,`password`]},{name:`orders-db`,keys:[`user`,`pass`]}]}),B={previewChange:I(async e=>({objects:[...e.apply,...e.delete??[]].map(e=>{let t=`metadata`in e?{...e.metadata,apiVersion:e.apiVersion,kind:e.kind}:e;return{ref:{apiVersion:t.apiVersion,kind:t.kind,namespace:t.namespace,name:t.name},diff:[{op:`added`,text:`host: pg-2.team-a`}]}}),errors:[]})),applyChange:I(async()=>({ok:!0,mode:`direct`}))},V={title:`setup/connections/ConnectionDetail`,component:Re,args:{target:{kind:`SearchConfig`,namespace:`team-a`,name:`shared-es`},sources:{...w(),errors:[]}},decorators:[e=>(0,P.jsx)(_.Provider,{value:z,children:(0,P.jsx)(e,{})})]},H={name:`Created by hand`},U={name:`Managed by an Elasticsearch cluster`,args:{target:{kind:`SearchConfig`,namespace:`team-a`,name:`orders-es`}}},W={name:`Written by a registration`,args:{target:{kind:`ObjectStorageConfig`,namespace:`team-a`,name:`orders-backup`}}},G={name:`Kept from a registration`,args:{target:{kind:`ObjectStorageConfig`,namespace:`team-a`,name:`old-backup`}}},K={name:`Management Identity of a plane`,args:{target:{kind:`ManagementAuthConfig`,name:`plane-a-optimize`}}},q={name:`Database server with default keys`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`}}},J={name:`Not ready`,args:{target:{kind:`DatabaseConfig`,namespace:`team-a`,name:`orders-db`},sources:{...w(),databaseConfigs:w().databaseConfigs.map(e=>e.metadata.name===`orders-db`?{...e,status:{conditions:[{type:`Ready`,status:`False`,reason:`MissingSecret`,message:`Secret "orders-db" has no key "pass"`,lastTransitionTime:`2026-11-10T09:00:00Z`}]}}:e),errors:[]}}},Y={...w(),databaseConfigs:[],errors:[]},X={name:`Editing a contract created by hand`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`},mode:`direct`,actions:B}},Z={name:`Review of a save`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`},mode:`direct`,actions:B},play:async({canvasElement:e})=>{let t=R(e),n=t.getByLabelText(`Host`);await L.clear(n),await L.type(n,`pg-2.team-a`),await L.click(t.getByRole(`button`,{name:`Review`})),await F(await t.findByRole(`region`,{name:`Review the contract`})).toBeVisible()}},Q={name:`Delete of an unused contract`,args:{target:{kind:`DatabaseServerConfig`,namespace:`team-a`,name:`postgres`},sources:Y,mode:`direct`,actions:B}},$={name:`Delete refused for a used contract`,args:{target:{kind:`DatabaseConfig`,namespace:`team-a`,name:`orders-db`},sources:{...w(),clusters:[...w().clusters,{apiVersion:`core.camunda.io/v1`,kind:`CamundaCluster`,metadata:{namespace:`team-a`,name:`orders-rdbms`},spec:{storage:{database:`orders-db`}}}],errors:[]},mode:`direct`,actions:B}},Ve=[`CreatedByHand`,`ManagedByAnElasticsearchCluster`,`WrittenByARegistration`,`KeptFromARegistration`,`ManagementIdentityOfAPlane`,`DatabaseServerWithDefaultKeys`,`NotReady`,`EditingAContractCreatedByHand`,`ReviewOfASave`,`DeleteOfAnUnusedContract`,`DeleteRefusedForAUsedContract`],H.parameters={...H.parameters,docs:{...H.parameters?.docs,source:{originalSource:`{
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
}`,...J.parameters?.docs?.source}}},X.parameters={...X.parameters,docs:{...X.parameters?.docs,source:{originalSource:`{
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
}`,...$.parameters?.docs?.source}}}})))()}He();export{H as CreatedByHand,q as DatabaseServerWithDefaultKeys,Q as DeleteOfAnUnusedContract,$ as DeleteRefusedForAUsedContract,X as EditingAContractCreatedByHand,G as KeptFromARegistration,U as ManagedByAnElasticsearchCluster,K as ManagementIdentityOfAPlane,J as NotReady,Z as ReviewOfASave,W as WrittenByARegistration,Ve as __namedExportsOrder,V as default};