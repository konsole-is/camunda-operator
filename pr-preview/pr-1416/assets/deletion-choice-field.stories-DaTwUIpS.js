import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{t as r}from"./react-CZ2p1054.js";import{t as i}from"./jsx-runtime-CGaD2xCj.js";import{a,n as o}from"./deletion-choice-B3Ik7uYf.js";function s(n){let[e,t]=(0,l.useState)(n.choice.policy);return(0,c.jsx)(o,{...n,choice:{...n.choice,policy:e},onChange:e=>{n.onChange(e),t(e)}})}var c,l,u,d,f,p,m;function h(){return(h=n((()=>{t(),c=i(),l=r(),a(),e(),{fn:u}=__STORYBOOK_MODULE_TEST__,d={title:`fleet/DeletionChoiceField`,component:o,args:{subject:`cluster`,onChange:u()},decorators:[n=>(0,c.jsx)(`div`,{className:`max-w-3xl`,children:(0,c.jsx)(n,{})})],render:n=>(0,c.jsx)(s,{...n},JSON.stringify(n.choice))},f={name:`Deletion choice with Keep refused`,args:{choice:{defaultPolicy:`Orphan`,keepAllowed:!1,alwaysDeleted:[{section:`backup-storage`,label:`Archive bucket (Backup storage)`},{section:`access`,label:`Gateway (Access)`}],policy:`Delete`}}},p={name:`Deletion choice with a missing registration`,args:{choice:{defaultPolicy:`Delete`,keepAllowed:!1,alwaysDeleted:[],missing:[{section:`access`,label:`gateway-access (Access)`}],policy:`Delete`}}},m=[`DeletionChoiceWithKeepRefused`,`DeletionChoiceWithMissingRegistration`],f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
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