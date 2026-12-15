import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./react-DZrhAQ_7.js";import{t as i}from"./jsx-runtime-CndCZlyt.js";import{c as a,x as o}from"./labels-B2zybmgY.js";import{n as s,t as c}from"./rollout-tab-Cxm-I2l9.js";function l(e){return{apiVersion:`core.camunda.io/v1`,kind:`CamundaRelease`,metadata:{name:`camunda-${e.replaceAll(`.`,`-`)}`,resourceVersion:`7`},spec:{version:e}}}function u(e,t,n){return{apiVersion:`fleet.camunda.io/v1alpha1`,kind:`Environment`,metadata:{name:e,resourceVersion:`12`},spec:{displayName:t,presets:{camundaCluster:[`medium`]},releases:{allowed:n,default:`camunda-8-9-0`}}}}function d(e,t){return{apiVersion:`v1`,kind:`Namespace`,metadata:{name:e,labels:{[a]:t}}}}function f(e,t,{version:n,releaseRef:r=`camunda-8-9-0`,managed:i=!0,suspend:a,conditions:o}={}){return{apiVersion:`core.camunda.io/v1`,kind:`CamundaCluster`,metadata:{namespace:e,name:t,resourceVersion:`30`,...i&&{labels:{"fleet.camunda.io/claim":t}}},spec:{presetRef:`medium`,releaseRef:r,zeebe:{replicas:3},...a&&{suspend:a}},status:{...n&&{management:{version:n}},...o&&{conditions:o}}}}function p(e,t,n={}){return{apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaClusterClaim`,metadata:{namespace:e,name:t,resourceVersion:`4`},spec:{presetRef:`medium`,releaseRef:`camunda-8-9-0`,...n}}}function m(e={}){return{releases:[l(`8.9.0`),g,l(`8.8.0`),l(`8.11.0`)],environments:[u(`production`,`Production`,[`camunda-8-9-0`,`camunda-8-9-1`]),u(`staging`,`Staging`,[`camunda-8-9-0`])],namespaces:[d(`team-orders`,`production`),d(`team-pay`,`production`),d(`team-stage`,`staging`),d(`team-legacy`,`production`)],clusters:[f(`team-orders`,`orders`,{version:`8.9.0`}),f(`team-stage`,`stage`,{version:`8.9.0`}),f(`team-pay`,`payments`,{version:`8.9.4`}),f(`team-pay`,`ledger`,{version:`8.7.2`,conditions:[{type:`Ready`,status:`False`,reason:`VersionSkipRefused`,message:h}]}),f(`team-pay`,`billing`,{version:`8.9.0`}),f(`team-legacy`,`legacy`,{version:`8.9.0`,managed:!1}),f(`team-pay`,`paused`,{suspend:!0}),f(`team-pay`,`fresh`),f(`team-pay`,`current`,{version:`8.9.1`,releaseRef:`camunda-8-9-1`}),f(`team-pay`,`orphan`,{version:`8.9.0`})],claims:[p(`team-orders`,`orders`,{plugins:[{section:`secondary-storage`,registration:`search-server`}],attachments:{optimize:{}}}),p(`team-stage`,`stage`),p(`team-pay`,`payments`,{allowVersionDowngrade:`8.9.0`}),p(`team-pay`,`ledger`),p(`team-pay`,`billing`),p(`team-pay`,`paused`),p(`team-pay`,`fresh`),p(`team-pay`,`current`,{releaseRef:`camunda-8-9-1`})],databaseServers:[],clusterPresets:[{apiVersion:`core.camunda.io/v1`,kind:`CamundaClusterPreset`,metadata:{name:`medium`},spec:{cluster:{}}}],sections:[{apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginSection`,metadata:{name:`secondary-storage`},spec:{label:`Secondary storage`,appliesTo:[`CamundaClusterClaim`],selection:`One`}}],registrations:[{apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginRegistration`,metadata:{name:`search-server`},spec:{label:`New search server`,section:`secondary-storage`,mode:`Default`,deletionPolicies:[`Delete`,`Orphan`],parameters:{type:`object`,properties:{releaseRef:{type:`string`}}}}}],requests:[],elasticsearchBackups:[{apiVersion:`core.camunda.io/v1`,kind:`LogicalBackupElasticsearch`,metadata:{namespace:`team-pay`,name:`billing-nightly`},spec:{clusterRef:{name:`billing`}},status:{phase:`Pending`}}],rdbmsBackups:[],...e}}var h,g;function _(){return(_=e((()=>{o(),h=`The cluster runs 8.7.2. Move it to an 8.8 release before 8.9.1.`,g=l(`8.9.1`)})))()}function v(){let e=m();return{...e,clusters:e.clusters.map(e=>e.metadata?.name===`fresh`?f(`team-pay`,`fresh`,{version:`8.9.0`}):e)}}var y,b,x,S,C,w,T,E,D,O,k,A,j,M,N,P,F,I,L,R;function z(){return(z=e((()=>{n(),y=i(),b=r(),_(),s(),t(),{expect:x,fn:S,userEvent:C,waitFor:w,within:T}=__STORYBOOK_MODULE_TEST__,E=e=>({ref:{apiVersion:e.apiVersion,kind:e.kind,namespace:e.metadata.namespace,name:e.metadata.name},diff:[{op:`removed`,text:`  releaseRef: camunda-8-9-0`},{op:`added`,text:`  releaseRef: camunda-8-9-1`}]}),D={title:`setup/releases/RolloutTab`,component:c,args:{release:g,data:m(),mode:`direct`,actions:{previewMove:S(async e=>({objects:e.apply.map(E),errors:[]})),applyMove:S(async()=>({ok:!0,mode:`direct`}))},onFailed:S()},render:function(e){let[t,n]=(0,b.useState)();return(0,y.jsx)(c,{...e,failed:t,onFailed:t=>{e.onFailed(t),n(t)}})}},O={name:`Every eligibility`},k={name:`Bulk review with impacts`,args:{data:v()},play:async({canvasElement:e})=>{let t=T(e);await C.click(t.getByRole(`button`,{name:`Select all that can move`})),await C.click(t.getByRole(`button`,{name:`Move selected`})),await x(await t.findByText(/team-pay\/fresh: The brokers restart/)).toBeVisible()}},A=[[`team-orders`,`orders`],[`team-pay`,`fresh`]].map(([e,t])=>({apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaClusterClaim`,namespace:e,name:t})),j={name:`A move that takes over a field`,args:{data:{...v(),elasticsearchBackups:[]},actions:{previewMove:S(async e=>({objects:e.apply.map(E),errors:e.takeOver?[]:A.map(e=>({code:`Conflict`,message:`conflict with "kubectl-client-side-apply"`,path:`spec.releaseRef`,manager:`kubectl-client-side-apply`,ref:e})),...!e.takeOver&&{ownership:A.map(e=>({ref:e,changed:[{path:`spec.releaseRef`,steps:[{field:`spec`},{field:`releaseRef`}],managers:[{name:`kubectl-client-side-apply`,operation:`Update`,kind:`other`,known:!0}]}],cleared:[]}))}})),applyMove:S(async()=>({ok:!0,mode:`direct`}))}},play:async({canvasElement:e})=>{let t=T(e);await C.click(t.getByRole(`button`,{name:`Select all that can move`})),await C.click(t.getByRole(`button`,{name:`Move selected`}));let n=await t.findByRole(`group`,{name:`Fields that another tool set`});await x(T(n).getByRole(`list`,{name:`CamundaClusterClaim fresh in team-pay`})).toBeVisible();let r=t.getByRole(`region`,{name:`Review the move`});await x(T(r).getByRole(`button`,{name:`Move`})).toBeDisabled()}},M={name:`Downgrade confirm`,play:async({canvasElement:e})=>{let t=T(e),n=t.getByRole(`link`,{name:`payments`}).closest(`tr`);await C.click(T(n).getByRole(`button`,{name:`Confirm downgrade`})),await x(await t.findByRole(`button`,{name:`Confirm downgrade`})).toBeVisible()}},N={name:`Partial write`,args:{data:v(),actions:{previewMove:S(async e=>({objects:e.apply.map(E),errors:[]})),applyMove:S(async()=>({ok:!1,errors:[{code:`Stale`,message:`The CamundaClusterClaim fresh changed since you opened it.`,ref:{apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaClusterClaim`,namespace:`team-pay`,name:`fresh`}}]}))}},play:async({canvasElement:e})=>{let t=T(e);await C.click(t.getByRole(`button`,{name:`Select all that can move`})),await C.click(t.getByRole(`button`,{name:`Move selected`}));let n=await t.findByRole(`button`,{name:`Move`});await w(()=>x(n).toBeEnabled()),await C.click(n),await x(await t.findByText(`team-pay/fresh: The CamundaClusterClaim fresh changed since you opened it.`)).toBeVisible()}},P={name:`Move that did not finish`,args:N.args,play:async e=>{await N.play(e);let t=T(e.canvasElement);await C.click(t.getByRole(`button`,{name:`Back`})),await x(t.getByRole(`alert`,{name:`The move did not finish`})).toBeVisible()}},F={name:`Refused on this release`,args:{data:{...m(),clusters:m().clusters.map(e=>e.metadata?.name===`payments`?f(`team-pay`,`payments`,{version:`8.9.4`,releaseRef:`camunda-8-9-1`,conditions:[{type:`Ready`,status:`False`,reason:`VersionDowngradeRefused`,message:`the effective version 8.9.1 is below the running version 8.9.4`}]}):e),claims:m().claims.map(e=>e.metadata.name===`payments`?p(`team-pay`,`payments`,{releaseRef:`camunda-8-9-1`}):e)}}},I={name:`A list that cannot be read`,args:{data:{...m(),errors:[{kind:`LogicalBackupRDBMS`,message:`logicalbackuprdbms.core.camunda.io is forbidden: User "fleet-manager" cannot list resource "logicalbackuprdbms"`}]}}},L={name:`Without settings`,args:{mode:void 0}},R=[`EveryEligibility`,`BulkReviewWithImpacts`,`MoveThatTakesOverAField`,`DowngradeConfirm`,`PartialWrite`,`MoveThatDidNotFinish`,`RefusedOnThisRelease`,`ListThatCannotBeRead`,`WithoutSettings`],O.parameters={...O.parameters,docs:{...O.parameters?.docs,source:{originalSource:`{ name: "Every eligibility" }`,...O.parameters?.docs?.source}}},k.parameters={...k.parameters,docs:{...k.parameters?.docs,source:{originalSource:`{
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
}`,...k.parameters?.docs?.source}}},j.parameters={...j.parameters,docs:{...j.parameters?.docs,source:{originalSource:`{
  name: "A move that takes over a field",
  args: {
    data: { ...twoCanMove(), elasticsearchBackups: [] },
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
}`,...j.parameters?.docs?.source}}},M.parameters={...M.parameters,docs:{...M.parameters?.docs,source:{originalSource:`{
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
}`,...M.parameters?.docs?.source}}},N.parameters={...N.parameters,docs:{...N.parameters?.docs,source:{originalSource:`{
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
}`,...N.parameters?.docs?.source}}},P.parameters={...P.parameters,docs:{...P.parameters?.docs,source:{originalSource:`{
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
}`,...P.parameters?.docs?.source}}},F.parameters={...F.parameters,docs:{...F.parameters?.docs,source:{originalSource:`{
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
}`,...F.parameters?.docs?.source}}},I.parameters={...I.parameters,docs:{...I.parameters?.docs,source:{originalSource:`{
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
}`,...I.parameters?.docs?.source}}},L.parameters={...L.parameters,docs:{...L.parameters?.docs,source:{originalSource:`{
  name: "Without settings",
  args: { mode: undefined },
}`,...L.parameters?.docs?.source}}}})))()}z();export{k as BulkReviewWithImpacts,M as DowngradeConfirm,O as EveryEligibility,I as ListThatCannotBeRead,P as MoveThatDidNotFinish,j as MoveThatTakesOverAField,N as PartialWrite,F as RefusedOnThisRelease,L as WithoutSettings,R as __namedExportsOrder,D as default};