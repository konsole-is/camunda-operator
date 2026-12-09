import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";import{n,t as r}from"./link-C2zFYH3z.js";import{r as i,t as a}from"./not-read-S-1StbkR.js";import{a as o,c as s,i as c,n as l,o as u,s as d}from"./table-BHnYiVcw.js";import{n as f,t as p}from"./condition-list-Dr2bGYxB.js";import{n as m,t as h}from"./condition-badge-DvsNKedA.js";import{l as g}from"./values-DdQpEfJg.js";import{i as _,n as v}from"./class-view-qKRViL_T.js";import{a as y,o as b,s as x}from"./claim-tab-DhzjBM02.js";import{n as S,t as C}from"./detail-section-HcAZNhEm.js";import{d as w,f as T,h as E,i as D,p as O}from"./request-fixtures-2eka7o5Q.js";function k({storage:e,unread:t,now:r}){let i=t.includes(e.kind);if(!e.object&&!i)return null;let s=e.object&&E(e),f=i?`Not known`:j;return(0,A.jsxs)(C,{title:e.kind,note:e.name,region:!0,children:[i&&(0,A.jsx)(a,{kinds:[e.kind]}),s&&(0,A.jsxs)(A.Fragment,{children:[s.errors.map(e=>(0,A.jsx)(`p`,{className:`text-sm text-bad`,children:e},e)),(0,A.jsxs)(b,{children:[s.serverClass&&(0,A.jsxs)(y,{label:`Class`,children:[e.kind===`DatabaseServer`&&e.serverClass?(0,A.jsx)(n,{href:v(s.serverClass.name),className:`relative text-info underline-offset-2 hit-area hover:underline`,children:s.serverClass.name}):s.serverClass.name,t.includes(`DatabaseServerClass`)?(0,A.jsx)(`span`,{className:`block text-xs text-muted`,children:`Not known`}):!s.serverClass.state.accepted&&(0,A.jsx)(`span`,{className:`block text-xs text-warn`,children:s.serverClass.state.text})]}),(0,A.jsx)(y,{label:`Version`,children:s.version??f}),e.kind===`ElasticsearchCluster`?(0,A.jsx)(y,{label:`Snapshot repository`,children:s.snapshotRepository??f}):(0,A.jsxs)(A.Fragment,{children:[(0,A.jsx)(y,{label:`Earliest restore point`,children:s.reachableFrom??f}),(0,A.jsx)(y,{label:`Recovery request`,children:s.recovery?.requestID??f}),s.recovery?.targetTime&&(0,A.jsx)(y,{label:`Recovery target`,children:s.recovery.targetTime}),s.recovery?.startedAt&&(0,A.jsx)(y,{label:`Recovery started`,children:s.recovery.startedAt}),s.ignoredFields&&(0,A.jsx)(y,{label:`Not used by the class`,children:(0,A.jsx)(`ul`,{"aria-label":`Fields that the class does not use`,children:s.ignoredFields.map(e=>(0,A.jsxs)(`li`,{className:`font-mono text-xs`,children:[`spec.`,e]},e))})})]})]}),s.parameters&&(0,A.jsxs)(A.Fragment,{children:[(0,A.jsxs)(`table`,{"aria-label":`PostgreSQL parameters`,className:`w-full text-sm`,children:[(0,A.jsx)(u,{children:(0,A.jsxs)(d,{children:[(0,A.jsx)(o,{children:`PostgreSQL parameter`}),(0,A.jsx)(o,{children:`Value`})]})}),(0,A.jsx)(l,{children:s.parameters.map(e=>(0,A.jsxs)(d,{children:[(0,A.jsx)(c,{className:`font-mono text-xs whitespace-normal wrap-anywhere`,children:e.name}),(0,A.jsx)(c,{className:`whitespace-normal wrap-anywhere`,children:e.value})]},e.name))})]}),(0,A.jsx)(`p`,{className:`text-sm text-muted`,children:`A change of some parameters restarts the instances of the server. A server with one instance is down during the restart.`})]}),e.kind===`DatabaseServer`?null:s.volumes.length>0?(0,A.jsxs)(`table`,{"aria-label":`Volumes`,className:`w-full text-sm`,children:[(0,A.jsx)(u,{children:(0,A.jsxs)(d,{children:[(0,A.jsx)(o,{children:`Volume`}),(0,A.jsx)(o,{children:`Capacity`})]})}),(0,A.jsx)(l,{children:s.volumes.map((e,t)=>`error`in e?(0,A.jsx)(d,{children:(0,A.jsx)(c,{colSpan:2,className:`whitespace-normal`,children:(0,A.jsx)(`span`,{className:`text-bad`,children:e.error})})},t):(0,A.jsxs)(d,{children:[(0,A.jsx)(c,{className:`font-mono text-xs whitespace-normal wrap-anywhere`,children:e.name}),(0,A.jsx)(c,{children:e.capacity})]},e.name))})]}):!i&&(0,A.jsx)(`p`,{className:`text-sm text-muted`,children:`No volumes reported yet`}),i?(0,A.jsx)(`span`,{className:`flex flex-wrap gap-1.5`,children:(0,A.jsx)(h,{type:`Ready`,unknown:!0})}):(0,A.jsx)(p,{label:`${e.name} conditions`,conditions:s.conditions,now:r})]})]})}var A,j;function M(){return(M=e((()=>{A=t(),r(),f(),i(),m(),g(),_(),s(),x(),S(),O(),j=`Not reported yet`})))()}var N,P,F,I,L,R,z,B;function V(){return(V=e((()=>{M(),w(),N={title:`cluster/BuiltinStorage`,component:k,args:{unread:[],now:T}},P={name:`ElasticsearchCluster`,args:{storage:{kind:`ElasticsearchCluster`,name:`orders-es`,object:{apiVersion:`providers.camunda.io/v1`,kind:`ElasticsearchCluster`,metadata:{namespace:`team-a`,name:`orders-es`},status:{version:`8.19.2`,snapshotRepository:`camunda`,volumes:[{name:`data-orders-es-0`,capacity:`32Gi`},{name:`data-orders-es-1`,capacity:`32Gi`}],conditions:[D(`Ready`,`True`,`Healthy`)]}}}}},F=e=>({apiVersion:`core.camunda.io/v1`,kind:`DatabaseServerClass`,metadata:{name:`cloudnative-pg`},spec:{controller:`camunda.io/cloudnative-pg`},...e&&{status:{conditions:[D(`Accepted`,`True`,`Accepted`)]}}}),I={name:`DatabaseServer with an archive`,args:{storage:{kind:`DatabaseServer`,name:`orders-db`,serverClass:F(!0),object:{apiVersion:`core.camunda.io/v1`,kind:`DatabaseServer`,metadata:{namespace:`team-a`,name:`orders-db`},spec:{class:`cloudnative-pg`,databaseServerConfig:`orders-db`},status:{version:`17.5`,reachableFrom:`2026-11-10T09:58:00Z`,ignoredFields:[`size.instanceClass`],recovery:{requestID:`3f2b1c4d-5e6a-4b7c-8d9e-0f1a2b3c4d5e`,targetTime:`2026-11-15T07:30:00Z`,startedAt:`2026-11-15T07:31:00Z`,contract:`orders-db`,requestedBy:`orders`},conditions:[D(`Ready`,`False`,`ArchiveFailing`,`The plugin could not upload the write-ahead log for 6 minutes`)]}}}}},L={name:`DatabaseServer with PostgreSQL parameters`,args:{storage:{kind:`DatabaseServer`,name:`orders-db`,serverClass:F(!0),object:{apiVersion:`core.camunda.io/v1`,kind:`DatabaseServer`,metadata:{namespace:`team-a`,name:`orders-db`},spec:{class:`cloudnative-pg`,databaseServerConfig:`orders-db`,parameters:{max_connections:`300`,log_destination:`stderr`}},status:{version:`17`,parameters:{max_connections:`300`,work_mem:`8MB`,log_min_duration_statement:`1s`},conditions:[D(`Ready`,`True`,`Healthy`),D(`ParametersReady`,`False`,`ParameterRefused`,`The server does not give these parameters to PostgreSQL: log_destination: CloudNativePG refused it: Can't set fixed configuration parameter.`)]}}}}},R={name:`DatabaseServer of a class that no controller serves`,args:{storage:{kind:`DatabaseServer`,name:`orders-db`,serverClass:F(!1),object:{apiVersion:`core.camunda.io/v1`,kind:`DatabaseServer`,metadata:{namespace:`team-a`,name:`orders-db`},spec:{class:`cloudnative-pg`,databaseServerConfig:`orders-db`}}}}},z={name:`ElasticsearchCluster not read`,args:{storage:{kind:`ElasticsearchCluster`,name:`orders-es`},unread:[`ElasticsearchCluster`]}},B=[`ElasticsearchCluster`,`DatabaseServerWithArchive`,`DatabaseServerWithParameters`,`DatabaseServerOfAClassThatNoControllerServes`,`NotReadYet`],P.parameters={...P.parameters,docs:{...P.parameters?.docs,source:{originalSource:`{
  name: "ElasticsearchCluster",
  args: {
    storage: {
      kind: "ElasticsearchCluster",
      name: "orders-es",
      object: {
        apiVersion: "providers.camunda.io/v1",
        kind: "ElasticsearchCluster",
        metadata: { namespace: "team-a", name: "orders-es" },
        status: {
          version: "8.19.2",
          snapshotRepository: "camunda",
          volumes: [
            { name: "data-orders-es-0", capacity: "32Gi" },
            { name: "data-orders-es-1", capacity: "32Gi" },
          ],
          conditions: [fixtureCondition("Ready", "True", "Healthy")],
        },
      } as unknown as Resource<"ElasticsearchCluster">,
    },
  },
}`,...P.parameters?.docs?.source}}},I.parameters={...I.parameters,docs:{...I.parameters?.docs,source:{originalSource:`{
  name: "DatabaseServer with an archive",
  args: {
    storage: {
      kind: "DatabaseServer",
      name: "orders-db",
      serverClass: serverClass(true),
      object: {
        apiVersion: "core.camunda.io/v1",
        kind: "DatabaseServer",
        metadata: { namespace: "team-a", name: "orders-db" },
        spec: { class: "cloudnative-pg", databaseServerConfig: "orders-db" },
        status: {
          version: "17.5",
          reachableFrom: "2026-11-10T09:58:00Z",
          ignoredFields: ["size.instanceClass"],
          recovery: {
            requestID: "3f2b1c4d-5e6a-4b7c-8d9e-0f1a2b3c4d5e",
            targetTime: "2026-11-15T07:30:00Z",
            startedAt: "2026-11-15T07:31:00Z",
            contract: "orders-db",
            requestedBy: "orders",
          },
          conditions: [
            fixtureCondition(
              "Ready",
              "False",
              "ArchiveFailing",
              "The plugin could not upload the write-ahead log for 6 minutes",
            ),
          ],
        },
      } as unknown as Resource<"DatabaseServer">,
    },
  },
}`,...I.parameters?.docs?.source}}},L.parameters={...L.parameters,docs:{...L.parameters?.docs,source:{originalSource:`{
  name: "DatabaseServer with PostgreSQL parameters",
  args: {
    storage: {
      kind: "DatabaseServer",
      name: "orders-db",
      serverClass: serverClass(true),
      object: {
        apiVersion: "core.camunda.io/v1",
        kind: "DatabaseServer",
        metadata: { namespace: "team-a", name: "orders-db" },
        spec: {
          class: "cloudnative-pg",
          databaseServerConfig: "orders-db",
          parameters: { max_connections: "300", log_destination: "stderr" },
        },
        status: {
          version: "17",
          parameters: {
            max_connections: "300",
            work_mem: "8MB",
            log_min_duration_statement: "1s",
          },
          conditions: [
            fixtureCondition("Ready", "True", "Healthy"),
            fixtureCondition(
              "ParametersReady",
              "False",
              "ParameterRefused",
              "The server does not give these parameters to PostgreSQL: log_destination: CloudNativePG refused it: Can't set fixed configuration parameter.",
            ),
          ],
        },
      } as unknown as Resource<"DatabaseServer">,
    },
  },
}`,...L.parameters?.docs?.source}}},R.parameters={...R.parameters,docs:{...R.parameters?.docs,source:{originalSource:`{
  name: "DatabaseServer of a class that no controller serves",
  args: {
    storage: {
      kind: "DatabaseServer",
      name: "orders-db",
      serverClass: serverClass(false),
      object: {
        apiVersion: "core.camunda.io/v1",
        kind: "DatabaseServer",
        metadata: { namespace: "team-a", name: "orders-db" },
        spec: { class: "cloudnative-pg", databaseServerConfig: "orders-db" },
      } as unknown as Resource<"DatabaseServer">,
    },
  },
}`,...R.parameters?.docs?.source}}},z.parameters={...z.parameters,docs:{...z.parameters?.docs,source:{originalSource:`{
  name: "ElasticsearchCluster not read",
  args: {
    storage: { kind: "ElasticsearchCluster", name: "orders-es" },
    unread: ["ElasticsearchCluster"],
  },
}`,...z.parameters?.docs?.source}}}})))()}V();export{R as DatabaseServerOfAClassThatNoControllerServes,I as DatabaseServerWithArchive,L as DatabaseServerWithParameters,P as ElasticsearchCluster,z as NotReadYet,B as __namedExportsOrder,N as default};