import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{r as t,t as n}from"./impact-line-CJ_ArlVf.js";var r,i,a,o;function s(){return(s=e((()=>{t(),r={kind:`CamundaClusterClaim`,namespace:`team-a`,name:`orders`},i={title:`setup/environments/ImpactLine`,component:n},a={name:`Warnings`,args:{impact:{clusters:2,planes:1,warnings:[{claim:r,kind:`CamundaRelease`,name:`8.9.22`,removed:!0},{claim:{...r,name:`billing`},kind:`CamundaClusterPreset`,name:`large`,removed:!0},{claim:{...r,name:`search`},kind:`CamundaRelease`,name:`8.9.23`,followsDefault:!0},{claim:{...r,name:`search`},kind:`ElasticsearchClusterPreset`,name:`es-small`,removed:!0}]}}},o=[`Warnings`],a.parameters={...a.parameters,docs:{...a.parameters?.docs,source:{originalSource:`{
  name: "Warnings",
  args: {
    impact: {
      clusters: 2,
      planes: 1,
      warnings: [
        {
          claim: orders,
          kind: "CamundaRelease",
          name: "8.9.22",
          removed: true,
        },
        {
          claim: { ...orders, name: "billing" },
          kind: "CamundaClusterPreset",
          name: "large",
          removed: true,
        },
        {
          claim: { ...orders, name: "search" },
          kind: "CamundaRelease",
          name: "8.9.23",
          followsDefault: true,
        },
        {
          claim: { ...orders, name: "search" },
          kind: "ElasticsearchClusterPreset",
          name: "es-small",
          removed: true,
        },
      ],
    },
  },
}`,...a.parameters?.docs?.source}}}})))()}s();export{a as Warnings,o as __namedExportsOrder,i as default};