import{n as e}from"./rolldown-runtime-BFuRBzZv.js";import{n as t,t as o}from"./runtime-JFDTvmPg.js";import{t as r}from"./react-CZ2p1054.js";import{t as i}from"./jsx-runtime-CGaD2xCj.js";import{a,c,x}from"./labels-BCdMnIH1.js";import{n,t as l}from"./rollout-tab-CM9lo0bJ.js";function u(e){return{apiVersion:`core.camunda.io/v1`,kind:`CamundaRelease`,metadata:{name:`camunda-${e.replaceAll(`.`,`-`)}`,resourceVersion:`7`},spec:{version:e}}}function d(e,t,o){return{apiVersion:`fleet.camunda.io/v1alpha1`,kind:`Environment`,metadata:{name:e,resourceVersion:`12`},spec:{displayName:t,presets:{camundaCluster:[`medium`]},releases:{allowed:o,default:`camunda-8-9-0`}}}}function f(e,t){return{apiVersion:`v1`,kind:`Namespace`,metadata:{name:e,labels:{[c]:t}}}}function p(e,t,{version:o,releaseRef:r=`camunda-8-9-0`,managed:i=!0,suspend:a,conditions:c}={}){return{apiVersion:`core.camunda.io/v1`,kind:`CamundaCluster`,metadata:{namespace:e,name:t,resourceVersion:`30`,...i&&{labels:{"fleet.camunda.io/claim":t}}},spec:{presetRef:`medium`,releaseRef:r,zeebe:{replicas:3},...a&&{suspend:a}},status:{...o&&{management:{version:o}},...c&&{conditions:c}}}}function m(e,t,o={}){return{apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaClusterClaim`,metadata:{namespace:e,name:t,resourceVersion:`4`},spec:{presetRef:`medium`,releaseRef:`camunda-8-9-0`,...o}}}function h(e={}){return{releases:[u(`8.9.0`),_,u(`8.8.0`),u(`8.11.0`)],environments:[d(`production`,`Production`,[`camunda-8-9-0`,`camunda-8-9-1`]),d(`staging`,`Staging`,[`camunda-8-9-0`])],namespaces:[f(`team-orders`,`production`),f(`team-pay`,`production`),f(`team-stage`,`staging`),f(`team-legacy`,`production`)],clusters:[p(`team-orders`,`orders`,{version:`8.9.0`}),p(`team-stage`,`stage`,{version:`8.9.0`}),p(`team-pay`,`payments`,{version:`8.9.4`}),p(`team-pay`,`ledger`,{version:`8.7.2`,conditions:[{type:`Ready`,status:`False`,reason:`VersionSkipRefused`,message:g}]}),p(`team-pay`,`billing`,{version:`8.9.0`}),p(`team-legacy`,`legacy`,{version:`8.9.0`,managed:!1}),p(`team-pay`,`paused`,{suspend:!0}),p(`team-pay`,`fresh`),p(`team-pay`,`current`,{version:`8.9.1`,releaseRef:`camunda-8-9-1`}),p(`team-pay`,`orphan`,{version:`8.9.0`})],claims:[m(`team-orders`,`orders`,{plugins:[{section:`secondary-storage`,registration:`search-server`}],attachments:{optimize:{}}}),m(`team-stage`,`stage`),m(`team-pay`,`payments`,{allowVersionDowngrade:`8.9.0`}),m(`team-pay`,`ledger`),m(`team-pay`,`billing`),m(`team-pay`,`paused`),m(`team-pay`,`fresh`),m(`team-pay`,`current`,{releaseRef:`camunda-8-9-1`})],databaseServers:[],searchServers:[],clusterPresets:[{apiVersion:`core.camunda.io/v1`,kind:`CamundaClusterPreset`,metadata:{name:`medium`},spec:{cluster:{}}}],sections:[{apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginSection`,metadata:{name:`secondary-storage`},spec:{label:`Secondary storage`,appliesTo:[`CamundaClusterClaim`],selection:`One`}}],registrations:[{apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginRegistration`,metadata:{name:`search-server`},spec:{label:`New search server`,section:`secondary-storage`,mode:`Default`,deletionPolicies:[`Delete`,`Orphan`],parameters:{type:`object`,properties:{releaseRef:{type:`string`}}}}}],requests:[],searchBackups:[{apiVersion:`core.camunda.io/v1`,kind:`LogicalBackupSearch`,metadata:{namespace:`team-pay`,name:`billing-nightly`},spec:{clusterRef:{name:`billing`}},status:{phase:`Pending`}}],rdbmsBackups:[],...e}}var g,_;function v(){return(v=e((()=>{x(),g=`The cluster runs 8.7.2. Move it to an 8.8 release before 8.9.1.`,_=u(`8.9.1`)})))()}function y(){let e=h();return{...e,clusters:e.clusters.map(e=>e.metadata?.name===`fresh`?p(`team-pay`,`fresh`,{version:`8.9.0`}):e)}}var b,s,S,C,w,T,E,D,O,k,A,j,M,N,P,F,I,L,R,z,B;function V(){return(V=e((()=>{o(),b=i(),s=r(),v(),n(),t(),{expect:S,fn:C,userEvent:w,waitFor:T,within:E}=__STORYBOOK_MODULE_TEST__,D=e=>({ref:{apiVersion:e.apiVersion,kind:e.kind,namespace:e.metadata.namespace,name:e.metadata.name},diff:[{op:`removed`,text:`  releaseRef: camunda-8-9-0`},{op:`added`,text:`  releaseRef: camunda-8-9-1`}]}),O={title:`setup/releases/RolloutTab`,component:l,args:{release:_,data:h(),mode:`direct`,actions:{previewMove:C(async e=>({objects:e.apply.map(D),errors:[]})),applyMove:C(async()=>({ok:!0,mode:`direct`}))},onFailed:C()},render:function(e){let[t,o]=(0,s.useState)();return(0,b.jsx)(l,{...e,failed:t,onFailed:t=>{e.onFailed(t),o(t)}})}},k={name:`Every eligibility`},A={name:`Bulk review with impacts`,args:{data:y()},play:async({canvasElement:e})=>{let t=E(e);await w.click(t.getByRole(`button`,{name:`Select all that can move`})),await w.click(t.getByRole(`button`,{name:`Move selected`})),await S(await t.findByText(/team-pay\/fresh: The brokers restart/)).toBeVisible()}},j=[[`team-orders`,`orders`],[`team-pay`,`fresh`]].map(([e,t])=>({apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaClusterClaim`,namespace:e,name:t})),M={name:`A move that takes over a field`,args:{data:{...y(),searchBackups:[]},actions:{previewMove:C(async e=>({objects:e.apply.map(D),errors:e.takeOver?[]:j.map(e=>({code:`Conflict`,message:`conflict with "kubectl-client-side-apply"`,path:`spec.releaseRef`,manager:`kubectl-client-side-apply`,ref:e})),...!e.takeOver&&{ownership:j.map(e=>({ref:e,changed:[{path:`spec.releaseRef`,steps:[{field:`spec`},{field:`releaseRef`}],managers:[{name:`kubectl-client-side-apply`,operation:`Update`,kind:`other`,known:!0}]}],cleared:[]}))}})),applyMove:C(async()=>({ok:!0,mode:`direct`}))}},play:async({canvasElement:e})=>{let t=E(e);await w.click(t.getByRole(`button`,{name:`Select all that can move`})),await w.click(t.getByRole(`button`,{name:`Move selected`}));let o=await t.findByRole(`group`,{name:`Fields that another tool set`});await S(E(o).getByRole(`list`,{name:`CamundaClusterClaim fresh in team-pay`})).toBeVisible();let r=t.getByRole(`region`,{name:`Review the move`});await S(E(r).getByRole(`button`,{name:`Move`})).toBeDisabled()}},N={name:`Downgrade confirm`,play:async({canvasElement:e})=>{let t=E(e),o=t.getByRole(`link`,{name:`payments`}).closest(`tr`);await w.click(E(o).getByRole(`button`,{name:`Confirm downgrade`})),await S(await t.findByRole(`button`,{name:`Confirm downgrade`})).toBeVisible()}},P={name:`Partial write`,args:{data:y(),actions:{previewMove:C(async e=>({objects:e.apply.map(D),errors:[]})),applyMove:C(async()=>({ok:!1,errors:[{code:`Stale`,message:`The CamundaClusterClaim fresh changed since you opened it.`,ref:{apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaClusterClaim`,namespace:`team-pay`,name:`fresh`}}]}))}},play:async({canvasElement:e})=>{let t=E(e);await w.click(t.getByRole(`button`,{name:`Select all that can move`})),await w.click(t.getByRole(`button`,{name:`Move selected`}));let o=await t.findByRole(`button`,{name:`Move`});await T(()=>S(o).toBeEnabled()),await w.click(o),await S(await t.findByText(`team-pay/fresh: The CamundaClusterClaim fresh changed since you opened it.`)).toBeVisible()}},F={name:`Move that did not finish`,args:P.args,play:async e=>{await P.play(e);let t=E(e.canvasElement);await w.click(t.getByRole(`button`,{name:`Back`})),await S(t.getByRole(`alert`,{name:`The move did not finish`})).toBeVisible()}},I={name:`Refused on this release`,args:{data:{...h(),clusters:h().clusters.map(e=>e.metadata?.name===`payments`?p(`team-pay`,`payments`,{version:`8.9.4`,releaseRef:`camunda-8-9-1`,conditions:[{type:`Ready`,status:`False`,reason:`VersionDowngradeRefused`,message:`the effective version 8.9.1 is below the running version 8.9.4`}]}):e),claims:h().claims.map(e=>e.metadata.name===`payments`?m(`team-pay`,`payments`,{releaseRef:`camunda-8-9-1`}):e)}}},L={name:`A list that cannot be read`,args:{data:{...h(),errors:[{kind:`LogicalBackupRDBMS`,message:`logicalbackuprdbms.core.camunda.io is forbidden: User "fleet-manager" cannot list resource "logicalbackuprdbms"`}]}}},R={name:`Without settings`,args:{mode:void 0}},z={name:`Move review below the search floor`,args:{release:{..._,spec:{version:`8.10.1`,searchServer:{versions:[{engine:`elasticsearch`,version:`9.2.4`}]}}},data:h({requests:[{apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginRequest`,metadata:{namespace:`team-orders`,name:`orders-search`,labels:{[a]:`orders`}},spec:{},status:{resources:[{kind:`SearchServer`,name:`orders-search`}]}}],searchServers:[{apiVersion:`core.camunda.io/v1`,kind:`SearchServer`,metadata:{namespace:`team-orders`,name:`orders-search`},spec:{class:`eck`,engine:`elasticsearch`,releaseRef:`camunda-8-9-0`}}]})},play:async({canvasElement:e})=>{let t=E(e),o=t.getByRole(`link`,{name:`orders`}).closest(`tr`);await w.click(E(o).getByRole(`button`,{name:`Move`}));let r=await t.findByRole(`region`,{name:`Review the move`});await S(await E(r).findByText(/The search server orders-search takes version 9\.2\.4 of the release\. Camunda 8\.10 needs Elasticsearch 8\.19 or later, or 9\.4 or later\./)).toBeVisible()}},B=[`EveryEligibility`,`BulkReviewWithImpacts`,`MoveThatTakesOverAField`,`DowngradeConfirm`,`PartialWrite`,`MoveThatDidNotFinish`,`RefusedOnThisRelease`,`ListThatCannotBeRead`,`WithoutSettings`,`MoveReviewBelowTheSearchFloor`],k.parameters={...k.parameters,docs:{...k.parameters?.docs,source:{originalSource:`{ name: "Every eligibility" }`,...k.parameters?.docs?.source}}},A.parameters={...A.parameters,docs:{...A.parameters?.docs,source:{originalSource:`{
  name: "Bulk review with impacts",
  args: { data: twoCanMove() },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(
      canvas.getByRole("button", { name: "Select all that can move" }),
    );
    await userEvent.click(
      canvas.getByRole("button", { name: "Move selected" }),
    );
    await expect(
      await canvas.findByText(/team-pay\\/fresh: The brokers restart/),
    ).toBeVisible();
  },
}`,...A.parameters?.docs?.source}}},M.parameters={...M.parameters,docs:{...M.parameters?.docs,source:{originalSource:`{
  name: "A move that takes over a field",
  args: {
    data: { ...twoCanMove(), searchBackups: [] },
    actions: {
      previewMove: fn(async (c: Change) => ({
        objects: c.apply.map(changed),
        errors: c.takeOver
          ? []
          : byKubectl.map((ref) => ({
              code: "Conflict" as const,
              message: 'conflict with "kubectl-client-side-apply"',
              path: "spec.releaseRef",
              manager: "kubectl-client-side-apply",
              ref,
            })),
        ...(!c.takeOver && {
          ownership: byKubectl.map((ref) => ({
            ref,
            changed: [
              {
                path: "spec.releaseRef",
                steps: [{ field: "spec" }, { field: "releaseRef" }],
                managers: [
                  {
                    name: "kubectl-client-side-apply",
                    operation: "Update",
                    kind: "other" as const,
                    known: true,
                  },
                ],
              },
            ],
            cleared: [],
          })),
        }),
      })),
      applyMove: fn(async () => ({
        ok: true as const,
        mode: "direct" as const,
      })),
    },
  },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(
      canvas.getByRole("button", { name: "Select all that can move" }),
    );
    await userEvent.click(
      canvas.getByRole("button", { name: "Move selected" }),
    );
    const group = await canvas.findByRole("group", {
      name: "Fields that another tool set",
    });
    await expect(
      within(group).getByRole("list", {
        name: "CamundaClusterClaim fresh in team-pay",
      }),
    ).toBeVisible();
    const review = canvas.getByRole("region", { name: "Review the move" });
    await expect(
      within(review).getByRole("button", { name: "Move" }),
    ).toBeDisabled();
  },
}`,...M.parameters?.docs?.source}}},N.parameters={...N.parameters,docs:{...N.parameters?.docs,source:{originalSource:`{
  name: "Downgrade confirm",
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    const row = canvas.getByRole("link", { name: "payments" }).closest("tr")!;
    await userEvent.click(
      within(row).getByRole("button", { name: "Confirm downgrade" }),
    );
    await expect(
      await canvas.findByRole("button", { name: "Confirm downgrade" }),
    ).toBeVisible();
  },
}`,...N.parameters?.docs?.source}}},P.parameters={...P.parameters,docs:{...P.parameters?.docs,source:{originalSource:`{
  name: "Partial write",
  args: {
    data: twoCanMove(),
    actions: {
      previewMove: fn(async (c: Change) => ({
        objects: c.apply.map(changed),
        errors: [],
      })),
      applyMove: fn(async () => ({
        ok: false as const,
        errors: [
          {
            code: "Stale" as const,
            message:
              "The CamundaClusterClaim fresh changed since you opened it.",
            ref: {
              apiVersion: "fleet.camunda.io/v1alpha1",
              kind: "CamundaClusterClaim",
              namespace: "team-pay",
              name: "fresh",
            },
          },
        ],
      })),
    },
  },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(
      canvas.getByRole("button", { name: "Select all that can move" }),
    );
    await userEvent.click(
      canvas.getByRole("button", { name: "Move selected" }),
    );
    const confirm = await canvas.findByRole("button", { name: "Move" });
    await waitFor(() => expect(confirm).toBeEnabled());
    await userEvent.click(confirm);
    await expect(
      await canvas.findByText(
        "team-pay/fresh: The CamundaClusterClaim fresh changed since you opened it.",
      ),
    ).toBeVisible();
  },
}`,...P.parameters?.docs?.source}}},F.parameters={...F.parameters,docs:{...F.parameters?.docs,source:{originalSource:`{
  name: "Move that did not finish",
  args: PartialWrite.args,
  play: async (context) => {
    await PartialWrite.play!(context);
    const canvas = within(context.canvasElement);
    await userEvent.click(canvas.getByRole("button", { name: "Back" }));
    await expect(
      canvas.getByRole("alert", { name: "The move did not finish" }),
    ).toBeVisible();
  },
}`,...F.parameters?.docs?.source}}},I.parameters={...I.parameters,docs:{...I.parameters?.docs,source:{originalSource:`{
  name: "Refused on this release",
  args: {
    data: {
      ...rolloutData(),
      clusters: rolloutData().clusters.map((c) =>
        c.metadata?.name === "payments"
          ? cluster("team-pay", "payments", {
              version: "8.9.4",
              releaseRef: "camunda-8-9-1",
              conditions: [
                {
                  type: "Ready",
                  status: "False",
                  reason: "VersionDowngradeRefused",
                  message:
                    "the effective version 8.9.1 is below the running version 8.9.4",
                },
              ],
            })
          : c,
      ),
      claims: rolloutData().claims.map((c) =>
        c.metadata.name === "payments"
          ? clusterClaim("team-pay", "payments", {
              releaseRef: "camunda-8-9-1",
            })
          : c,
      ),
    },
  },
}`,...I.parameters?.docs?.source}}},L.parameters={...L.parameters,docs:{...L.parameters?.docs,source:{originalSource:`{
  name: "A list that cannot be read",
  args: {
    data: {
      ...rolloutData(),
      errors: [
        {
          kind: "LogicalBackupRDBMS",
          message:
            'logicalbackuprdbms.core.camunda.io is forbidden: User "fleet-manager" cannot list resource "logicalbackuprdbms"',
        },
      ],
    },
  },
}`,...L.parameters?.docs?.source}}},R.parameters={...R.parameters,docs:{...R.parameters?.docs,source:{originalSource:`{
  name: "Without settings",
  args: { mode: undefined },
}`,...R.parameters?.docs?.source}}},z.parameters={...z.parameters,docs:{...z.parameters?.docs,source:{originalSource:`{
  name: "Move review below the search floor",
  args: {
    release: releaseWithSearch("8.10.1", "9.2.4"),
    data: rolloutData(ordersSearchServer()),
  },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    const row = canvas.getByRole("link", { name: "orders" }).closest("tr")!;
    await userEvent.click(within(row).getByRole("button", { name: "Move" }));
    const review = await canvas.findByRole("region", {
      name: "Review the move",
    });
    await expect(
      await within(review).findByText(
        /The search server orders-search takes version 9\\.2\\.4 of the release\\. Camunda 8\\.10 needs Elasticsearch 8\\.19 or later, or 9\\.4 or later\\./,
      ),
    ).toBeVisible();
  },
}`,...z.parameters?.docs?.source}}}})))()}V();export{A as BulkReviewWithImpacts,N as DowngradeConfirm,k as EveryEligibility,L as ListThatCannotBeRead,z as MoveReviewBelowTheSearchFloor,F as MoveThatDidNotFinish,M as MoveThatTakesOverAField,P as PartialWrite,I as RefusedOnThisRelease,R as WithoutSettings,B as __namedExportsOrder,O as default};