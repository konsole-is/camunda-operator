import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{n as r,t as i}from"./diff-BpAic7pv.js";import{n as a,t as o}from"./review-panel-CzYMPdH2.js";var s,c,l,u;function d(){return(d=n((()=>{t(),a(),i(),e(),{fn:s}=__STORYBOOK_MODULE_TEST__,c={title:`cluster/ReviewPanel`,component:o,args:{onConfirm:s()}},l={name:`Typed confirm`,args:{lines:r({spec:{cluster:{zeebe:{replicas:3}}}},{spec:{cluster:{zeebe:{replicas:5}}}}),mode:`direct`,confirmLabel:`Change anyway`,danger:!0,typed:`orders`,effects:[`Broker pods restart.`]}},u=[`TypedConfirm`],l.parameters={...l.parameters,docs:{...l.parameters?.docs,source:{originalSource:`{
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