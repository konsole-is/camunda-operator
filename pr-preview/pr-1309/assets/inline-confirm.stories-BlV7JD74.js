import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{n as r,t as i}from"./inline-confirm-DHGDyZTV.js";var a,o,s,c,l;function u(){return(u=e((()=>{n(),r(),t(),{fn:a}=__STORYBOOK_MODULE_TEST__,o={title:`fleet/InlineConfirm`,component:i,args:{triggerLabel:`Delete backup`,confirmLabel:`Delete`,goes:[`The stored artifacts of the backup`],onConfirm:a()}},s={name:`Closed`},c={name:`Open`,args:{defaultOpen:!0,stays:[`The other backups of orders`,`The schedule, which prunes its own backups`]}},l=[`Closed`,`Open`],s.parameters={...s.parameters,docs:{...s.parameters?.docs,source:{originalSource:`{ name: "Closed" }`,...s.parameters?.docs?.source}}},c.parameters={...c.parameters,docs:{...c.parameters?.docs,source:{originalSource:`{
  name: "Open",
  args: {
    defaultOpen: true,
    stays: [
      "The other backups of orders",
      "The schedule, which prunes its own backups",
    ],
  },
}`,...c.parameters?.docs?.source}}}})))()}u();export{s as Closed,c as Open,l as __namedExportsOrder,o as default};