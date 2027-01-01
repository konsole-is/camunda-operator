import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./fixtures-CkTj1DJN.js";import{a,i,n as r,t as o}from"./impact-preview-Dk0KuVsn.js";function s(n){let e=structuredClone(l.spec);return n(e.cluster),e}var c,l,u,d,f,p,m,h,g,_;function v(){return(v=n((()=>{t(),i(),r(),c=e(),l=c.clusterPresets[0],u=n=>a({kind:`CamundaClusterPreset`,name:`medium`,before:l.spec,after:n,sources:c}),d={title:`setup/presets/ImpactPreview`,component:o,args:{impact:u(s(n=>{n.zeebe={...n.zeebe,replicas:5}}))}},f={name:`Pods roll`},p={name:`Connectors restart`,args:{impact:a({kind:`CamundaClusterPreset`,name:`medium`,before:l.spec,after:s(n=>{n.auth={basic:{...n.auth?.basic,passwordRotation:`2026-11-15T10:42Z`}}}),sources:{...c,clusters:c.clusters.map(n=>({...n,spec:{...n.spec,connectors:{enabled:!0}}}))}})}},m={name:`Unchanged`,args:{impact:u(l.spec)}},h={name:`The two storage rules`,args:{impact:u(s(n=>{n.zeebe={...n.zeebe,storageSize:`16Gi`,storageClassName:`gp3`}}))}},g={name:`Users that cannot be read`,args:{impact:a({kind:`CamundaClusterPreset`,name:`medium`,before:l.spec,after:l.spec,sources:c,unread:[`CamundaCluster`]})}},_=[`PodsRoll`,`ConnectorsRestart`,`Unchanged`,`TheTwoStorageRules`,`UsersNotRead`],f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{ name: "Pods roll" }`,...f.parameters?.docs?.source}}},p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{
  name: "Connectors restart",
  args: {
    impact: presetImpact({
      kind: "CamundaClusterPreset",
      name: "medium",
      before: medium.spec,
      after: after((c) => {
        c.auth = {
          basic: { ...c.auth?.basic, passwordRotation: "2026-11-15T10:42Z" },
        };
      }),
      sources: {
        ...sources,
        clusters: sources.clusters.map((c) => ({
          ...c,
          spec: { ...c.spec, connectors: { enabled: true } },
        })),
      },
    }),
  },
}`,...p.parameters?.docs?.source}}},m.parameters={...m.parameters,docs:{...m.parameters?.docs,source:{originalSource:`{
  name: "Unchanged",
  args: { impact: cluster(medium.spec) },
}`,...m.parameters?.docs?.source}}},h.parameters={...h.parameters,docs:{...h.parameters?.docs,source:{originalSource:`{
  name: "The two storage rules",
  args: {
    impact: cluster(
      after((c) => {
        c.zeebe = { ...c.zeebe, storageSize: "16Gi", storageClassName: "gp3" };
      }),
    ),
  },
}`,...h.parameters?.docs?.source}}},g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{
  name: "Users that cannot be read",
  args: {
    impact: presetImpact({
      kind: "CamundaClusterPreset",
      name: "medium",
      before: medium.spec,
      after: medium.spec,
      sources,
      unread: ["CamundaCluster"],
    }),
  },
}`,...g.parameters?.docs?.source}}}})))()}v();export{p as ConnectorsRestart,f as PodsRoll,h as TheTwoStorageRules,m as Unchanged,g as UsersNotRead,_ as __namedExportsOrder,d as default};