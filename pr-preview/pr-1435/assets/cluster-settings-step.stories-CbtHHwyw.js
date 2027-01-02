import{n as e}from"./rolldown-runtime-BFuRBzZv.js";import{n as t,t as n}from"./runtime-JFDTvmPg.js";import{t as w}from"./react-CZ2p1054.js";import{t as g}from"./jsx-runtime-CGaD2xCj.js";import{a,c,d,r,t as l,u}from"./draft-BOir9tLu.js";import{m}from"./schema-ChwrS41d.js";import{t as f}from"./fields-EBXNsCzR.js";import{n as p,r as s,t as h}from"./native-select-BhrexUXs.js";import{i,n as ee}from"./settings-editor-D2bqcJPv.js";import{a as te,i as _}from"./settings-BKmzcJ6m.js";import{n as v,o as ne}from"./editable-settings-Da3n7Y60.js";import{i as re,n as y,t as b}from"./release-options-CsTIHwiR.js";import{n as x,t as S}from"./wizard-stepper-BcCag6OA.js";import{a as C,n as ie,o}from"./fixtures-AfmRRkeV.js";function T({draft:e,environment:t,releases:n,platformConfigs:w,presets:g,fields:a,merged:d,below:r,secrets:l,pick:u,set:m,reset:f,invalid:s,errors:i=[],unread:_=[]}){let v=(0,D.useId)(),y=c(e,t)??``,b=t?.spec.platformConfigRef,x=e.claim.spec.platformConfigRef??b??``,S=x!==``&&x===b,C=t?.spec.displayName||t?.metadata.name,ie=e.claim.spec.cluster??{},o=e.claim.spec.presetRef,T=o!==void 0&&g.includes(o);return(0,E.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-6`,children:[(0,E.jsxs)(`div`,{className:`flex flex-col gap-4`,children:[(0,E.jsxs)(`div`,{className:`flex max-w-md flex-col gap-1`,children:[(0,E.jsx)(`label`,{htmlFor:`${v}-release`,className:`font-heading text-base font-semibold`,children:`Release`}),(0,E.jsxs)(h,{id:`${v}-release`,value:y,onChange:e=>u(`releaseRef`,e.target.value||void 0),children:[!n.some(e=>e.name===y)&&(0,E.jsx)(p,{value:y,children:_.includes(`CamundaRelease`)?`Could not read the releases`:`Pick a release`}),n.map(e=>(0,E.jsx)(p,{value:e.name,children:re(e,e.isDefault)},e.name))]})]}),(0,E.jsxs)(`div`,{className:`flex max-w-md flex-col gap-1`,children:[(0,E.jsx)(`label`,{htmlFor:`${v}-platform`,className:`font-heading text-base font-semibold`,children:`Platform config`}),(0,E.jsxs)(h,{id:`${v}-platform`,value:x,"aria-describedby":S?`${v}-platform-note`:void 0,onChange:e=>u(`platformConfigRef`,e.target.value||void 0),children:[!w.includes(x)&&(0,E.jsx)(p,{value:x,children:_.includes(`CamundaPlatformConfig`)?`Could not read the platform configs`:`Pick a platform config`}),w.map(e=>(0,E.jsx)(p,{value:e,children:e},e))]}),S&&C&&(0,E.jsx)(`p`,{id:`${v}-platform-note`,className:`text-sm text-muted`,children:`Default from the ${C} environment.`})]})]}),(0,E.jsxs)(`div`,{className:`flex flex-col gap-3`,children:[T&&(0,E.jsxs)(`p`,{className:`max-w-prose text-sm text-muted`,children:[`Your admin made the preset`,` `,(0,E.jsx)(`span`,{className:`font-medium text-text`,children:o}),`. It sets each value that shows “From preset”. A change here applies to this cluster only. It does not change the preset.`]}),te(a.filter(e=>!O.has(e.claimPath??``)),d.spec).map(e=>(0,E.jsx)(ee,{collapsed:!0,group:e,settings:ne({group:e,spec:d.spec,live:{},claim:ie,below:r}),secrets:l,errors:i,set:m,reset:f,invalid:s},e.component))]})]})}var E,D,O;function k(){return(k=e((()=>{E=g(),D=w(),v(),y(),i(),_(),s(),a(),O=new Set([`spec.presetRef`,`spec.releaseRef`,`spec.platformConfigRef`])})))()}function A({initial:e,secrets:t,pick:n,set:w,reset:g,errors:a,presetBrokers:c}){let[f,p]=(0,N.useState)(e),s=c===void 0?C:C.map(e=>e.metadata.name===`medium`?{...e,spec:{cluster:{...e.spec.cluster,zeebe:{...e.spec.cluster.zeebe,...c}}}}:e),h=r(f,s,z,B),i=m({cluster:h.cluster,merged:h.merged,claim:h.claim,sections:[V],registrations:[]});return(0,M.jsx)(S,{steps:[...l],current:`settings`,children:(0,M.jsx)(T,{draft:f,environment:B,releases:b(z,B),platformConfigs:[`basic`,`oidc`],presets:C.map(e=>e.metadata.name??``),fields:i,merged:h.merged,below:h.below,secrets:t,pick:(e,t)=>{n(e,t),p(n=>t===void 0?d(n,[{field:`spec`},{field:e}]):u(n,[{field:`spec`},{field:e}],t))},set:(e,t)=>{w(e,t),p(n=>u(n,e,t))},reset:e=>{g(e),p(t=>d(t,e))},invalid:()=>{},errors:a})})}function j(e){let t=L(e).getByRole(`region`,{name:`Brokers settings`});return{group:t,row:L(L(t).getByRole(`heading`,{level:3,name:`Brokers`})).getByRole(`button`)}}var M,N,P,F,I,L,R,z,B,V,H,U,W,G,K,q,J,Y,X,Z,Q,$,ae;function oe(){return(oe=e((()=>{n(),M=g(),N=w(),y(),x(),a(),f(),k(),ie(),t(),{expect:P,fn:F,userEvent:I,within:L}=__STORYBOOK_MODULE_TEST__,R=(e,t)=>({apiVersion:`core.camunda.io/v1`,kind:`CamundaRelease`,metadata:{name:e},spec:{version:t}}),z=[R(`camunda-8-8`,`8.8.4`),R(`camunda-8-9`,`8.9.9`)],B={...o,spec:{...o.spec,releases:{allowed:[`camunda-8-8`,`camunda-8-9`],default:`camunda-8-9`},platformConfigRef:`basic`}},V={apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginSection`,metadata:{name:`access`},spec:{appliesTo:[`CamundaClusterClaim`],label:`Access`,selection:`One`,slot:`externalAccess`}},H=[{name:`orders-db`,keys:[`password`,`username`]},{name:`orders-license`,keys:[`license`]}],U={environment:`prod`,namespace:{kind:`existing`,name:`team-orders`},claim:{metadata:{name:`orders`},spec:{presetRef:`medium`}}},W={title:`create/ClusterSettingsStep`,component:A,args:{initial:U,secrets:H,pick:F(),set:F(),reset:F()},render:e=>(0,M.jsx)(A,{...e},JSON.stringify(e))},G={play:async({canvasElement:e})=>{let{row:t}=j(e);await P(t).toHaveAttribute(`aria-expanded`,`false`),await P(t).toHaveAccessibleName(`Brokers 0 changed in the claim`)}},K={args:{initial:{...U,claim:{...U.claim,spec:{...U.claim.spec,releaseRef:`camunda-8-8`,platformConfigRef:`oidc`,cluster:{podLabels:{team:`orders`}}}}}}},q={name:`Filled by Access`,args:{initial:{...U,storage:{access:[{section:`access`,registration:`gateway`}]}}}},J={name:`New namespace`,args:{initial:{...U,namespace:{kind:`new`,name:`team-new`,labels:{}}},secrets:[]}},Y={name:`Changed setting`,args:{initial:{...U,claim:{...U.claim,spec:{...U.claim.spec,cluster:{zeebe:{replicas:5}}}}}},play:async({canvasElement:e})=>{await P(j(e).row).toHaveAccessibleName(`Brokers 1 changed in the claim`)}},X={name:`Error in a section`,play:async({canvasElement:e})=>{let{group:t,row:n}=j(e);await I.click(n);let w=L(L(t).getAllByRole(`group`,{name:`replicas`})[0]).getByRole(`spinbutton`);await I.clear(w),await I.type(w,`-1`),await I.click(n),await P(n).toHaveAttribute(`aria-expanded`,`false`),await P(n).toHaveAccessibleName(/ 1 error$/),await P(L(n).getByText(`1 error`)).toBeVisible()}},Z={name:`Missing Secret`,args:{initial:{...U,claim:{...U.claim,spec:{...U.claim.spec,cluster:{auth:{clientSecretRef:{name:`orders-oidc`,key:`secret`}}}}}},errors:[{path:`spec.cluster.auth.clientSecretRef`,message:`The namespace team-orders holds no Secret orders-oidc. Pick a Secret of team-orders, or reset the field.`}]}},Q={name:`Preset limit below the request`,args:{presetBrokers:{resources:{requests:{cpu:`2`},limits:{cpu:`1`}}}},play:async({canvasElement:e})=>{let{group:t,row:n}=j(e);await P(n).toHaveAttribute(`aria-expanded`,`true`),await P(n).toHaveAccessibleName(/ 1 error$/);let w=L(t).getAllByRole(`group`,{name:`resources`})[0];await P(L(w).getByRole(`alert`)).toHaveTextContent(`The CPU limit of 1 and the CPU request of 2 come from the preset. The limit is below the request.`);let g=L(L(w).getByRole(`group`,{name:`CPU limit`})).getByRole(`textbox`,{name:`Amount`});await I.clear(g),await P(L(w).getByRole(`alert`)).toHaveTextContent(`The CPU limit of 1 and the CPU request of 2 come from the preset. The limit is below the request.`),await P(g).toHaveAccessibleDescription(`The CPU limit of 1 and the CPU request of 2 come from the preset. The limit is below the request.`),await P(n).toHaveAccessibleName(/ 1 error$/)}},$={name:`Preset label key that is not valid`,args:{presetBrokers:{podLabels:{"bad key":`x`,team:`payments`}}},play:async({canvasElement:e})=>{let{group:t,row:n}=j(e);await P(n).toHaveAttribute(`aria-expanded`,`true`),await P(n).toHaveAccessibleName(/ 1 error$/);let w=L(t).getAllByRole(`group`,{name:`podLabels`})[0],g=`The label key "bad key" comes from the preset. The claim cannot remove it. Pick another preset, or ask your admin to correct the preset.`;await P(L(w).getByRole(`alert`)).toHaveTextContent(g),await I.click(L(w).getByRole(`button`,{name:`Remove entry 1`})),await P(L(w).getByRole(`alert`)).toHaveTextContent(g),await P(n).toHaveAccessibleName(/ 1 error$/)}},ae=[`Defaults`,`Overridden`,`FilledByAccess`,`NewNamespace`,`ChangedSetting`,`ErrorInSection`,`MissingSecret`,`PresetLimitBelowRequest`,`PresetLabelKeyNotValid`],G.parameters={...G.parameters,docs:{...G.parameters?.docs,source:{originalSource:`{
  play: async ({ canvasElement }) => {
    const { row } = brokers(canvasElement);
    await expect(row).toHaveAttribute("aria-expanded", "false");
    await expect(row).toHaveAccessibleName("Brokers 0 changed in the claim");
  },
}`,...G.parameters?.docs?.source}}},K.parameters={...K.parameters,docs:{...K.parameters?.docs,source:{originalSource:`{
  args: {
    initial: {
      ...base,
      claim: {
        ...base.claim,
        spec: {
          ...base.claim.spec,
          releaseRef: "camunda-8-8",
          platformConfigRef: "oidc",
          cluster: { podLabels: { team: "orders" } },
        },
      },
    },
  },
}`,...K.parameters?.docs?.source}}},q.parameters={...q.parameters,docs:{...q.parameters?.docs,source:{originalSource:`{
  name: "Filled by Access",
  args: {
    initial: {
      ...base,
      storage: { access: [{ section: "access", registration: "gateway" }] },
    },
  },
}`,...q.parameters?.docs?.source}}},J.parameters={...J.parameters,docs:{...J.parameters?.docs,source:{originalSource:`{
  name: "New namespace",
  args: {
    initial: {
      ...base,
      namespace: { kind: "new", name: "team-new", labels: {} },
    },
    secrets: [],
  },
}`,...J.parameters?.docs?.source}}},Y.parameters={...Y.parameters,docs:{...Y.parameters?.docs,source:{originalSource:`{
  name: "Changed setting",
  args: {
    initial: {
      ...base,
      claim: {
        ...base.claim,
        spec: { ...base.claim.spec, cluster: { zeebe: { replicas: 5 } } },
      },
    },
  },
  play: async ({ canvasElement }) => {
    await expect(brokers(canvasElement).row).toHaveAccessibleName(
      "Brokers 1 changed in the claim",
    );
  },
}`,...Y.parameters?.docs?.source}}},X.parameters={...X.parameters,docs:{...X.parameters?.docs,source:{originalSource:`{
  name: "Error in a section",
  play: async ({ canvasElement }) => {
    const { group, row } = brokers(canvasElement);
    await userEvent.click(row);
    const replicas = within(
      within(group).getAllByRole("group", { name: "replicas" })[0],
    ).getByRole("spinbutton");
    await userEvent.clear(replicas);
    await userEvent.type(replicas, "-1");
    await userEvent.click(row);
    await expect(row).toHaveAttribute("aria-expanded", "false");
    await expect(row).toHaveAccessibleName(/ 1 error$/);
    await expect(within(row).getByText("1 error")).toBeVisible();
  },
}`,...X.parameters?.docs?.source}}},Z.parameters={...Z.parameters,docs:{...Z.parameters?.docs,source:{originalSource:`{
  name: "Missing Secret",
  args: {
    initial: {
      ...base,
      claim: {
        ...base.claim,
        spec: {
          ...base.claim.spec,
          cluster: {
            auth: { clientSecretRef: { name: "orders-oidc", key: "secret" } },
          },
        },
      },
    },
    errors: [
      {
        path: "spec.cluster.auth.clientSecretRef",
        message:
          "The namespace team-orders holds no Secret orders-oidc. Pick a Secret of team-orders, or reset the field.",
      },
    ],
  },
}`,...Z.parameters?.docs?.source}}},Q.parameters={...Q.parameters,docs:{...Q.parameters?.docs,source:{originalSource:`{
  name: "Preset limit below the request",
  args: {
    presetBrokers: {
      resources: { requests: { cpu: "2" }, limits: { cpu: "1" } },
    },
  },
  play: async ({ canvasElement }) => {
    const { group, row } = brokers(canvasElement);
    await expect(row).toHaveAttribute("aria-expanded", "true");
    await expect(row).toHaveAccessibleName(/ 1 error$/);
    const resources = within(group).getAllByRole("group", {
      name: "resources",
    })[0];
    await expect(within(resources).getByRole("alert")).toHaveTextContent(
      "The CPU limit of 1 and the CPU request of 2 come from the preset. The limit is below the request.",
    );
    const limit = within(
      within(resources).getByRole("group", { name: "CPU limit" }),
    ).getByRole("textbox", { name: "Amount" });
    await userEvent.clear(limit);
    await expect(within(resources).getByRole("alert")).toHaveTextContent(
      "The CPU limit of 1 and the CPU request of 2 come from the preset. The limit is below the request.",
    );
    await expect(limit).toHaveAccessibleDescription(
      "The CPU limit of 1 and the CPU request of 2 come from the preset. The limit is below the request.",
    );
    await expect(row).toHaveAccessibleName(/ 1 error$/);
  },
}`,...Q.parameters?.docs?.source}}},$.parameters={...$.parameters,docs:{...$.parameters?.docs,source:{originalSource:`{
  name: "Preset label key that is not valid",
  args: { presetBrokers: { podLabels: { "bad key": "x", team: "payments" } } },
  play: async ({ canvasElement }) => {
    const { group, row } = brokers(canvasElement);
    await expect(row).toHaveAttribute("aria-expanded", "true");
    await expect(row).toHaveAccessibleName(/ 1 error$/);
    const labels = within(group).getAllByRole("group", {
      name: "podLabels",
    })[0];
    const message =
      'The label key "bad key" comes from the preset. The claim cannot remove it. Pick another preset, or ask your admin to correct the preset.';
    await expect(within(labels).getByRole("alert")).toHaveTextContent(message);
    await userEvent.click(
      within(labels).getByRole("button", { name: "Remove entry 1" }),
    );
    await expect(within(labels).getByRole("alert")).toHaveTextContent(message);
    await expect(row).toHaveAccessibleName(/ 1 error$/);
  },
}`,...$.parameters?.docs?.source}}}})))()}oe();export{Y as ChangedSetting,G as Defaults,X as ErrorInSection,q as FilledByAccess,Z as MissingSecret,J as NewNamespace,K as Overridden,$ as PresetLabelKeyNotValid,Q as PresetLimitBelowRequest,ae as __namedExportsOrder,W as default};