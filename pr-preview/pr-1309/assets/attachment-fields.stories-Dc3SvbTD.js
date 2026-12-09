import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./react-DZrhAQ_7.js";import{t as i}from"./jsx-runtime-CndCZlyt.js";import{_ as a,g as o}from"./draft-DX2YrP4u.js";import{t as s}from"./session-Baejds8S.js";import{n as c,t as l}from"./attachment-fields-GCvsp1Jk.js";function u(e){let[t,n]=(0,f.useState)({spec:{attachments:e.value}});return(0,d.jsx)(l,{...e,value:t.spec?.attachments,set:(t,r)=>{e.set(t,r),n(e=>o(e,t,r))},reset:t=>{e.reset(t),n(e=>a(e,t))}})}var d,f,p,m,h,g,_,v,y,b;function x(){return(x=e((()=>{n(),d=i(),f=r(),s(),c(),t(),{fn:p}=__STORYBOOK_MODULE_TEST__,m={reason:`filled`,section:`access`,sectionLabel:`Access`},h=e=>{let t=e.at(-1);return t&&`field`in t&&t.field===`externalUrl`?m:void 0},g={title:`cluster/AttachmentFields`,component:l,args:{value:void 0,set:p(),reset:p(),invalid:p(),context:{secondaryStorage:`elasticsearch`,backupStorage:!0,managementAuthConfigs:[`central`,`keycloak`],lock:()=>void 0,errors:[],pending:0}},decorators:[e=>(0,d.jsx)(`div`,{className:`max-w-3xl`,children:(0,d.jsx)(e,{})})],render:e=>(0,d.jsx)(u,{...e},JSON.stringify(e.value))},_={name:`Both on`,args:{value:{optimize:{managementAuthConfigRef:`central`,externalUrl:`https://optimize.orders.example.com`},backupSchedule:{schedule:`0 2 * * *`,retained:{completed:7,failed:2}}}}},v={name:`Locked URL`,args:{value:{optimize:{managementAuthConfigRef:`central`}},context:{...g.args.context,lock:h,lockedUrl:`https://optimize.orders.team-a.example.com`}}},y={name:`Cannot attach`,args:{context:{...g.args.context,secondaryStorage:`rdbms`,backupStorage:!1}}},b=[`BothOn`,`LockedUrl`,`CannotAttach`],_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
  name: "Both on",
  args: {
    value: {
      optimize: {
        managementAuthConfigRef: "central",
        externalUrl: "https://optimize.orders.example.com",
      },
      backupSchedule: {
        schedule: "0 2 * * *",
        retained: { completed: 7, failed: 2 },
      },
    },
  },
}`,..._.parameters?.docs?.source}}},v.parameters={...v.parameters,docs:{...v.parameters?.docs,source:{originalSource:`{
  name: "Locked URL",
  args: {
    value: { optimize: { managementAuthConfigRef: "central" } },
    context: {
      ...meta.args.context,
      lock: urlLock,
      lockedUrl: "https://optimize.orders.team-a.example.com",
    },
  },
}`,...v.parameters?.docs?.source}}},y.parameters={...y.parameters,docs:{...y.parameters?.docs,source:{originalSource:`{
  name: "Cannot attach",
  args: {
    context: {
      ...meta.args.context,
      secondaryStorage: "rdbms",
      backupStorage: false,
    },
  },
}`,...y.parameters?.docs?.source}}}})))()}x();export{_ as BothOn,y as CannotAttach,v as LockedUrl,b as __namedExportsOrder,g as default};