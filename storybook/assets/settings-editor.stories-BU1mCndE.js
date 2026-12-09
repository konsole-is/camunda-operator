import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./jsx-runtime-CndCZlyt.js";import{a as i,x as a}from"./labels-B2zybmgY.js";import{D as o,t as s}from"./merge-YHaqHdqX.js";import{m as c}from"./schema-DXE5nmQW.js";import{t as l}from"./fields-CISRW7sp.js";import{i as u,n as d}from"./settings-editor-B5Ls32ma.js";import{i as f,r as p}from"./settings-C_3Isdh9.js";import{n as m,o as h}from"./editable-settings-coBKTAcs.js";import{o as g,r as _}from"./fixtures-Dr1JTW37.js";function v({host:e,process:t,cluster:n,live:r,optimize:a}){let s={...n,...r},l=o({cluster:w},void 0,s),u=c({cluster:{kind:`CamundaCluster`,metadata:{name:`orders`,namespace:`team-a`,labels:{[i]:`orders`}},spec:s},merged:l,claim:{kind:`CamundaClusterClaim`,metadata:{name:`orders`,namespace:`team-a`},spec:{presetRef:`medium`,cluster:n,...a&&{attachments:{optimize:a}}}},sections:[],registrations:[],optimize:a&&{kind:`CamundaOptimize`,metadata:{name:`orders`,namespace:`team-a`},spec:{clusterRef:{name:`orders`},managementAuthRef:a.managementAuthConfigRef,importer:a.importer}}}),d=p(u,e,l.spec),f=d.find(e=>e.component===t)??d[0];return{group:f,settings:h({group:f,spec:t===`optimize`?a:l.spec})}}var y,b,x,S,C,w,T,E,D,O,k,A,j;function M(){return(M=e((()=>{n(),y=r(),l(),a(),s(),m(),_(),u(),f(),t(),{expect:b,fn:x,userEvent:S,within:C}=__STORYBOOK_MODULE_TEST__,w={zeebe:{replicas:3,partitions:3,storageSize:`32Gi`,resources:{requests:{cpu:`1`,memory:`4Gi`},limits:{memory:`4Gi`}}},gateway:{replicas:2}},T={title:`cluster/SettingsEditor`,component:d,args:{secrets:g,set:x(),reset:x()},render:e=>(0,y.jsx)(d,{...e},JSON.stringify([e.group,e.settings]))},E={name:`Brokers from the preset`,args:v({host:`zeebe`,process:`zeebe`,cluster:{zeebe:{replicas:5},extraEnv:[{name:`TZ`,value:`UTC`}]}})},D={name:`Embedded Tasklist`,args:v({host:`gateway`,process:`tasklist`,cluster:{gateway:{mode:`Standalone`},tasklist:{replicas:1}}})},O={name:`Locked fields`,args:v({host:`connectors`,process:`connectors`,cluster:{},live:{connectors:{version:`8.9.23`,serviceAccount:{name:`orders-connectors`}}}})},k={name:`Optimize`,args:v({host:`optimize`,process:`optimize`,cluster:{},optimize:{managementAuthConfigRef:`keycloak`,importer:{replicas:1}}})},A={name:`Collapsed`,args:{...E.args,collapsed:!0},play:async({canvasElement:e})=>{let t=C(C(e).getByRole(`heading`,{level:3,name:`Brokers`})).getByRole(`button`);await b(t).toHaveAttribute(`aria-expanded`,`false`),await b(t).toHaveAccessibleName(`Brokers 1 changed in the claim`),await S.click(t),await b(C(e).getByText(/^\d+ settings: .*1 changed in the claim$/)).toBeVisible()}},j=[`BrokersFromThePreset`,`EmbeddedTasklist`,`LockedFields`,`Optimize`,`Collapsed`],E.parameters={...E.parameters,docs:{...E.parameters?.docs,source:{originalSource:`{
  name: "Brokers from the preset",
  args: argsOf({
    host: "zeebe",
    process: "zeebe",
    cluster: {
      zeebe: { replicas: 5 },
      extraEnv: [{ name: "TZ", value: "UTC" }],
    },
  }),
}`,...E.parameters?.docs?.source}}},D.parameters={...D.parameters,docs:{...D.parameters?.docs,source:{originalSource:`{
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
}`,...A.parameters?.docs?.source}}}})))()}M();export{E as BrokersFromThePreset,A as Collapsed,D as EmbeddedTasklist,O as LockedFields,k as Optimize,j as __namedExportsOrder,T as default};