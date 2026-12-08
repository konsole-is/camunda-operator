import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./jsx-runtime-CndCZlyt.js";import{a as i,x as a}from"./labels-B2zybmgY.js";import{i as o,t as s}from"./claim-editor-Bb5rmZFS.js";import{E as c,t as l}from"./merge-psC106W-.js";import{n as u,t as d}from"./cluster-edit-CBJJ44dG.js";function f({version:e=`8.9.3`,suspended:t=!1,claimSpec:n={},claimStatus:r={},storage:a,over:o={}}){let s={namespace:`team-payments`,name:`orders`},l={presetRef:`medium`,releaseRef:`camunda-8-9-3`,zeebe:{replicas:3},...t&&{suspend:!0},...a&&{storage:a}},u={apiVersion:`core.camunda.io/v1`,kind:`CamundaCluster`,metadata:{...s,labels:{[i]:`orders`}},spec:l,status:e?{management:{version:e}}:{}},d={apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaClusterClaim`,metadata:{...s,resourceVersion:`41`},spec:{presetRef:`medium`,releaseRef:`camunda-8-9-3`,cluster:{zeebe:{replicas:3}},...t&&{suspend:!0},...n},status:{environment:`prod`,...r}},f={kind:`Environment`,metadata:{name:`prod`},spec:{displayName:`Production`,presets:{camundaCluster:[`medium`,`large`]},releases:{allowed:[`camunda-8-9-1`,`camunda-8-9-3`,`camunda-8-11-0`],default:`camunda-8-9-3`}}},p=[y(`8.9.1`),y(`8.9.3`),y(`8.11.0`)],m=[b(`medium`),b(`large`)];return{cluster:u,claim:d,merged:c(m[0].spec,p[1].spec,l),environment:f,environments:[f],presets:m,releases:p,platformConfigs:[],managementAuthConfigs:[],sections:[],registrations:[],requests:[],backups:[],restores:[],backupStorage:{kind:`none`,schedules:[]},schedules:[],fields:[],writeMode:`direct`,now:`2026-11-10T12:00:00Z`,unread:[],...o}}var p,m,h,g,_,v,y,b,x,S,C,w,T,E,D,O,k,A,j,M;function N(){return(N=e((()=>{n(),p=r(),a(),l(),o(),u(),t(),{expect:m,fn:h,userEvent:g,within:_}=__STORYBOOK_MODULE_TEST__,v={preview:h(async()=>({objects:[],errors:[]})),apply:h(async()=>({ok:!0,mode:`direct`}))},y=e=>({kind:`CamundaRelease`,metadata:{name:`camunda-${e.replaceAll(`.`,`-`)}`},spec:{version:e}}),b=e=>({kind:`CamundaClusterPreset`,metadata:{name:e},spec:{cluster:{}}}),x={claimSpec:{plugins:[{section:`access`,registration:`gateway-access`,parameters:{hostPrefix:`orders`,sources:[`office`]}}]},claimStatus:{resolvedPolicy:{sections:{access:{allowed:[`gateway-access`]}},parameters:{"gateway-access":{hostPrefix:{claimEditable:!0,value:`camunda`},zone:{value:`payments.example.com`},sources:{claimEditable:!0,allowed:[{name:`office`,label:`Office`,value:`10.0.0.0/16`},{name:`vpn`,label:`VPN`,value:`10.8.0.0/16`}]}}}}},over:{sections:[{kind:`PluginSection`,metadata:{name:`access`},spec:{label:`Access`,selection:`One`,appliesTo:[`CamundaClusterClaim`]}}],registrations:[{kind:`PluginRegistration`,metadata:{name:`gateway-access`},spec:{label:`Gateway`,deletionPolicies:[`Delete`],parameters:{type:`object`,properties:{hostPrefix:{type:`string`,description:`The first label of each host name.`},zone:{type:`string`},sources:{type:`array`,items:{type:`string`}}}}}}]}},S={claimSpec:{attachments:{optimize:{managementAuthConfigRef:`keycloak`,externalUrl:`https://optimize.payments.example.com`},backupSchedule:{schedule:`0 2 * * *`,retained:{completed:7}}}},storage:{search:`orders-storage`},over:{managementAuthConfigs:[`camunda`,`keycloak`].map(e=>({kind:`ManagementAuthConfig`,metadata:{name:e},spec:{}})),backupStorage:{kind:`elasticsearch`,bucket:{name:`backups`,location:`s3://acme-backups/orders`},repository:`camunda-backups`,schedules:[]}}},C=class e{static{this.CLOSED=2}addEventListener(){}close(){this.readyState=e.CLOSED}constructor(){this.readyState=0}},w={title:`cluster/edit/Claim editor`,component:s,args:{context:f({})},beforeEach:()=>{let e=globalThis.EventSource;return globalThis.EventSource=C,()=>{globalThis.EventSource=e}},decorators:[(e,{args:t})=>(0,p.jsx)(`div`,{className:`max-w-5xl`,children:(0,p.jsx)(d,{context:t.context,actions:v,children:(0,p.jsx)(e,{})},JSON.stringify(t.context))})]},T={name:`Read view with Edit buttons`},E={name:`Basics in edit`,args:{requested:`basics`},play:async({canvasElement:e})=>{let t=_(e).getByRole(`checkbox`,{name:`Suspend the cluster`});await g.click(t),await m(t).toBeChecked()}},D={name:`Release with a downgrade`,args:{requested:`release`},play:async({canvasElement:e})=>{let t=_(e);await g.selectOptions(t.getByRole(`combobox`,{name:`Release`}),`camunda-8-9-1`),await m(t.getByText(/is a downgrade\./)).toBeVisible()}},O={name:`Release while suspended`,args:{context:f({version:``,suspended:!0}),requested:`release`}},k={name:`A section with an editable parameter`,args:{context:f(x),requested:`section:access`}},A={name:`Attachments in edit`,args:{context:f(S),requested:`attachments`}},j={name:`Deletion with Keep refused`,args:{context:f(x),requested:`deletion`}},M=[`ReadViewWithEditButtons`,`BasicsInEdit`,`ReleaseWithADowngrade`,`ReleaseWhileSuspended`,`ASectionWithAnEditableParameter`,`AttachmentsInEdit`,`DeletionWithKeepRefused`],T.parameters={...T.parameters,docs:{...T.parameters?.docs,source:{originalSource:`{
  name: "Read view with Edit buttons",
}`,...T.parameters?.docs?.source}}},E.parameters={...E.parameters,docs:{...E.parameters?.docs,source:{originalSource:`{
  name: "Basics in edit",
  args: { requested: "basics" },
  play: async ({ canvasElement }) => {
    const suspend = within(canvasElement).getByRole("checkbox", {
      name: "Suspend the cluster",
    });
    await userEvent.click(suspend);
    await expect(suspend).toBeChecked();
  },
}`,...E.parameters?.docs?.source}}},D.parameters={...D.parameters,docs:{...D.parameters?.docs,source:{originalSource:`{
  name: "Release with a downgrade",
  args: { requested: "release" },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.selectOptions(
      canvas.getByRole("combobox", { name: "Release" }),
      "camunda-8-9-1",
    );
    await expect(canvas.getByText(/is a downgrade\\./)).toBeVisible();
  },
}`,...D.parameters?.docs?.source}}},O.parameters={...O.parameters,docs:{...O.parameters?.docs,source:{originalSource:`{
  name: "Release while suspended",
  args: {
    context: contextOf({ version: "", suspended: true }),
    requested: "release",
  },
}`,...O.parameters?.docs?.source}}},k.parameters={...k.parameters,docs:{...k.parameters?.docs,source:{originalSource:`{
  name: "A section with an editable parameter",
  args: { context: contextOf(ACCESS), requested: "section:access" },
}`,...k.parameters?.docs?.source}}},A.parameters={...A.parameters,docs:{...A.parameters?.docs,source:{originalSource:`{
  name: "Attachments in edit",
  args: { context: contextOf(ATTACHED), requested: "attachments" },
}`,...A.parameters?.docs?.source}}},j.parameters={...j.parameters,docs:{...j.parameters?.docs,source:{originalSource:`{
  name: "Deletion with Keep refused",
  args: { context: contextOf(ACCESS), requested: "deletion" },
}`,...j.parameters?.docs?.source}}}})))()}N();export{k as ASectionWithAnEditableParameter,A as AttachmentsInEdit,E as BasicsInEdit,j as DeletionWithKeepRefused,T as ReadViewWithEditButtons,O as ReleaseWhileSuspended,D as ReleaseWithADowngrade,M as __namedExportsOrder,w as default};