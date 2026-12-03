import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";import{n,t as r}from"./not-read-RuqQXk-B.js";import{a as i,c as a,i as o,n as s,o as c,s as l}from"./table-DMqbeCkZ.js";import{n as u,t as d}from"./condition-list-DCdiuSbW.js";import{n as f,t as p}from"./condition-badge-XryhSRTh.js";import{a as m,i as h,o as g}from"./claim-tab-B547r_DS.js";import{n as _,t as v}from"./detail-section-CwRj-dB_.js";import{d as y,f as b,h as x,i as S,p as C}from"./request-fixtures-Bo3SSlTF.js";function w({storage:e,unread:t,now:n}){let a=t.includes(e.kind);if(!e.object&&!a)return null;let u=e.object&&x(e),f=a?`Not known`:E;return(0,T.jsxs)(v,{title:e.kind,note:e.name,region:!0,children:[a&&(0,T.jsx)(r,{kinds:[e.kind]}),u&&(0,T.jsxs)(T.Fragment,{children:[u.errors.map(e=>(0,T.jsx)(`p`,{className:`text-sm text-bad`,children:e},e)),(0,T.jsxs)(m,{children:[u.serverClass&&(0,T.jsxs)(h,{label:`Class`,children:[u.serverClass.name,t.includes(`DatabaseServerClass`)?(0,T.jsx)(`span`,{className:`block text-xs text-muted`,children:`Not known`}):!u.serverClass.state.accepted&&(0,T.jsx)(`span`,{className:`block text-xs text-warn`,children:u.serverClass.state.text})]}),(0,T.jsx)(h,{label:`Version`,children:u.version??f}),e.kind===`ElasticsearchCluster`?(0,T.jsx)(h,{label:`Snapshot repository`,children:u.snapshotRepository??f}):(0,T.jsxs)(T.Fragment,{children:[(0,T.jsx)(h,{label:`Earliest restore point`,children:u.reachableFrom??f}),(0,T.jsx)(h,{label:`Recovery request`,children:u.recovery?.requestID??f}),u.recovery?.targetTime&&(0,T.jsx)(h,{label:`Recovery target`,children:u.recovery.targetTime}),u.recovery?.startedAt&&(0,T.jsx)(h,{label:`Recovery started`,children:u.recovery.startedAt}),u.ignoredFields&&(0,T.jsx)(h,{label:`Not used by the class`,children:(0,T.jsx)(`ul`,{"aria-label":`Fields that the class does not use`,children:u.ignoredFields.map(e=>(0,T.jsxs)(`li`,{className:`font-mono text-xs`,children:[`spec.`,e]},e))})})]})]}),e.kind===`DatabaseServer`?null:u.volumes.length>0?(0,T.jsxs)(`table`,{"aria-label":`Volumes`,className:`w-full text-sm`,children:[(0,T.jsx)(c,{children:(0,T.jsxs)(l,{children:[(0,T.jsx)(i,{children:`Volume`}),(0,T.jsx)(i,{children:`Capacity`})]})}),(0,T.jsx)(s,{children:u.volumes.map((e,t)=>`error`in e?(0,T.jsx)(l,{children:(0,T.jsx)(o,{colSpan:2,className:`whitespace-normal`,children:(0,T.jsx)(`span`,{className:`text-bad`,children:e.error})})},t):(0,T.jsxs)(l,{children:[(0,T.jsx)(o,{className:`font-mono text-xs whitespace-normal wrap-anywhere`,children:e.name}),(0,T.jsx)(o,{children:e.capacity})]},e.name))})]}):!a&&(0,T.jsx)(`p`,{className:`text-sm text-muted`,children:`No volumes reported yet`}),a?(0,T.jsx)(`span`,{className:`flex flex-wrap gap-1.5`,children:(0,T.jsx)(p,{type:`Ready`,unknown:!0})}):(0,T.jsx)(d,{label:`${e.name} conditions`,conditions:u.conditions,now:n})]})]})}var T,E;function D(){return(D=e((()=>{T=t(),u(),n(),f(),a(),g(),_(),C(),E=`Not reported yet`,w.__docgenInfo={description:`BuiltinStorage shows the ElasticsearchCluster or DatabaseServer of a
request of built-in storage, with what its status holds. For an
ElasticsearchCluster: the version, the snapshot repository, and the
volumes. For a DatabaseServer: its class with the state of the class, the
version, the earliest restore point, the recovery, and the fields that
the class does not use. Then the conditions. A field that the status does
not hold says "Not reported yet". unread holds the kinds that the page
could not read or that are out of date: while it holds the kind of
storage, the box names that kind, and for an object that it has, it
shows the conditions as Not known, gives Not known in place of "Not
reported yet", and says nothing of missing volumes. While it holds
DatabaseServerClass, the state of the class is Not known. An object that
is not in the namespace shows nothing, unless its kind is unread. now is
the time that the ages count to.`,methods:[],displayName:`BuiltinStorage`,props:{storage:{required:!0,tsType:{name:`union`,raw:`| {
    kind: "ElasticsearchCluster";
    name: string;
    object?: Resource<"ElasticsearchCluster">;
  }
| {
    kind: "DatabaseServer";
    name: string;
    object?: Resource<"DatabaseServer">;
    serverClass?: Resource<"DatabaseServerClass">;
  }`,elements:[{name:`signature`,type:`object`,raw:`{
  kind: "ElasticsearchCluster";
  name: string;
  object?: Resource<"ElasticsearchCluster">;
}`,signature:{properties:[{key:`kind`,value:{name:`literal`,value:`"ElasticsearchCluster"`,required:!0}},{key:`name`,value:{name:`string`,required:!0}},{key:`object`,value:{name:`Resource`,elements:[{name:`literal`,value:`"ElasticsearchCluster"`}],raw:`Resource<"ElasticsearchCluster">`,required:!1}}]}},{name:`signature`,type:`object`,raw:`{
  kind: "DatabaseServer";
  name: string;
  object?: Resource<"DatabaseServer">;
  serverClass?: Resource<"DatabaseServerClass">;
}`,signature:{properties:[{key:`kind`,value:{name:`literal`,value:`"DatabaseServer"`,required:!0}},{key:`name`,value:{name:`string`,required:!0}},{key:`object`,value:{name:`Resource`,elements:[{name:`literal`,value:`"DatabaseServer"`}],raw:`Resource<"DatabaseServer">`,required:!1}},{key:`serverClass`,value:{name:`Resource`,elements:[{name:`literal`,value:`"DatabaseServerClass"`}],raw:`Resource<"DatabaseServerClass">`,required:!1}}]}}]},description:``},unread:{required:!0,tsType:{name:`unknown`},description:``},now:{required:!0,tsType:{name:`string`},description:``}}}})))()}var O,k,A,j,M,N,P;function F(){return(F=e((()=>{D(),y(),O={title:`cluster/BuiltinStorage`,component:w,args:{unread:[],now:b}},k={name:`ElasticsearchCluster`,args:{storage:{kind:`ElasticsearchCluster`,name:`orders-es`,object:{apiVersion:`providers.camunda.io/v1`,kind:`ElasticsearchCluster`,metadata:{namespace:`team-a`,name:`orders-es`},status:{version:`8.19.2`,snapshotRepository:`camunda`,volumes:[{name:`data-orders-es-0`,capacity:`32Gi`},{name:`data-orders-es-1`,capacity:`32Gi`}],conditions:[S(`Ready`,`True`,`Healthy`)]}}}}},A=e=>({apiVersion:`core.camunda.io/v1`,kind:`DatabaseServerClass`,metadata:{name:`cloudnative-pg`},spec:{controller:`camunda.io/cloudnative-pg`},...e&&{status:{conditions:[S(`Accepted`,`True`,`Accepted`)]}}}),j={name:`DatabaseServer with an archive`,args:{storage:{kind:`DatabaseServer`,name:`orders-db`,serverClass:A(!0),object:{apiVersion:`core.camunda.io/v1`,kind:`DatabaseServer`,metadata:{namespace:`team-a`,name:`orders-db`},spec:{class:`cloudnative-pg`,databaseServerConfig:`orders-db`},status:{version:`17.5`,reachableFrom:`2026-11-10T09:58:00Z`,ignoredFields:[`size.instanceClass`],recovery:{requestID:`3f2b1c4d-5e6a-4b7c-8d9e-0f1a2b3c4d5e`,targetTime:`2026-11-15T07:30:00Z`,startedAt:`2026-11-15T07:31:00Z`,contract:`orders-db`,requestedBy:`orders`},conditions:[S(`Ready`,`False`,`ArchiveFailing`,`The plugin could not upload the write-ahead log for 6 minutes`)]}}}}},M={name:`DatabaseServer of a class that no controller serves`,args:{storage:{kind:`DatabaseServer`,name:`orders-db`,serverClass:A(!1),object:{apiVersion:`core.camunda.io/v1`,kind:`DatabaseServer`,metadata:{namespace:`team-a`,name:`orders-db`},spec:{class:`cloudnative-pg`,databaseServerConfig:`orders-db`}}}}},N={name:`ElasticsearchCluster not read`,args:{storage:{kind:`ElasticsearchCluster`,name:`orders-es`},unread:[`ElasticsearchCluster`]}},P=[`ElasticsearchCluster`,`DatabaseServerWithArchive`,`DatabaseServerOfAClassThatNoControllerServes`,`NotReadYet`],k.parameters={...k.parameters,docs:{...k.parameters?.docs,source:{originalSource:`{
  name: "ElasticsearchCluster",
  args: {
    storage: {
      kind: "ElasticsearchCluster",
      name: "orders-es",
      object: {
        apiVersion: "providers.camunda.io/v1",
        kind: "ElasticsearchCluster",
        metadata: {
          namespace: "team-a",
          name: "orders-es"
        },
        status: {
          version: "8.19.2",
          snapshotRepository: "camunda",
          volumes: [{
            name: "data-orders-es-0",
            capacity: "32Gi"
          }, {
            name: "data-orders-es-1",
            capacity: "32Gi"
          }],
          conditions: [fixtureCondition("Ready", "True", "Healthy")]
        }
      } as unknown as Resource<"ElasticsearchCluster">
    }
  }
}`,...k.parameters?.docs?.source}}},j.parameters={...j.parameters,docs:{...j.parameters?.docs,source:{originalSource:`{
  name: "DatabaseServer with an archive",
  args: {
    storage: {
      kind: "DatabaseServer",
      name: "orders-db",
      serverClass: serverClass(true),
      object: {
        apiVersion: "core.camunda.io/v1",
        kind: "DatabaseServer",
        metadata: {
          namespace: "team-a",
          name: "orders-db"
        },
        spec: {
          class: "cloudnative-pg",
          databaseServerConfig: "orders-db"
        },
        status: {
          version: "17.5",
          reachableFrom: "2026-11-10T09:58:00Z",
          ignoredFields: ["size.instanceClass"],
          recovery: {
            requestID: "3f2b1c4d-5e6a-4b7c-8d9e-0f1a2b3c4d5e",
            targetTime: "2026-11-15T07:30:00Z",
            startedAt: "2026-11-15T07:31:00Z",
            contract: "orders-db",
            requestedBy: "orders"
          },
          conditions: [fixtureCondition("Ready", "False", "ArchiveFailing", "The plugin could not upload the write-ahead log for 6 minutes")]
        }
      } as unknown as Resource<"DatabaseServer">
    }
  }
}`,...j.parameters?.docs?.source}}},M.parameters={...M.parameters,docs:{...M.parameters?.docs,source:{originalSource:`{
  name: "DatabaseServer of a class that no controller serves",
  args: {
    storage: {
      kind: "DatabaseServer",
      name: "orders-db",
      serverClass: serverClass(false),
      object: {
        apiVersion: "core.camunda.io/v1",
        kind: "DatabaseServer",
        metadata: {
          namespace: "team-a",
          name: "orders-db"
        },
        spec: {
          class: "cloudnative-pg",
          databaseServerConfig: "orders-db"
        }
      } as unknown as Resource<"DatabaseServer">
    }
  }
}`,...M.parameters?.docs?.source}}},N.parameters={...N.parameters,docs:{...N.parameters?.docs,source:{originalSource:`{
  name: "ElasticsearchCluster not read",
  args: {
    storage: {
      kind: "ElasticsearchCluster",
      name: "orders-es"
    },
    unread: ["ElasticsearchCluster"]
  }
}`,...N.parameters?.docs?.source}}}})))()}F();export{M as DatabaseServerOfAClassThatNoControllerServes,j as DatabaseServerWithArchive,k as ElasticsearchCluster,N as NotReadYet,P as __namedExportsOrder,O as default};