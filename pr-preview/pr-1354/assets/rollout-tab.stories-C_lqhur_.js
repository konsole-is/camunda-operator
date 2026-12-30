import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-OXVNg_XM.js";import{t as r}from"./react-DZrhAQ_7.js";import{t as i}from"./jsx-runtime-CndCZlyt.js";import{a,c as o,x as s}from"./labels-B2zybmgY.js";import{n as c,t as l}from"./rollout-tab-CdXZwaeX.js";function u(e){return{apiVersion:`core.camunda.io/v1`,kind:`CamundaRelease`,metadata:{name:`camunda-${e.replaceAll(`.`,`-`)}`,resourceVersion:`7`},spec:{version:e}}}function d(e,t,n){return{apiVersion:`fleet.camunda.io/v1alpha1`,kind:`Environment`,metadata:{name:e,resourceVersion:`12`},spec:{displayName:t,presets:{camundaCluster:[`medium`]},releases:{allowed:n,default:`camunda-8-9-0`}}}}function f(e,t){return{apiVersion:`v1`,kind:`Namespace`,metadata:{name:e,labels:{[o]:t}}}}function p(e,t,{version:n,releaseRef:r=`camunda-8-9-0`,managed:i=!0,suspend:a,conditions:o}={}){return{apiVersion:`core.camunda.io/v1`,kind:`CamundaCluster`,metadata:{namespace:e,name:t,resourceVersion:`30`,...i&&{labels:{"fleet.camunda.io/claim":t}}},spec:{presetRef:`medium`,releaseRef:r,zeebe:{replicas:3},...a&&{suspend:a}},status:{...n&&{management:{version:n}},...o&&{conditions:o}}}}function m(e,t,n={}){return{apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaClusterClaim`,metadata:{namespace:e,name:t,resourceVersion:`4`},spec:{presetRef:`medium`,releaseRef:`camunda-8-9-0`,...n}}}function h(e={}){return{releases:[u(`8.9.0`),y,u(`8.8.0`),u(`8.11.0`)],environments:[d(`production`,`Production`,[`camunda-8-9-0`,`camunda-8-9-1`]),d(`staging`,`Staging`,[`camunda-8-9-0`])],namespaces:[f(`team-orders`,`production`),f(`team-pay`,`production`),f(`team-stage`,`staging`),f(`team-legacy`,`production`)],clusters:[p(`team-orders`,`orders`,{version:`8.9.0`}),p(`team-stage`,`stage`,{version:`8.9.0`}),p(`team-pay`,`payments`,{version:`8.9.4`}),p(`team-pay`,`ledger`,{version:`8.7.2`,conditions:[{type:`Ready`,status:`False`,reason:`VersionSkipRefused`,message:v}]}),p(`team-pay`,`billing`,{version:`8.9.0`}),p(`team-legacy`,`legacy`,{version:`8.9.0`,managed:!1}),p(`team-pay`,`paused`,{suspend:!0}),p(`team-pay`,`fresh`),p(`team-pay`,`current`,{version:`8.9.1`,releaseRef:`camunda-8-9-1`}),p(`team-pay`,`orphan`,{version:`8.9.0`})],claims:[m(`team-orders`,`orders`,{plugins:[{section:`secondary-storage`,registration:`search-server`}],attachments:{optimize:{}}}),m(`team-stage`,`stage`),m(`team-pay`,`payments`,{allowVersionDowngrade:`8.9.0`}),m(`team-pay`,`ledger`),m(`team-pay`,`billing`),m(`team-pay`,`paused`),m(`team-pay`,`fresh`),m(`team-pay`,`current`,{releaseRef:`camunda-8-9-1`})],databaseServers:[],searchServers:[],clusterPresets:[{apiVersion:`core.camunda.io/v1`,kind:`CamundaClusterPreset`,metadata:{name:`medium`},spec:{cluster:{}}}],sections:[{apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginSection`,metadata:{name:`secondary-storage`},spec:{label:`Secondary storage`,appliesTo:[`CamundaClusterClaim`],selection:`One`}}],registrations:[{apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginRegistration`,metadata:{name:`search-server`},spec:{label:`New search server`,section:`secondary-storage`,mode:`Default`,deletionPolicies:[`Delete`,`Orphan`],parameters:{type:`object`,properties:{releaseRef:{type:`string`}}}}}],requests:[],searchBackups:[{apiVersion:`core.camunda.io/v1`,kind:`LogicalBackupSearch`,metadata:{namespace:`team-pay`,name:`billing-nightly`},spec:{clusterRef:{name:`billing`}},status:{phase:`Pending`}}],rdbmsBackups:[],...e}}function g(e){return{requests:[{apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginRequest`,metadata:{namespace:`team-orders`,name:`orders-search`,labels:{[a]:`orders`}},spec:{},status:{resources:[{kind:`SearchServer`,name:`orders-search`}]}}],searchServers:[{apiVersion:`core.camunda.io/v1`,kind:`SearchServer`,metadata:{namespace:`team-orders`,name:`orders-search`},spec:{class:`eck`,engine:`elasticsearch`,releaseRef:`camunda-8-9-0`,...e&&{version:e}}}]}}function _(e,t){return{...y,spec:{version:e,...t&&{searchServer:{versions:[{engine:`elasticsearch`,version:t}]}}}}}var v,y;function b(){return(b=e((()=>{s(),v=`The cluster runs 8.7.2. Move it to an 8.8 release before 8.9.1.`,y=u(`8.9.1`)})))()}function x(){let e=h();return{...e,clusters:e.clusters.map(e=>e.metadata?.name===`fresh`?p(`team-pay`,`fresh`,{version:`8.9.0`}):e)}}var S,C,w,T,E,D,O,k,A,j,M,N,P,F,I,L,R,z,B,V,H;function U(){return(U=e((()=>{n(),S=i(),C=r(),b(),c(),t(),{expect:w,fn:T,userEvent:E,waitFor:D,within:O}=__STORYBOOK_MODULE_TEST__,k=e=>({ref:{apiVersion:e.apiVersion,kind:e.kind,namespace:e.metadata.namespace,name:e.metadata.name},diff:[{op:`removed`,text:`  releaseRef: camunda-8-9-0`},{op:`added`,text:`  releaseRef: camunda-8-9-1`}]}),A={title:`setup/releases/RolloutTab`,component:l,args:{release:y,data:h(),mode:`direct`,actions:{previewMove:T(async e=>({objects:e.apply.map(k),errors:[]})),applyMove:T(async()=>({ok:!0,mode:`direct`}))},onFailed:T()},render:function(e){let[t,n]=(0,C.useState)();return(0,S.jsx)(l,{...e,failed:t,onFailed:t=>{e.onFailed(t),n(t)}})}},j={name:`Every eligibility`},M={name:`Bulk review with impacts`,args:{data:x()},play:async({canvasElement:e})=>{let t=O(e);await E.click(t.getByRole(`button`,{name:`Select all that can move`})),await E.click(t.getByRole(`button`,{name:`Move selected`})),await w(await t.findByText(/team-pay\/fresh: The brokers restart/)).toBeVisible()}},N=[[`team-orders`,`orders`],[`team-pay`,`fresh`]].map(([e,t])=>({apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaClusterClaim`,namespace:e,name:t})),P={name:`A move that takes over a field`,args:{data:{...x(),searchBackups:[]},actions:{previewMove:T(async e=>({objects:e.apply.map(k),errors:e.takeOver?[]:N.map(e=>({code:`Conflict`,message:`conflict with "kubectl-client-side-apply"`,path:`spec.releaseRef`,manager:`kubectl-client-side-apply`,ref:e})),...!e.takeOver&&{ownership:N.map(e=>({ref:e,changed:[{path:`spec.releaseRef`,steps:[{field:`spec`},{field:`releaseRef`}],managers:[{name:`kubectl-client-side-apply`,operation:`Update`,kind:`other`,known:!0}]}],cleared:[]}))}})),applyMove:T(async()=>({ok:!0,mode:`direct`}))}},play:async({canvasElement:e})=>{let t=O(e);await E.click(t.getByRole(`button`,{name:`Select all that can move`})),await E.click(t.getByRole(`button`,{name:`Move selected`}));let n=await t.findByRole(`group`,{name:`Fields that another tool set`});await w(O(n).getByRole(`list`,{name:`CamundaClusterClaim fresh in team-pay`})).toBeVisible();let r=t.getByRole(`region`,{name:`Review the move`});await w(O(r).getByRole(`button`,{name:`Move`})).toBeDisabled()}},F={name:`Downgrade confirm`,play:async({canvasElement:e})=>{let t=O(e),n=t.getByRole(`link`,{name:`payments`}).closest(`tr`);await E.click(O(n).getByRole(`button`,{name:`Confirm downgrade`})),await w(await t.findByRole(`button`,{name:`Confirm downgrade`})).toBeVisible()}},I={name:`Partial write`,args:{data:x(),actions:{previewMove:T(async e=>({objects:e.apply.map(k),errors:[]})),applyMove:T(async()=>({ok:!1,errors:[{code:`Stale`,message:`The CamundaClusterClaim fresh changed since you opened it.`,ref:{apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaClusterClaim`,namespace:`team-pay`,name:`fresh`}}]}))}},play:async({canvasElement:e})=>{let t=O(e);await E.click(t.getByRole(`button`,{name:`Select all that can move`})),await E.click(t.getByRole(`button`,{name:`Move selected`}));let n=await t.findByRole(`button`,{name:`Move`});await D(()=>w(n).toBeEnabled()),await E.click(n),await w(await t.findByText(`team-pay/fresh: The CamundaClusterClaim fresh changed since you opened it.`)).toBeVisible()}},L={name:`Move that did not finish`,args:I.args,play:async e=>{await I.play(e);let t=O(e.canvasElement);await E.click(t.getByRole(`button`,{name:`Back`})),await w(t.getByRole(`alert`,{name:`The move did not finish`})).toBeVisible()}},R={name:`Refused on this release`,args:{data:{...h(),clusters:h().clusters.map(e=>e.metadata?.name===`payments`?p(`team-pay`,`payments`,{version:`8.9.4`,releaseRef:`camunda-8-9-1`,conditions:[{type:`Ready`,status:`False`,reason:`VersionDowngradeRefused`,message:`the effective version 8.9.1 is below the running version 8.9.4`}]}):e),claims:h().claims.map(e=>e.metadata.name===`payments`?m(`team-pay`,`payments`,{releaseRef:`camunda-8-9-1`}):e)}}},z={name:`A list that cannot be read`,args:{data:{...h(),errors:[{kind:`LogicalBackupRDBMS`,message:`logicalbackuprdbms.core.camunda.io is forbidden: User "fleet-manager" cannot list resource "logicalbackuprdbms"`}]}}},B={name:`Without settings`,args:{mode:void 0}},V={name:`Move review below the search floor`,args:{release:_(`8.10.1`,`9.2.4`),data:h(g())},play:async({canvasElement:e})=>{let t=O(e),n=t.getByRole(`link`,{name:`orders`}).closest(`tr`);await E.click(O(n).getByRole(`button`,{name:`Move`}));let r=await t.findByRole(`region`,{name:`Review the move`});await w(await O(r).findByText(/The search server orders-search takes version 9\.2\.4 of the release\. Camunda 8\.10 needs Elasticsearch 8\.19 or later, or 9\.4 or later\./)).toBeVisible()}},H=[`EveryEligibility`,`BulkReviewWithImpacts`,`MoveThatTakesOverAField`,`DowngradeConfirm`,`PartialWrite`,`MoveThatDidNotFinish`,`RefusedOnThisRelease`,`ListThatCannotBeRead`,`WithoutSettings`,`MoveReviewBelowTheSearchFloor`],j.parameters={...j.parameters,docs:{...j.parameters?.docs,source:{originalSource:`{ name: "Every eligibility" }`,...j.parameters?.docs?.source}}},M.parameters={...M.parameters,docs:{...M.parameters?.docs,source:{originalSource:`{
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
}`,...M.parameters?.docs?.source}}},P.parameters={...P.parameters,docs:{...P.parameters?.docs,source:{originalSource:`{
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
}`,...P.parameters?.docs?.source}}},F.parameters={...F.parameters,docs:{...F.parameters?.docs,source:{originalSource:`{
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
}`,...F.parameters?.docs?.source}}},I.parameters={...I.parameters,docs:{...I.parameters?.docs,source:{originalSource:`{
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
}`,...I.parameters?.docs?.source}}},L.parameters={...L.parameters,docs:{...L.parameters?.docs,source:{originalSource:`{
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
}`,...L.parameters?.docs?.source}}},R.parameters={...R.parameters,docs:{...R.parameters?.docs,source:{originalSource:`{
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
}`,...R.parameters?.docs?.source}}},z.parameters={...z.parameters,docs:{...z.parameters?.docs,source:{originalSource:`{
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
}`,...z.parameters?.docs?.source}}},B.parameters={...B.parameters,docs:{...B.parameters?.docs,source:{originalSource:`{
  name: "Without settings",
  args: { mode: undefined },
}`,...B.parameters?.docs?.source}}},V.parameters={...V.parameters,docs:{...V.parameters?.docs,source:{originalSource:`{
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
}`,...V.parameters?.docs?.source}}}})))()}U();export{M as BulkReviewWithImpacts,F as DowngradeConfirm,j as EveryEligibility,z as ListThatCannotBeRead,V as MoveReviewBelowTheSearchFloor,L as MoveThatDidNotFinish,P as MoveThatTakesOverAField,I as PartialWrite,R as RefusedOnThisRelease,B as WithoutSettings,H as __namedExportsOrder,A as default};