import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./about-tab-BlVPmohC.js";import{i,l,o}from"./fixtures-DhLR75Ep.js";var a,s,c,r,u,d;function f(){return(f=n((()=>{e(),i(),a=l(),s=o(`aws-kms`,{label:`New KMS key`,description:`Makes a customer managed KMS key for the volumes of the cluster.`,docsUrl:`https://example.com/docs/aws-kms`,controller:{name:`aws-kms`,version:`0.4.1`},serviceAccount:{name:`aws-kms`,namespace:`camunda-plugins`},limits:[{label:`Regions`,value:`eu-west-1, eu-central-1`,description:`A key can only be made in these regions.`},{label:`Permissions boundary`,value:`cpo-plugin-boundary`}]}),c={title:`setup/plugins/AboutTab`,component:t,args:{registration:s,registrations:[s],unread:[]}},r={name:`With limits`},u={name:`Without limits`,args:{registration:a.registrations.find(n=>n.metadata.name===`search-server`),registrations:a.registrations}},d=[`WithLimits`,`WithoutLimits`],r.parameters={...r.parameters,docs:{...r.parameters?.docs,source:{originalSource:`{ name: "With limits" }`,...r.parameters?.docs?.source}}},u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{
  name: "Without limits",
  args: {
    registration: sources.registrations.find(
      (r) => r.metadata.name === "search-server",
    )!,
    registrations: sources.registrations,
  },
}`,...u.parameters?.docs?.source}}}})))()}f();export{r as WithLimits,u as WithoutLimits,d as __namedExportsOrder,c as default};