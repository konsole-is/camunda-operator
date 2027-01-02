import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{n as r,t as o}from"./review-panel-CMEjHLRf.js";import{c,i}from"./fixtures-TeVZ5W2u.js";var s,a,l,u,d,f;function p(){return(p=n((()=>{t(),i(),r(),e(),{fn:s}=__STORYBOOK_MODULE_TEST__,a={title:`fleet/ReviewPanel`,component:o,args:{lines:c,mode:`direct`,confirmLabel:`Change the claim`,effects:[`Zeebe gets two more brokers.`],onConfirm:s()}},l={name:`Direct mode`,args:{effects:[`Zeebe gets two more brokers.`,`The partitions move to the new brokers.`]}},u={name:`Git mode`,args:{mode:`git`}},d={name:`With caution`,args:{danger:!0,confirmLabel:`Change anyway`,caution:`A backup of orders runs now. The rollout makes it fail. A backup that starts after the change waits until the rollout is done.`}},f=[`DirectMode`,`GitMode`,`WithCaution`],l.parameters={...l.parameters,docs:{...l.parameters?.docs,source:{originalSource:`{
  name: "Direct mode",
  args: {
    effects: [
      "Zeebe gets two more brokers.",
      "The partitions move to the new brokers.",
    ],
  },
}`,...l.parameters?.docs?.source}}},u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{ name: "Git mode", args: { mode: "git" } }`,...u.parameters?.docs?.source}}},d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{
  name: "With caution",
  args: {
    danger: true,
    confirmLabel: "Change anyway",
    caution:
      "A backup of orders runs now. The rollout makes it fail. A backup that starts after the change waits until the rollout is done.",
  },
}`,...d.parameters?.docs?.source}}}})))()}p();export{l as DirectMode,u as GitMode,d as WithCaution,f as __namedExportsOrder,a as default};