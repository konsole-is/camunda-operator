import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{n as r,t as i}from"./diff-BLIgMNCc.js";import{n as a,t as o}from"./review-panel-n4iX2AMH.js";var s,c,l,u;function d(){return(d=e((()=>{n(),a(),i(),t(),{fn:s}=__STORYBOOK_MODULE_TEST__,c={title:`cluster/ReviewPanel`,component:o,args:{onConfirm:s()}},l={name:`Typed confirm`,args:{lines:r({spec:{cluster:{zeebe:{replicas:3}}}},{spec:{cluster:{zeebe:{replicas:5}}}}),mode:`direct`,confirmLabel:`Change anyway`,danger:!0,typed:`orders`,effects:[`Broker pods restart.`]}},u=[`TypedConfirm`],l.parameters={...l.parameters,docs:{...l.parameters?.docs,source:{originalSource:`{
  name: "Typed confirm",
  args: {
    lines: objectDiff(
      { spec: { cluster: { zeebe: { replicas: 3 } } } },
      { spec: { cluster: { zeebe: { replicas: 5 } } } },
    ),
    mode: "direct",
    confirmLabel: "Change anyway",
    danger: true,
    typed: "orders",
    effects: ["Broker pods restart."],
  },
}`,...l.parameters?.docs?.source}}}})))()}d();export{l as TypedConfirm,u as __namedExportsOrder,c as default};