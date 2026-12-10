import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{a as t,x as n}from"./labels-B2zybmgY.js";import{D as r,t as i}from"./merge-YHaqHdqX.js";import{c as a,l as o,s,t as c}from"./claim-tab-CFFRg_jn.js";function l(e,t){return{apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaClusterClaim`,metadata:{namespace:`team-a`,name:`orders`},spec:{presetRef:`medium`,deletionPolicy:`Orphan`,plugins:[{section:`cloud-identity`,registration:`aws-identity`},{section:`access`,registration:`gateway-access`,parameters:{hostname:`orders.example.com`}}],attachments:{optimize:{externalUrl:`https://orders.example.com/optimize`,managementAuthConfigRef:`orders-auth`},backupSchedule:{schedule:`0 2 * * *`,retained:{completed:7,failed:2}}}},status:{environment:`prod`,conditions:e,requests:[{name:`orders-cloud-identity`,section:`cloud-identity`,registration:`aws-identity`,outputsReady:t,ready:t},{name:`orders-access`,section:`access`,registration:`gateway-access`,outputsReady:`False`,ready:`False`}],resolvedPolicy:{deletionPolicy:`Delete`,parameters:{"aws-identity":{mode:{value:`pod-identity`}},"gateway-access":{hostname:{value:`orders.example.com`,claimEditable:!0},gatewayClass:{value:`public`}}}}}}}function u(e){return{view:a({claim:e,cluster:p,merged:r(void 0,void 0,p.spec),environments:[{kind:`Environment`,metadata:{name:`prod`},spec:{displayName:`Production`}}],sections:[[`cloud-identity`,`Cloud identity`,10],[`access`,`Access`,50]].map(([e,t,n])=>({kind:`PluginSection`,metadata:{name:e},spec:{label:t,order:n,appliesTo:[`CamundaClusterClaim`]}})),registrations:[[`aws-identity`,`AWS identity`],[`gateway-access`,`Gateway`]].map(([e,t])=>({kind:`PluginRegistration`,metadata:{name:e},spec:{label:t,deletionPolicies:[`Delete`,`Orphan`]}}))}),stored:e,now:d}}var d,f,p,m,h,g,_;function v(){return(v=e((()=>{n(),i(),o(),s(),d=`2026-10-30T12:00:00Z`,f=(e,t,n,r)=>({type:e,status:t,reason:n,message:r,lastTransitionTime:d}),p={kind:`CamundaCluster`,metadata:{namespace:`team-a`,name:`orders`,labels:{[t]:`orders`}},spec:{presetRef:`medium`,externalUrl:`https://orders.example.com`,releaseRef:`camunda-8.9`}},m={title:`cluster/ClaimTab`,component:c},h={name:`Waiting for outputs`,args:u(l([f(`Ready`,`False`,`PrerequisiteNotMet`,`waiting for the outputs of cloud-identity`),f(`RequestsReady`,`False`,`OperationPending`,`waiting for the outputs of cloud-identity`),f(`ClusterReady`,`False`,`Creating`,`CamundaCluster has not reported Ready yet`)],`False`))},g={name:`Healthy with sections`,args:u(l([f(`Ready`,`True`,`Healthy`,``),f(`RequestsReady`,`True`,`Healthy`,``),f(`ClusterReady`,`True`,`Healthy`,`Healthy: Component is healthy.`),f(`AttachmentsReady`,`True`,`Healthy`,``)],`True`))},_=[`WaitingForOutputs`,`HealthyWithSections`],h.parameters={...h.parameters,docs:{...h.parameters?.docs,source:{originalSource:`{
  name: "Waiting for outputs",
  args: argsOf(
    claimOf(
      [
        condition(
          "Ready",
          "False",
          "PrerequisiteNotMet",
          "waiting for the outputs of cloud-identity",
        ),
        condition(
          "RequestsReady",
          "False",
          "OperationPending",
          "waiting for the outputs of cloud-identity",
        ),
        condition(
          "ClusterReady",
          "False",
          "Creating",
          "CamundaCluster has not reported Ready yet",
        ),
      ],
      "False",
    ),
  ),
}`,...h.parameters?.docs?.source}}},g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{
  name: "Healthy with sections",
  args: argsOf(
    claimOf(
      [
        condition("Ready", "True", "Healthy", ""),
        condition("RequestsReady", "True", "Healthy", ""),
        condition(
          "ClusterReady",
          "True",
          "Healthy",
          "Healthy: Component is healthy.",
        ),
        condition("AttachmentsReady", "True", "Healthy", ""),
      ],
      "True",
    ),
  ),
}`,...g.parameters?.docs?.source}}}})))()}v();export{g as HealthyWithSections,h as WaitingForOutputs,_ as __namedExportsOrder,m as default};