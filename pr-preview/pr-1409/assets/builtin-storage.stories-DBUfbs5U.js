import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";import{n,t as r}from"./setup-link-4v7XQsC_.js";import{r as i,t as a}from"./not-read-S-1StbkR.js";import{a as o,c as s,i as c,n as l,o as u,s as d}from"./table-DfNLc_W0.js";import{n as f,t as p}from"./condition-list-CDwIKpGE.js";import{n as m,t as h}from"./condition-badge-CkEa0xii.js";import{l as g}from"./values-g5wDM026.js";import{i as _,n as v}from"./class-view-C45G-rYB.js";import{i as y,r as b}from"./kinds-DU948QE0.js";import{a as x,o as S,s as C}from"./claim-tab-C7C4JWrB.js";import{n as w,t as T}from"./detail-section-CAxE1iw4.js";import{d as E,f as D,h as O,i as k,p as A}from"./request-fixtures-CaLTjzkL.js";function j({storage:e,unread:t,now:n}){let i=t.includes(e.kind);if(!e.object&&!i)return null;let s=e.object&&O(e),f=b(e.kind),m=i?`Not known`:N;return(0,M.jsxs)(T,{title:e.kind,note:e.name,region:!0,children:[i&&(0,M.jsx)(a,{kinds:[e.kind]}),s&&(0,M.jsxs)(M.Fragment,{children:[s.errors.map(e=>(0,M.jsx)(`p`,{className:`text-sm text-bad`,children:e},e)),(0,M.jsxs)(S,{children:[s.serverClass&&(0,M.jsxs)(x,{label:`Class`,children:[e.serverClass?(0,M.jsx)(r,{href:v(f,s.serverClass.name),className:`relative text-info underline-offset-2 hit-area hover:underline`,children:s.serverClass.name}):s.serverClass.name,t.includes(f.classKind)?(0,M.jsx)(`span`,{className:`block text-xs text-muted`,children:`Not known`}):!s.serverClass.state.accepted&&(0,M.jsx)(`span`,{className:`block text-xs text-warn`,children:s.serverClass.state.text})]}),(0,M.jsx)(x,{label:`Version`,children:s.version??m}),e.kind===`DatabaseServer`?(0,M.jsxs)(M.Fragment,{children:[(0,M.jsx)(x,{label:`Earliest restore point`,children:s.reachableFrom??m}),(0,M.jsx)(x,{label:`Recovery request`,children:s.recovery?.requestID??m}),s.recovery?.targetTime&&(0,M.jsx)(x,{label:`Recovery target`,children:s.recovery.targetTime}),s.recovery?.startedAt&&(0,M.jsx)(x,{label:`Recovery started`,children:s.recovery.startedAt})]}):(0,M.jsx)(x,{label:`Snapshot repository`,children:s.snapshotRepository??m}),s.ignoredFields&&(0,M.jsx)(x,{label:`Not used by the class`,children:(0,M.jsx)(`ul`,{"aria-label":`Fields that the class does not use`,children:s.ignoredFields.map(e=>(0,M.jsxs)(`li`,{className:`font-mono text-xs`,children:[`spec.`,e]},e))})})]}),s.parameters&&(0,M.jsxs)(M.Fragment,{children:[(0,M.jsxs)(`table`,{"aria-label":`PostgreSQL parameters`,className:`w-full text-sm`,children:[(0,M.jsx)(u,{children:(0,M.jsxs)(d,{children:[(0,M.jsx)(o,{children:`PostgreSQL parameter`}),(0,M.jsx)(o,{children:`Value`})]})}),(0,M.jsx)(l,{children:s.parameters.map(e=>(0,M.jsxs)(d,{children:[(0,M.jsx)(c,{className:`font-mono text-xs whitespace-normal wrap-anywhere`,children:e.name}),(0,M.jsx)(c,{className:`whitespace-normal wrap-anywhere`,children:e.value})]},e.name))})]}),(0,M.jsx)(`p`,{className:`text-sm text-muted`,children:`A change of some parameters restarts the instances of the server. A server with one instance is down during the restart.`})]}),e.kind===`DatabaseServer`?null:s.volumes.length>0?(0,M.jsxs)(`table`,{"aria-label":`Volumes`,className:`w-full text-sm`,children:[(0,M.jsx)(u,{children:(0,M.jsxs)(d,{children:[(0,M.jsx)(o,{children:`Volume`}),(0,M.jsx)(o,{children:`Capacity`})]})}),(0,M.jsx)(l,{children:s.volumes.map((e,t)=>`error`in e?(0,M.jsx)(d,{children:(0,M.jsx)(c,{colSpan:2,className:`whitespace-normal`,children:(0,M.jsx)(`span`,{className:`text-bad`,children:e.error})})},t):(0,M.jsxs)(d,{children:[(0,M.jsx)(c,{className:`font-mono text-xs whitespace-normal wrap-anywhere`,children:e.name}),(0,M.jsx)(c,{children:e.capacity})]},e.name))})]}):!i&&(0,M.jsx)(`p`,{className:`text-sm text-muted`,children:`No volumes reported yet`}),i?(0,M.jsx)(`span`,{className:`flex flex-wrap gap-1.5`,children:(0,M.jsx)(h,{type:`Ready`,unknown:!0})}):(0,M.jsx)(p,{label:`${e.name} conditions`,conditions:s.conditions,now:n})]})]})}var M,N;function P(){return(P=e((()=>{M=t(),n(),f(),i(),m(),g(),s(),_(),y(),C(),w(),A(),N=`Not reported yet`})))()}var F,I,L,R,z,B,V,H,U,W,G,K;function q(){return(q=e((()=>{P(),E(),F={title:`cluster/BuiltinStorage`,component:j,args:{unread:[],now:D}},I=e=>({apiVersion:`core.camunda.io/v1`,kind:`DatabaseServerClass`,metadata:{name:`cloudnative-pg`},spec:{controller:`camunda.io/cloudnative-pg`},...e&&{status:{conditions:[k(`Accepted`,`True`,`Accepted`)]}}}),L={name:`DatabaseServer with an archive`,args:{storage:{kind:`DatabaseServer`,name:`orders-db`,serverClass:I(!0),object:{apiVersion:`core.camunda.io/v1`,kind:`DatabaseServer`,metadata:{namespace:`team-a`,name:`orders-db`},spec:{class:`cloudnative-pg`,databaseServerConfig:`orders-db`},status:{version:`17.5`,reachableFrom:`2026-11-10T09:58:00Z`,ignoredFields:[`size.instanceClass`],recovery:{requestID:`3f2b1c4d-5e6a-4b7c-8d9e-0f1a2b3c4d5e`,targetTime:`2026-11-15T07:30:00Z`,startedAt:`2026-11-15T07:31:00Z`,contract:`orders-db`,requestedBy:`orders`},conditions:[k(`Ready`,`False`,`ArchiveFailing`,`The plugin could not upload the write-ahead log for 6 minutes`)]}}}}},R={name:`DatabaseServer with PostgreSQL parameters`,args:{storage:{kind:`DatabaseServer`,name:`orders-db`,serverClass:I(!0),object:{apiVersion:`core.camunda.io/v1`,kind:`DatabaseServer`,metadata:{namespace:`team-a`,name:`orders-db`},spec:{class:`cloudnative-pg`,databaseServerConfig:`orders-db`,parameters:{max_connections:`300`,log_destination:`stderr`}},status:{version:`17`,parameters:{max_connections:`300`,work_mem:`8MB`,log_min_duration_statement:`1s`},conditions:[k(`Ready`,`True`,`Healthy`),k(`ParametersReady`,`False`,`ParameterRefused`,`The server does not give these parameters to PostgreSQL: log_destination: CloudNativePG refused it: Can't set fixed configuration parameter.`)]}}}}},z={name:`DatabaseServer of a class that no controller serves`,args:{storage:{kind:`DatabaseServer`,name:`orders-db`,serverClass:I(!1),object:{apiVersion:`core.camunda.io/v1`,kind:`DatabaseServer`,metadata:{namespace:`team-a`,name:`orders-db`},spec:{class:`cloudnative-pg`,databaseServerConfig:`orders-db`}}}}},B=e=>({apiVersion:`core.camunda.io/v1`,kind:`SearchServerClass`,metadata:{name:`eck`},spec:{controller:`camunda.io/eck`},status:{conditions:[k(`Accepted`,e,e===`True`?`Accepted`:`ECKNotInstalled`)]}}),V=e=>({apiVersion:`core.camunda.io/v1`,kind:`SearchServer`,metadata:{namespace:`team-a`,name:`orders-search`},spec:{class:`eck`,engine:`elasticsearch`},...e&&{status:e}}),H={name:`SearchServer ready`,args:{storage:{kind:`SearchServer`,name:`orders-search`,serverClass:B(`True`),object:V({version:`9.4.1`,snapshotRepository:`orders-search`,ignoredFields:[`size.instanceClass`],volumes:[{name:`elasticsearch-data-orders-search-es-default-0`,capacity:`50Gi`}],conditions:[k(`Ready`,`True`,`Healthy`)]})}}},U={name:`SearchServer of a class that no controller accepted`,args:{storage:{kind:`SearchServer`,name:`orders-search`,serverClass:B(`False`),object:V()}}},W={name:`SearchServer while its classes are not read`,args:{storage:{kind:`SearchServer`,name:`orders-search`,object:V()},unread:[`SearchServerClass`]}},G={name:`SearchServer not read`,args:{storage:{kind:`SearchServer`,name:`orders-search`},unread:[`SearchServer`]}},K=[`DatabaseServerWithArchive`,`DatabaseServerWithParameters`,`DatabaseServerOfAClassThatNoControllerServes`,`SearchServerReady`,`SearchServerClassNotAccepted`,`SearchServerClassUnread`,`NotReadYet`],L.parameters={...L.parameters,docs:{...L.parameters?.docs,source:{originalSource:`{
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
}`,...L.parameters?.docs?.source}}},R.parameters={...R.parameters,docs:{...R.parameters?.docs,source:{originalSource:`{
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
}`,...R.parameters?.docs?.source}}},z.parameters={...z.parameters,docs:{...z.parameters?.docs,source:{originalSource:`{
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
}`,...z.parameters?.docs?.source}}},H.parameters={...H.parameters,docs:{...H.parameters?.docs,source:{originalSource:`{
  name: "SearchServer ready",
  args: {
    storage: {
      kind: "SearchServer",
      name: "orders-search",
      serverClass: searchServerClass("True"),
      object: searchServer({
        version: "9.4.1",
        snapshotRepository: "orders-search",
        ignoredFields: ["size.instanceClass"],
        volumes: [
          {
            name: "elasticsearch-data-orders-search-es-default-0",
            capacity: "50Gi",
          },
        ],
        conditions: [fixtureCondition("Ready", "True", "Healthy")],
      }),
    },
  },
}`,...H.parameters?.docs?.source}}},U.parameters={...U.parameters,docs:{...U.parameters?.docs,source:{originalSource:`{
  name: "SearchServer of a class that no controller accepted",
  args: {
    storage: {
      kind: "SearchServer",
      name: "orders-search",
      serverClass: searchServerClass("False"),
      object: searchServer(),
    },
  },
}`,...U.parameters?.docs?.source}}},W.parameters={...W.parameters,docs:{...W.parameters?.docs,source:{originalSource:`{
  name: "SearchServer while its classes are not read",
  args: {
    storage: {
      kind: "SearchServer",
      name: "orders-search",
      object: searchServer(),
    },
    unread: ["SearchServerClass"],
  },
}`,...W.parameters?.docs?.source}}},G.parameters={...G.parameters,docs:{...G.parameters?.docs,source:{originalSource:`{
  name: "SearchServer not read",
  args: {
    storage: { kind: "SearchServer", name: "orders-search" },
    unread: ["SearchServer"],
  },
}`,...G.parameters?.docs?.source}}}})))()}q();export{z as DatabaseServerOfAClassThatNoControllerServes,L as DatabaseServerWithArchive,R as DatabaseServerWithParameters,G as NotReadYet,U as SearchServerClassNotAccepted,W as SearchServerClassUnread,H as SearchServerReady,K as __namedExportsOrder,F as default};