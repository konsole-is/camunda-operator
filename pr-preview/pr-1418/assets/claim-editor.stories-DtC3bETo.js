import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{t as r}from"./jsx-runtime-CGaD2xCj.js";import{a,x}from"./labels-BCdMnIH1.js";import{i,t as s}from"./claim-editor-BjDnyuhn.js";import{E,t as l}from"./merge-CVgTrgwv.js";import{n as u,t as d}from"./cluster-edit-DQHMQ_A7.js";function f({version:n=`8.9.3`,suspended:e=!1,claimSpec:t={},claimStatus:r={},storage:x,over:i={}}){let s={namespace:`team-payments`,name:`orders`},l={presetRef:`medium`,releaseRef:`camunda-8-9-3`,zeebe:{replicas:3},...e&&{suspend:!0},...x&&{storage:x}},u={apiVersion:`core.camunda.io/v1`,kind:`CamundaCluster`,metadata:{...s,labels:{[a]:`orders`}},spec:l,status:n?{management:{version:n}}:{}},d={apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaClusterClaim`,metadata:{...s,resourceVersion:`41`},spec:{presetRef:`medium`,releaseRef:`camunda-8-9-3`,cluster:{zeebe:{replicas:3}},...e&&{suspend:!0},...t},status:{environment:`prod`,...r}},f={kind:`Environment`,metadata:{name:`prod`},spec:{displayName:`Production`,presets:{camundaCluster:[`medium`,`large`]},releases:{allowed:[`camunda-8-9-1`,`camunda-8-9-3`,`camunda-8-11-0`],default:`camunda-8-9-3`}}},p=[y(`8.9.1`),y(`8.9.3`),y(`8.11.0`)],m=[b(`medium`),b(`large`)];return{cluster:u,claim:d,merged:E(m[0].spec,p[1].spec,l),environment:f,environments:[f],presets:m,releases:p,platformConfigs:[],managementAuthConfigs:[],sections:[],registrations:[],requests:[],backups:[],restores:[],backupStorage:{kind:`none`,schedules:[]},schedules:[],fields:[],writeMode:`direct`,now:`2026-11-10T12:00:00Z`,unread:[],...i}}var p,m,h,g,_,v,y,b,o,S,C,w,T,c,D,O,k,A,j,M;function N(){return(N=n((()=>{t(),p=r(),x(),l(),i(),u(),e(),{expect:m,fn:h,userEvent:g,within:_}=__STORYBOOK_MODULE_TEST__,v={preview:h(async()=>({objects:[],errors:[]})),apply:h(async()=>({ok:!0,mode:`direct`}))},y=n=>({kind:`CamundaRelease`,metadata:{name:`camunda-${n.replaceAll(`.`,`-`)}`},spec:{version:n}}),b=n=>({kind:`CamundaClusterPreset`,metadata:{name:n},spec:{cluster:{}}}),o={claimSpec:{plugins:[{section:`access`,registration:`gateway-access`,parameters:{hostPrefix:`orders`,sources:[`office`]}}]},claimStatus:{resolvedPolicy:{sections:{access:{allowed:[`gateway-access`]}},parameters:{"gateway-access":{hostPrefix:{claimEditable:!0,value:`camunda`},zone:{value:`payments.example.com`},sources:{claimEditable:!0,allowed:[{name:`office`,label:`Office`,value:`10.0.0.0/16`},{name:`vpn`,label:`VPN`,value:`10.8.0.0/16`}]}}}}},over:{sections:[{kind:`PluginSection`,metadata:{name:`access`},spec:{label:`Access`,selection:`One`,appliesTo:[`CamundaClusterClaim`]}}],registrations:[{kind:`PluginRegistration`,metadata:{name:`gateway-access`},spec:{label:`Gateway`,deletionPolicies:[`Delete`],parameters:{type:`object`,properties:{hostPrefix:{type:`string`,description:`The first label of each host name.`},zone:{type:`string`},sources:{type:`array`,items:{type:`string`}}}}}}]}},S={claimSpec:{attachments:{optimize:{managementAuthConfigRef:`keycloak`,externalUrl:`https://optimize.payments.example.com`},backupSchedule:{schedule:`0 2 * * *`,retained:{completed:7}}}},storage:{search:`orders-storage`},over:{managementAuthConfigs:[`camunda`,`keycloak`].map(n=>({kind:`ManagementAuthConfig`,metadata:{name:n},spec:{}})),backupStorage:{kind:`search`,bucket:{name:`backups`,location:`s3://acme-backups/orders`},repository:`camunda-backups`,schedules:[]}}},C=class n{static{this.CLOSED=2}addEventListener(){}close(){this.readyState=n.CLOSED}constructor(){this.readyState=0}},w={title:`cluster/edit/Claim editor`,component:s,args:{context:f({})},beforeEach:()=>{let n=globalThis.EventSource;return globalThis.EventSource=C,()=>{globalThis.EventSource=n}},decorators:[(n,{args:e})=>(0,p.jsx)(`div`,{className:`max-w-5xl`,children:(0,p.jsx)(d,{context:e.context,actions:v,children:(0,p.jsx)(n,{})},JSON.stringify(e.context))})]},T={name:`Read view with Edit buttons`},c={name:`Basics in edit`,args:{requested:`basics`},play:async({canvasElement:n})=>{let e=_(n).getByRole(`checkbox`,{name:`Suspend the cluster`});await g.click(e),await m(e).toBeChecked()}},D={name:`Release with a downgrade`,args:{requested:`release`},play:async({canvasElement:n})=>{let e=_(n);await g.selectOptions(e.getByRole(`combobox`,{name:`Release`}),`camunda-8-9-1`),await m(e.getByText(/is a downgrade\./)).toBeVisible()}},O={name:`Release while suspended`,args:{context:f({version:``,suspended:!0}),requested:`release`}},k={name:`A section with an editable parameter`,args:{context:f(o),requested:`section:access`}},A={name:`Attachments in edit`,args:{context:f(S),requested:`attachments`}},j={name:`Deletion with Keep refused`,args:{context:f(o),requested:`deletion`}},M=[`ReadViewWithEditButtons`,`BasicsInEdit`,`ReleaseWithADowngrade`,`ReleaseWhileSuspended`,`ASectionWithAnEditableParameter`,`AttachmentsInEdit`,`DeletionWithKeepRefused`],T.parameters={...T.parameters,docs:{...T.parameters?.docs,source:{originalSource:`{
  name: "Read view with Edit buttons",
}`,...T.parameters?.docs?.source}}},c.parameters={...c.parameters,docs:{...c.parameters?.docs,source:{originalSource:`{
  name: "Basics in edit",
  args: { requested: "basics" },
  play: async ({ canvasElement }) => {
    const suspend = within(canvasElement).getByRole("checkbox", {
      name: "Suspend the cluster",
    });
    await userEvent.click(suspend);
    await expect(suspend).toBeChecked();
  },
}`,...c.parameters?.docs?.source}}},D.parameters={...D.parameters,docs:{...D.parameters?.docs,source:{originalSource:`{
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
}`,...j.parameters?.docs?.source}}}})))()}N();export{k as ASectionWithAnEditableParameter,A as AttachmentsInEdit,c as BasicsInEdit,j as DeletionWithKeepRefused,T as ReadViewWithEditButtons,O as ReleaseWhileSuspended,D as ReleaseWithADowngrade,M as __namedExportsOrder,w as default};