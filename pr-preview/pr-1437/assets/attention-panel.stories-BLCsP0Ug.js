import{n}from"./rolldown-runtime-BFuRBzZv.js";import{i,n as e,r,t}from"./attention-panel-CmHe8Qvw.js";import{d,g,h,m,n as l,s}from"./model-CvVKLvCc.js";var a,f,p,c,u;function o(){return(o=n((()=>{i(),e(),h(),s(),a=g.map(n=>({...n,ready:{status:`False`,reason:`Degraded`,message:`The Keycloak pod is not ready`}})),f={kind:`PluginRegistration`,metadata:{name:`aws-s3-bucket`},spec:{label:`Bucket on Amazon S3`},status:{conditions:[{type:`Ready`,status:`False`,reason:`ControllerNotRunning`,message:`No controller pod of the plugin is ready`}]}},p={title:`fleet-view/AttentionPanel`,component:t},c={name:`Mixed`,args:{items:r({rows:l(m,d),backups:m.backups,registrations:[f],planes:a,now:d})}},u=[`Mixed`],c.parameters={...c.parameters,docs:{...c.parameters?.docs,source:{originalSource:`{
  name: "Mixed",
  args: {
    items: attentionItems({
      rows: clusterRows(fleet, NOW),
      backups: fleet.backups,
      registrations: [failingRegistration],
      planes: downPlanes,
      now: NOW,
    }),
  },
}`,...c.parameters?.docs?.source}}}})))()}o();export{c as Mixed,u as __namedExportsOrder,p as default};