import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{t as r}from"./react-CZ2p1054.js";import{t as i}from"./jsx-runtime-CGaD2xCj.js";import{_,a,g,t as c}from"./draft-BRfQe6_d.js";import{t as l}from"./session-xilh9wN3.js";import{n as u,t as d}from"./attachment-fields-BNgPic12.js";import{n as f,t as p}from"./wizard-stepper-Dw-Bjqkr.js";function m({value:n,summary:e,managementAuthConfigs:t,lock:r,set:i,reset:_,invalid:a,unread:g}){return(0,h.jsx)(d,{value:n,set:i,reset:_,invalid:a,context:{secondaryStorage:e.secondaryStorageType,backupStorage:e.backupStorage!==void 0,managementAuthConfigs:t,lock:r,errors:[],pending:0,lockedUrl:e.optimizeUrl?`Known once the access option is ready`:`None: the access option gives no Optimize URL`,unread:g}})}var h;function s(){return(s=n((()=>{h=i(),u()})))()}function o({initial:n,access:e,...t}){let[r,i]=(0,y.useState)({spec:{attachments:n}});return(0,v.jsx)(p,{steps:[...c],current:`attachments`,children:(0,v.jsx)(m,{...t,value:r.spec?.attachments,lock:n=>{let t=n.at(-1);return e&&t&&`field`in t&&t.field===`externalUrl`?x:void 0},set:(n,e)=>{t.set(n,e),i(t=>g(t,n,e))},reset:n=>{t.reset(n),i(e=>_(e,n))}})})}var v,y,b,x,S,C,w,T,E,D,O,k;function A(){return(A=n((()=>{t(),v=i(),y=r(),f(),a(),l(),s(),e(),{fn:b}=__STORYBOOK_MODULE_TEST__,x={reason:`filled`,section:`access`,sectionLabel:`Access`},S=(n={})=>({secondaryStorageType:`search`,backupStorage:{section:`backup-storage`,registration:`bucket`},optimizeUrl:!1,slots:[],picks:[],...n}),C={title:`create/ClusterAttachmentsStep`,component:o,args:{initial:void 0,access:!1,summary:S(),managementAuthConfigs:[`central`,`keycloak`],set:b(),reset:b(),invalid:b()},render:n=>(0,v.jsx)(o,{...n},JSON.stringify(n))},w={name:`Optimize with access`,args:{initial:{optimize:{managementAuthConfigRef:`central`}},access:!0,summary:S({optimizeUrl:!0})}},T={name:`Optimize without access`,args:{initial:{optimize:{managementAuthConfigRef:`central`,externalUrl:`https://optimize.orders.example.com`},backupSchedule:{schedule:`0 2 * * *`,retained:{completed:7,failed:2}}}}},E={name:`PostgreSQL secondary storage`,args:{summary:S({secondaryStorageType:`rdbms`})}},D={name:`No ManagementAuthConfig`,args:{managementAuthConfigs:[]}},O={name:`Schedule without backup storage`,args:{summary:S({backupStorage:void 0})}},k=[`OptimizeWithAccess`,`OptimizeWithoutAccess`,`PostgreSQLSecondaryStorage`,`NoManagementAuthConfig`,`ScheduleWithoutBackupStorage`],w.parameters={...w.parameters,docs:{...w.parameters?.docs,source:{originalSource:`{
  name: "Optimize with access",
  args: {
    initial: { optimize: { managementAuthConfigRef: "central" } },
    access: true,
    summary: summary({ optimizeUrl: true }),
  },
}`,...w.parameters?.docs?.source}}},T.parameters={...T.parameters,docs:{...T.parameters?.docs,source:{originalSource:`{
  name: "Optimize without access",
  args: {
    initial: {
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
}`,...T.parameters?.docs?.source}}},E.parameters={...E.parameters,docs:{...E.parameters?.docs,source:{originalSource:`{
  name: "PostgreSQL secondary storage",
  args: { summary: summary({ secondaryStorageType: "rdbms" }) },
}`,...E.parameters?.docs?.source}}},D.parameters={...D.parameters,docs:{...D.parameters?.docs,source:{originalSource:`{
  name: "No ManagementAuthConfig",
  args: { managementAuthConfigs: [] },
}`,...D.parameters?.docs?.source}}},O.parameters={...O.parameters,docs:{...O.parameters?.docs,source:{originalSource:`{
  name: "Schedule without backup storage",
  args: { summary: summary({ backupStorage: undefined }) },
}`,...O.parameters?.docs?.source}}}})))()}A();export{D as NoManagementAuthConfig,w as OptimizeWithAccess,T as OptimizeWithoutAccess,E as PostgreSQLSecondaryStorage,O as ScheduleWithoutBackupStorage,k as __namedExportsOrder,C as default};