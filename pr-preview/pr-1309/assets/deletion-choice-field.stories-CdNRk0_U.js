import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./react-DZrhAQ_7.js";import{t as i}from"./jsx-runtime-CndCZlyt.js";import{a,n as o}from"./deletion-choice-DIpBxOkw.js";function s(e){let[t,n]=(0,l.useState)(e.choice.policy);return(0,c.jsx)(o,{...e,choice:{...e.choice,policy:t},onChange:t=>{e.onChange(t),n(t)}})}var c,l,u,d,f,p,m;function h(){return(h=e((()=>{n(),c=i(),l=r(),a(),t(),{fn:u}=__STORYBOOK_MODULE_TEST__,d={title:`fleet/DeletionChoiceField`,component:o,args:{subject:`cluster`,onChange:u()},decorators:[e=>(0,c.jsx)(`div`,{className:`max-w-3xl`,children:(0,c.jsx)(e,{})})],render:e=>(0,c.jsx)(s,{...e},JSON.stringify(e.choice))},f={name:`Deletion choice with Keep refused`,args:{choice:{defaultPolicy:`Orphan`,keepAllowed:!1,alwaysDeleted:[{section:`backup-storage`,label:`Archive bucket (Backup storage)`},{section:`access`,label:`Gateway (Access)`}],policy:`Delete`}}},p={name:`Deletion choice with a missing registration`,args:{choice:{defaultPolicy:`Delete`,keepAllowed:!1,alwaysDeleted:[],missing:[{section:`access`,label:`gateway-access (Access)`}],policy:`Delete`}}},m=[`DeletionChoiceWithKeepRefused`,`DeletionChoiceWithMissingRegistration`],f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "Deletion choice with Keep refused",
  args: {
    choice: {
      defaultPolicy: "Orphan",
      keepAllowed: false,
      alwaysDeleted: [
        {
          section: "backup-storage",
          label: "Archive bucket (Backup storage)",
        },
        { section: "access", label: "Gateway (Access)" },
      ],
      policy: "Delete",
    },
  },
}`,...f.parameters?.docs?.source}}},p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{
  name: "Deletion choice with a missing registration",
  args: {
    choice: {
      defaultPolicy: "Delete",
      keepAllowed: false,
      alwaysDeleted: [],
      missing: [{ section: "access", label: "gateway-access (Access)" }],
      policy: "Delete",
    },
  },
}`,...p.parameters?.docs?.source}}}})))()}h();export{f as DeletionChoiceWithKeepRefused,p as DeletionChoiceWithMissingRegistration,m as __namedExportsOrder,d as default};