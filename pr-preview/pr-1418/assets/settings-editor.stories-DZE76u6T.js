import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{t as p}from"./jsx-runtime-CGaD2xCj.js";import{a,x}from"./labels-BCdMnIH1.js";import{E,t as s}from"./merge-CVgTrgwv.js";import{m}from"./schema-ChwrS41d.js";import{t as l}from"./fields-EBXNsCzR.js";import{i,n as d}from"./settings-editor-DcK7k8rg.js";import{i as f,r}from"./settings-BKmzcJ6m.js";import{n as c,o}from"./editable-settings-Ba1m8iNe.js";import{o as g,r as _}from"./fixtures-BSZSuEV5.js";function v({host:n,process:e,cluster:t,live:p,optimize:x}){let s={...t,...p},l=E({cluster:w},void 0,s),i=m({cluster:{kind:`CamundaCluster`,metadata:{name:`orders`,namespace:`team-a`,labels:{[a]:`orders`}},spec:s},merged:l,claim:{kind:`CamundaClusterClaim`,metadata:{name:`orders`,namespace:`team-a`},spec:{presetRef:`medium`,cluster:t,...x&&{attachments:{optimize:x}}}},sections:[],registrations:[],optimize:x&&{kind:`CamundaOptimize`,metadata:{name:`orders`,namespace:`team-a`},spec:{clusterRef:{name:`orders`},managementAuthRef:x.managementAuthConfigRef,importer:x.importer}}}),d=r(i,n,l.spec),f=d.find(n=>n.component===e)??d[0];return{group:f,settings:o({group:f,spec:e===`optimize`?x:l.spec})}}var y,b,u,S,C,w,T,h,D,O,k,A,j;function M(){return(M=n((()=>{t(),y=p(),l(),x(),s(),c(),_(),i(),f(),e(),{expect:b,fn:u,userEvent:S,within:C}=__STORYBOOK_MODULE_TEST__,w={zeebe:{replicas:3,partitions:3,storageSize:`32Gi`,resources:{requests:{cpu:`1`,memory:`4Gi`},limits:{memory:`4Gi`}}},gateway:{replicas:2}},T={title:`cluster/SettingsEditor`,component:d,args:{secrets:g,set:u(),reset:u()},render:n=>(0,y.jsx)(d,{...n},JSON.stringify([n.group,n.settings]))},h={name:`Brokers from the preset`,args:v({host:`zeebe`,process:`zeebe`,cluster:{zeebe:{replicas:5},extraEnv:[{name:`TZ`,value:`UTC`}]}})},D={name:`Embedded Tasklist`,args:v({host:`gateway`,process:`tasklist`,cluster:{gateway:{mode:`Standalone`},tasklist:{replicas:1}}})},O={name:`Locked fields`,args:v({host:`connectors`,process:`connectors`,cluster:{},live:{connectors:{version:`8.9.23`,serviceAccount:{name:`orders-connectors`}}}})},k={name:`Optimize`,args:v({host:`optimize`,process:`optimize`,cluster:{},optimize:{managementAuthConfigRef:`keycloak`,importer:{replicas:1}}})},A={name:`Collapsed`,args:{...h.args,collapsed:!0},play:async({canvasElement:n})=>{let e=C(C(n).getByRole(`heading`,{level:3,name:`Brokers`})).getByRole(`button`);await b(e).toHaveAttribute(`aria-expanded`,`false`),await b(e).toHaveAccessibleName(`Brokers 1 changed in the claim`),await S.click(e),await b(C(n).getByText(/^\d+ settings: .*1 changed in the claim$/)).toBeVisible()}},j=[`BrokersFromThePreset`,`EmbeddedTasklist`,`LockedFields`,`Optimize`,`Collapsed`],h.parameters={...h.parameters,docs:{...h.parameters?.docs,source:{originalSource:`{
  name: "Brokers from the preset",
  args: argsOf({
    host: "zeebe",
    process: "zeebe",
    cluster: {
      zeebe: { replicas: 5 },
      extraEnv: [{ name: "TZ", value: "UTC" }],
    },
  }),
}`,...h.parameters?.docs?.source}}},D.parameters={...D.parameters,docs:{...D.parameters?.docs,source:{originalSource:`{
  name: "Embedded Tasklist",
  args: argsOf({
    host: "gateway",
    process: "tasklist",
    cluster: { gateway: { mode: "Standalone" }, tasklist: { replicas: 1 } },
  }),
}`,...D.parameters?.docs?.source}}},O.parameters={...O.parameters,docs:{...O.parameters?.docs,source:{originalSource:`{
  name: "Locked fields",
  args: argsOf({
    host: "connectors",
    process: "connectors",
    cluster: {},
    live: {
      connectors: {
        version: "8.9.23",
        serviceAccount: { name: "orders-connectors" },
      },
    },
  }),
}`,...O.parameters?.docs?.source}}},k.parameters={...k.parameters,docs:{...k.parameters?.docs,source:{originalSource:`{
  name: "Optimize",
  args: argsOf({
    host: "optimize",
    process: "optimize",
    cluster: {},
    optimize: {
      managementAuthConfigRef: "keycloak",
      importer: { replicas: 1 },
    },
  }),
}`,...k.parameters?.docs?.source}}},A.parameters={...A.parameters,docs:{...A.parameters?.docs,source:{originalSource:`{
  name: "Collapsed",
  args: {
    ...BrokersFromThePreset.args,
    collapsed: true,
  },
  play: async ({ canvasElement }) => {
    const row = within(
      within(canvasElement).getByRole("heading", { level: 3, name: "Brokers" }),
    ).getByRole("button");
    await expect(row).toHaveAttribute("aria-expanded", "false");
    await expect(row).toHaveAccessibleName("Brokers 1 changed in the claim");
    await userEvent.click(row);
    await expect(
      within(canvasElement).getByText(
        /^\\d+ settings: .*1 changed in the claim$/,
      ),
    ).toBeVisible();
  },
}`,...A.parameters?.docs?.source}}}})))()}M();export{h as BrokersFromThePreset,A as Collapsed,D as EmbeddedTasklist,O as LockedFields,k as Optimize,j as __namedExportsOrder,T as default};