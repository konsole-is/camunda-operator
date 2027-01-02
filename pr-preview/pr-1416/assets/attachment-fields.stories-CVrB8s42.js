import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-JFDTvmPg.js";import{t as r}from"./react-CZ2p1054.js";import{t as i}from"./jsx-runtime-CGaD2xCj.js";import{_,g}from"./draft-BOir9tLu.js";import{t as s}from"./session-CReWZiGR.js";import{n as c,t as l}from"./attachment-fields-B6MoPvok.js";function u(n){let[e,t]=(0,f.useState)({spec:{attachments:n.value}});return(0,d.jsx)(l,{...n,value:e.spec?.attachments,set:(e,r)=>{n.set(e,r),t(n=>g(n,e,r))},reset:e=>{n.reset(e),t(n=>_(n,e))}})}var d,f,p,m,h,o,a,v,y,b;function x(){return(x=n((()=>{t(),d=i(),f=r(),s(),c(),e(),{fn:p}=__STORYBOOK_MODULE_TEST__,m={reason:`filled`,section:`access`,sectionLabel:`Access`},h=n=>{let e=n.at(-1);return e&&`field`in e&&e.field===`externalUrl`?m:void 0},o={title:`cluster/AttachmentFields`,component:l,args:{value:void 0,set:p(),reset:p(),invalid:p(),context:{secondaryStorage:`search`,backupStorage:!0,managementAuthConfigs:[`central`,`keycloak`],lock:()=>void 0,errors:[],pending:0}},decorators:[n=>(0,d.jsx)(`div`,{className:`max-w-3xl`,children:(0,d.jsx)(n,{})})],render:n=>(0,d.jsx)(u,{...n},JSON.stringify(n.value))},a={name:`Both on`,args:{value:{optimize:{managementAuthConfigRef:`central`,externalUrl:`https://optimize.orders.example.com`},backupSchedule:{schedule:`0 2 * * *`,retained:{completed:7,failed:2}}}}},v={name:`Locked URL`,args:{value:{optimize:{managementAuthConfigRef:`central`}},context:{...o.args.context,lock:h,lockedUrl:`https://optimize.orders.team-a.example.com`}}},y={name:`Cannot attach`,args:{context:{...o.args.context,secondaryStorage:`rdbms`,backupStorage:!1}}},b=[`BothOn`,`LockedUrl`,`CannotAttach`],a.parameters={...a.parameters,docs:{...a.parameters?.docs,source:{originalSource:`{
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
}`,...a.parameters?.docs?.source}}},v.parameters={...v.parameters,docs:{...v.parameters?.docs,source:{originalSource:`{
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
}`,...y.parameters?.docs?.source}}}})))()}x();export{a as BothOn,y as CannotAttach,v as LockedUrl,b as __namedExportsOrder,o as default};