import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-OXVNg_XM.js";import{o as r,x as i}from"./labels-CDoxw-wk.js";import{r as a,t as o}from"./component-card-iIaO-Jup.js";import{a as s,i as c,s as l,t as u}from"./cards-BcRtyxXM.js";function d(e,t,n=!0){return{kind:`Pod`,metadata:{name:e,labels:{[r]:t,...t.startsWith(`optimize-`)&&{"camunda.io/optimize-uid":`uid-orders-optimize`}}},status:n?{phase:`Running`,conditions:[{type:`Ready`,status:`True`}]}:{phase:`Running`,containerStatuses:[{name:`zeebe`,image:`camunda/zeebe`,imageID:``,ready:!1,restartCount:4,state:{waiting:{reason:`CrashLoopBackOff`}}}]}}}function f(e,t,n){return{pod:e,cpu:{usedCores:t,limitCores:1},memory:{usedBytes:n,limitBytes:2*1024**3}}}function p(e,t){return{kind:`PluginRequest`,metadata:{name:e,namespace:`team-a`},status:t}}function m(e,t,n,r,i={}){return{id:`section:${e}`,section:e,label:t,order:n,selection:{section:e,registration:r},...i}}var h,g,_,v,y,b,x,S,C,w,T,E,D,O,k,A,j;function M(){return(M=e((()=>{n(),i(),c(),a(),t(),{expect:h,fn:g}=__STORYBOOK_MODULE_TEST__,_=e=>({type:e,status:`True`,reason:`Healthy`}),v={operate:{mode:`Standalone`},tasklist:{mode:`Standalone`},admin:{mode:`Standalone`},connectors:{enabled:!0}},y=[d(`orders-zeebe-0`,`zeebe`),d(`orders-zeebe-1`,`zeebe`),d(`orders-zeebe-2`,`zeebe`),d(`orders-gateway-7c9f-a`,`gateway`),d(`orders-operate-5d8b-a`,`operate`),d(`orders-tasklist-6b4c-a`,`tasklist`),d(`orders-admin-8f2d-a`,`admin`),d(`orders-connectors-4a1e-a`,`connectors`),d(`orders-optimize-webapp-a`,`optimize-webapp`),d(`orders-optimize-importer-a`,`optimize-importer`)],b={kind:`CamundaOptimize`,metadata:{name:`orders-optimize`,namespace:`team-a`,uid:`uid-orders-optimize`},spec:{clusterRef:{name:`orders`}},status:{conditions:[_(`Ready`)]}},x=[{partition:1,leader:`orders-zeebe-0`,followers:[`orders-zeebe-1`,`orders-zeebe-2`],health:`unknown`},{partition:2,leader:`orders-zeebe-1`,followers:[`orders-zeebe-0`,`orders-zeebe-2`],health:`unknown`},{partition:3,leader:`orders-zeebe-2`,followers:[`orders-zeebe-0`,`orders-zeebe-1`],health:`unknown`}],S={title:`cluster/ComponentCards`,component:o,args:{onOpen:g()}},C=u({spec:v,pods:y,conditions:[`ZeebeReady`,`GatewayReady`,`OperateReady`,`TasklistReady`,`AdminReady`,`ConnectorsReady`].map(_),optimize:b,usage:y.map((e,t)=>f(e.metadata?.name??``,.1*(t+1),.8*1024**3)),partitions:x.map(e=>({...e,followers:[...e.followers]}))}),w={name:`All used and ready`,args:{cards:C,hrefOf:e=>`?tab=overview&component=${e}`}},T=(e,t)=>({kind:e,name:t,onOrphan:`Kept`}),E={name:`Section cards`,args:{cards:[...C,...l([m(`cloud-identity`,`Cloud identity`,1,`aws-iam-role`,{request:p(`orders-cloud-identity`,{summary:[{label:`Role`,value:`orders-camunda`}],resources:[T(`IAMRole`,`orders-camunda`)]}),condition:_(`Ready`)}),m(`backup-storage`,`Backup storage`,2,`aws-s3`,{request:p(`orders-backup-storage`,{summary:[{label:`Bucket`,value:`orders-backups-eu-west-1`}],resources:[T(`S3Bucket`,`orders-backups-eu-west-1`),T(`Grant`,`orders-backup-storage-read`)]}),condition:{status:`False`,reason:`GrantRejected`,message:`Grant orders-backup-storage-read has Ready=False`}}),m(`encryption-key`,`Encryption key`,3,`aws-kms-key`,{request:p(`orders-encryption-key`,{summary:[{label:`Key`,value:`Pending deletion`,severity:`Error`}],resources:[T(`KMSKey`,`orders-encryption-key`)]}),condition:{status:`False`,reason:`KeyPendingDeletion`,message:`The key is scheduled for deletion`}}),m(`access`,`Access`,4,`gateway-access`)])],hrefOf:e=>s(e)}},D={name:`Long summary label`,args:{cards:[...C,...l([m(`cloud-identity`,`Cloud identity`,1,`oidc-identity`,{request:p(`orders-cloud-identity`,{summary:[{label:`Issuer`,value:`https://login.example.com/realms/camunda`}],resources:[]}),condition:_(`Ready`)}),m(`secondary-storage`,`Secondary storage`,5,`existing-search`,{request:p(`orders-secondary-storage`,{summary:[{label:`SearchConfig`,value:`orders-storage, Ready`}],resources:[]}),condition:_(`Ready`)})])],hrefOf:e=>s(e)},play:async({canvasElement:e})=>{for(let t of e.querySelectorAll(`article dt, article dd`))await h(t.scrollWidth,`"${t.textContent}" is wider than its column`).toBeLessThanOrEqual(t.clientWidth)}},O={name:`Degraded brokers`,args:{cards:u({spec:{},pods:[d(`orders-zeebe-0`,`zeebe`),d(`orders-zeebe-1`,`zeebe`),d(`orders-zeebe-2`,`zeebe`,!1),d(`orders-gateway-7c9f-a`,`gateway`)],conditions:[{type:`ZeebeReady`,status:`False`,reason:`Degraded`,message:`2 of 3 pods are ready`},_(`GatewayReady`)],usage:[f(`orders-gateway-7c9f-a`,.35,1.1*1024**3)],partitions:[{partition:1,leader:`orders-zeebe-0`,followers:[`orders-zeebe-1`],health:`unknown`},{partition:2,leader:`orders-zeebe-1`,followers:[`orders-zeebe-0`],health:`unknown`},{partition:3,followers:[`orders-zeebe-0`],health:`unknown`}]})}},k={name:`Embedded apps, Connectors and Optimize not used`,args:{cards:u({spec:{},pods:[d(`orders-zeebe-0`,`zeebe`),d(`orders-gateway-7c9f-a`,`gateway`)],conditions:[_(`ZeebeReady`),_(`GatewayReady`),{type:`OperateReady`,status:`True`,reason:`Disabled`}],usage:[f(`orders-gateway-7c9f-a`,.2,.5*1024**3)],partitions:[{partition:1,leader:`orders-zeebe-0`,followers:[],health:`unknown`}]})}},A={name:`Usage not available`,args:{cards:u({spec:v,pods:y,conditions:[_(`ZeebeReady`),_(`GatewayReady`)],optimize:b,usage:`unavailable`,partitions:`unavailable`})}},j=[`AllUsedAndReady`,`SectionCards`,`LongSummaryLabel`,`DegradedBrokers`,`EmbeddedAppsConnectorsAndOptimizeNotUsed`,`UsageNotAvailable`],w.parameters={...w.parameters,docs:{...w.parameters?.docs,source:{originalSource:`{
  name: "All used and ready",
  args: {
    cards: allUsedAndReady,
    hrefOf: (id) => \`?tab=overview&component=\${id}\`,
  },
}`,...w.parameters?.docs?.source}}},E.parameters={...E.parameters,docs:{...E.parameters?.docs,source:{originalSource:`{
  name: "Section cards",
  args: {
    cards: [
      ...allUsedAndReady,
      ...sectionCards([
        section("cloud-identity", "Cloud identity", 1, "aws-iam-role", {
          request: request("orders-cloud-identity", {
            summary: [{ label: "Role", value: "orders-camunda" }],
            resources: [resource("IAMRole", "orders-camunda")],
          }),
          condition: healthy("Ready"),
        }),
        section("backup-storage", "Backup storage", 2, "aws-s3", {
          request: request("orders-backup-storage", {
            summary: [{ label: "Bucket", value: "orders-backups-eu-west-1" }],
            resources: [
              resource("S3Bucket", "orders-backups-eu-west-1"),
              resource("Grant", "orders-backup-storage-read"),
            ],
          }),
          condition: {
            status: "False",
            reason: "GrantRejected",
            message: "Grant orders-backup-storage-read has Ready=False",
          },
        }),
        section("encryption-key", "Encryption key", 3, "aws-kms-key", {
          request: request("orders-encryption-key", {
            summary: [
              { label: "Key", value: "Pending deletion", severity: "Error" },
            ],
            resources: [resource("KMSKey", "orders-encryption-key")],
          }),
          condition: {
            status: "False",
            reason: "KeyPendingDeletion",
            message: "The key is scheduled for deletion",
          },
        }),
        section("access", "Access", 4, "gateway-access"),
      ]),
    ],
    hrefOf: (id) => overviewHref(id as CardId),
  },
}`,...E.parameters?.docs?.source}}},D.parameters={...D.parameters,docs:{...D.parameters?.docs,source:{originalSource:`{
  name: "Long summary label",
  args: {
    cards: [
      ...allUsedAndReady,
      ...sectionCards([
        section("cloud-identity", "Cloud identity", 1, "oidc-identity", {
          request: request("orders-cloud-identity", {
            summary: [
              {
                label: "Issuer",
                value: "https://login.example.com/realms/camunda",
              },
            ],
            resources: [],
          }),
          condition: healthy("Ready"),
        }),
        section(
          "secondary-storage",
          "Secondary storage",
          5,
          "existing-search",
          {
            request: request("orders-secondary-storage", {
              summary: [
                {
                  label: "SearchConfig",
                  value: "orders-storage, Ready",
                },
              ],
              resources: [],
            }),
            condition: healthy("Ready"),
          },
        ),
      ]),
    ],
    hrefOf: (id) => overviewHref(id as CardId),
  },
  play: async ({ canvasElement }) => {
    for (const cell of canvasElement.querySelectorAll(
      "article dt, article dd",
    )) {
      await expect(
        cell.scrollWidth,
        \`"\${cell.textContent}" is wider than its column\`,
      ).toBeLessThanOrEqual(cell.clientWidth);
    }
  },
}`,...D.parameters?.docs?.source}}},O.parameters={...O.parameters,docs:{...O.parameters?.docs,source:{originalSource:`{
  name: "Degraded brokers",
  args: {
    cards: componentCards({
      spec: {} as CamundaClusterSpec,
      pods: [
        pod("orders-zeebe-0", "zeebe"),
        pod("orders-zeebe-1", "zeebe"),
        pod("orders-zeebe-2", "zeebe", false),
        pod("orders-gateway-7c9f-a", "gateway"),
      ],
      conditions: [
        {
          type: "ZeebeReady",
          status: "False",
          reason: "Degraded",
          message: "2 of 3 pods are ready",
        },
        healthy("GatewayReady"),
      ],
      usage: [usage("orders-gateway-7c9f-a", 0.35, 1.1 * 1024 ** 3)],
      partitions: [
        {
          partition: 1,
          leader: "orders-zeebe-0",
          followers: ["orders-zeebe-1"],
          health: "unknown",
        },
        {
          partition: 2,
          leader: "orders-zeebe-1",
          followers: ["orders-zeebe-0"],
          health: "unknown",
        },
        { partition: 3, followers: ["orders-zeebe-0"], health: "unknown" },
      ],
    }),
  },
}`,...O.parameters?.docs?.source}}},k.parameters={...k.parameters,docs:{...k.parameters?.docs,source:{originalSource:`{
  name: "Embedded apps, Connectors and Optimize not used",
  args: {
    cards: componentCards({
      spec: {} as CamundaClusterSpec,
      pods: [
        pod("orders-zeebe-0", "zeebe"),
        pod("orders-gateway-7c9f-a", "gateway"),
      ],
      conditions: [
        healthy("ZeebeReady"),
        healthy("GatewayReady"),
        { type: "OperateReady", status: "True", reason: "Disabled" },
      ],
      usage: [usage("orders-gateway-7c9f-a", 0.2, 0.5 * 1024 ** 3)],
      partitions: [
        {
          partition: 1,
          leader: "orders-zeebe-0",
          followers: [],
          health: "unknown",
        },
      ],
    }),
  },
}`,...k.parameters?.docs?.source}}},A.parameters={...A.parameters,docs:{...A.parameters?.docs,source:{originalSource:`{
  name: "Usage not available",
  args: {
    cards: componentCards({
      spec: standalone,
      pods: allPods,
      conditions: [healthy("ZeebeReady"), healthy("GatewayReady")],
      optimize,
      usage: "unavailable",
      partitions: "unavailable",
    }),
  },
}`,...A.parameters?.docs?.source}}}})))()}M();export{w as AllUsedAndReady,O as DegradedBrokers,k as EmbeddedAppsConnectorsAndOptimizeNotUsed,D as LongSummaryLabel,E as SectionCards,A as UsageNotAvailable,j as __namedExportsOrder,S as default};