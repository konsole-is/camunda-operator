import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./overview-conditions-Dij4TxXg.js";var r,i,a,o,s;function c(){return(c=e((()=>{t(),r=`2026-10-18T12:00:00Z`,i=(e,t=r)=>({type:e,status:`True`,reason:`Healthy`,lastTransitionTime:t}),a={title:`cluster/OverviewConditions`,component:n},o={name:`With Optimize and claim`,args:{cluster:[i(`Ready`),{type:`AdminSecretReady`,status:`False`,reason:`MissingSecret`,message:`Secret team-a/orders-admin does not exist`,lastTransitionTime:`2026-10-18T11:40:00Z`},i(`MirroredSecretsReady`,`2026-10-17T09:00:00Z`)],optimize:[i(`MirroredSecretsReady`)],claim:[{type:`RequestsReady`,status:`False`,reason:`Blocked`,message:`The access request waits for its plugin`,lastTransitionTime:`2026-10-18T11:55:00Z`},i(`ClusterReady`),i(`AttachmentsReady`)],now:r}},s=[`WithOptimizeAndClaim`],o.parameters={...o.parameters,docs:{...o.parameters?.docs,source:{originalSource:`{
  name: "With Optimize and claim",
  args: {
    cluster: [
      healthy("Ready"),
      {
        type: "AdminSecretReady",
        status: "False",
        reason: "MissingSecret",
        message: "Secret team-a/orders-admin does not exist",
        lastTransitionTime: "2026-10-18T11:40:00Z",
      },
      healthy("MirroredSecretsReady", "2026-10-17T09:00:00Z"),
    ],
    optimize: [healthy("MirroredSecretsReady")],
    claim: [
      {
        type: "RequestsReady",
        status: "False",
        reason: "Blocked",
        message: "The access request waits for its plugin",
        lastTransitionTime: "2026-10-18T11:55:00Z",
      },
      healthy("ClusterReady"),
      healthy("AttachmentsReady"),
    ],
    now,
  },
}`,...o.parameters?.docs?.source}}}})))()}c();export{o as WithOptimizeAndClaim,s as __namedExportsOrder,a as default};