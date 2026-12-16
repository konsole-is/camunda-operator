import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{n as r,t as i}from"./fixtures-acf4JBJ2.js";import{o as a,r as o}from"./draft-5mWRjr1e.js";import{n as s,t as c}from"./preset-editor-ClxRehVK.js";var l,u,d,f,p,m,h;function g(){return(g=e((()=>{n(),o(),i(),s(),t(),{fn:l}=__STORYBOOK_MODULE_TEST__,u=r().clusterPresets[0],d={title:`setup/presets/PresetEditor`,component:c,args:{kind:`CamundaClusterPreset`,draft:a(u),live:u.spec.cluster,secrets:{},secretsUnread:[],onDraft:l(),onErrors:l()}},f={name:`Cluster preset`},p={name:`A missing Secret key`,args:{draft:{description:``,body:{...u.spec.cluster,auth:{clientSecretRef:{name:`snapshot-credentials`,key:`secret`}}}},secrets:{"team-a":[{name:`snapshot-credentials`,keys:[`secret`]}],"team-b":[{name:`snapshot-credentials`,keys:[`access`]}]}}},m={name:`Secrets not known`,args:{secretsUnread:[`CamundaCluster`]}},h=[`ClusterPreset`,`AMissingSecretKey`,`SecretsNotKnown`],f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{ name: "Cluster preset" }`,...f.parameters?.docs?.source}}},p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{
  name: "A missing Secret key",
  args: {
    draft: {
      description: "",
      body: {
        ...medium.spec.cluster,
        auth: {
          clientSecretRef: { name: "snapshot-credentials", key: "secret" },
        },
      },
    },
    secrets: {
      "team-a": [{ name: "snapshot-credentials", keys: ["secret"] }],
      "team-b": [{ name: "snapshot-credentials", keys: ["access"] }],
    },
  },
}`,...p.parameters?.docs?.source}}},m.parameters={...m.parameters,docs:{...m.parameters?.docs,source:{originalSource:`{
  name: "Secrets not known",
  args: { secretsUnread: ["CamundaCluster"] },
}`,...m.parameters?.docs?.source}}}})))()}g();export{p as AMissingSecretKey,f as ClusterPreset,m as SecretsNotKnown,h as __namedExportsOrder,d as default};