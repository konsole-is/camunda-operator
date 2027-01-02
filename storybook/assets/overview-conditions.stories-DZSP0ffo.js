import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./overview-conditions-DF8tlAV5.js";var r,i,a,o,s;function c(){return(c=n((()=>{e(),r=`2026-10-18T12:00:00Z`,i=(n,e=r)=>({type:n,status:`True`,reason:`Healthy`,lastTransitionTime:e}),a={title:`cluster/OverviewConditions`,component:t},o={name:`With Optimize and claim`,args:{cluster:[i(`Ready`),{type:`AdminSecretReady`,status:`False`,reason:`MissingSecret`,message:`Secret team-a/orders-admin does not exist`,lastTransitionTime:`2026-10-18T11:40:00Z`},i(`MirroredSecretsReady`,`2026-10-17T09:00:00Z`)],optimize:[i(`MirroredSecretsReady`)],claim:[{type:`RequestsReady`,status:`False`,reason:`Blocked`,message:`The access request waits for its plugin`,lastTransitionTime:`2026-10-18T11:55:00Z`},i(`ClusterReady`),i(`AttachmentsReady`)],now:r}},s=[`WithOptimizeAndClaim`],o.parameters={...o.parameters,docs:{...o.parameters?.docs,source:{originalSource:`{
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