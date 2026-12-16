import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./fixtures-acf4JBJ2.js";import{a as r,i,n as a,t as o}from"./impact-preview-5fy96qK9.js";function s(e){let t=structuredClone(l.spec);return e(t.cluster),t}var c,l,u,d,f,p,m,h,g,_;function v(){return(v=e((()=>{n(),i(),a(),c=t(),l=c.clusterPresets[0],u=e=>r({kind:`CamundaClusterPreset`,name:`medium`,before:l.spec,after:e,sources:c}),d={title:`setup/presets/ImpactPreview`,component:o,args:{impact:u(s(e=>{e.zeebe={...e.zeebe,replicas:5}}))}},f={name:`Pods roll`},p={name:`Connectors restart`,args:{impact:r({kind:`CamundaClusterPreset`,name:`medium`,before:l.spec,after:s(e=>{e.auth={basic:{...e.auth?.basic,passwordRotation:`2026-11-15T10:42Z`}}}),sources:{...c,clusters:c.clusters.map(e=>({...e,spec:{...e.spec,connectors:{enabled:!0}}}))}})}},m={name:`Unchanged`,args:{impact:u(l.spec)}},h={name:`The two storage rules`,args:{impact:u(s(e=>{e.zeebe={...e.zeebe,storageSize:`16Gi`,storageClassName:`gp3`}}))}},g={name:`Users that cannot be read`,args:{impact:r({kind:`CamundaClusterPreset`,name:`medium`,before:l.spec,after:l.spec,sources:c,unread:[`CamundaCluster`]})}},_=[`PodsRoll`,`ConnectorsRestart`,`Unchanged`,`TheTwoStorageRules`,`UsersNotRead`],f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{ name: "Pods roll" }`,...f.parameters?.docs?.source}}},p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{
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