import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./react-DZrhAQ_7.js";import{t as i}from"./jsx-runtime-CndCZlyt.js";import{_ as a,a as o,g as s,t as c}from"./draft-DLdZyagb.js";import{t as l}from"./session-CVVRxIjn.js";import{n as u,t as d}from"./attachment-fields-BBeLKhPk.js";import{n as f,t as p}from"./wizard-stepper-CYlOkwiA.js";function m({value:e,summary:t,managementAuthConfigs:n,lock:r,set:i,reset:a,invalid:o,unread:s}){return(0,h.jsx)(d,{value:e,set:i,reset:a,invalid:o,context:{secondaryStorage:t.secondaryStorageType,backupStorage:t.backupStorage!==void 0,managementAuthConfigs:n,lock:r,errors:[],pending:0,lockedUrl:t.optimizeUrl?`Known once the access option is ready`:`None: the access option gives no Optimize URL`,unread:s}})}var h;function g(){return(g=e((()=>{h=i(),u()})))()}function _({initial:e,access:t,...n}){let[r,i]=(0,y.useState)({spec:{attachments:e}});return(0,v.jsx)(p,{steps:[...c],current:`attachments`,children:(0,v.jsx)(m,{...n,value:r.spec?.attachments,lock:e=>{let n=e.at(-1);return t&&n&&`field`in n&&n.field===`externalUrl`?x:void 0},set:(e,t)=>{n.set(e,t),i(n=>s(n,e,t))},reset:e=>{n.reset(e),i(t=>a(t,e))}})})}var v,y,b,x,S,C,w,T,E,D,O,k;function A(){return(A=e((()=>{n(),v=i(),y=r(),f(),o(),l(),g(),t(),{fn:b}=__STORYBOOK_MODULE_TEST__,x={reason:`filled`,section:`access`,sectionLabel:`Access`},S=(e={})=>({secondaryStorageType:`elasticsearch`,backupStorage:{section:`backup-storage`,registration:`bucket`},optimizeUrl:!1,slots:[],picks:[],...e}),C={title:`create/ClusterAttachmentsStep`,component:_,args:{initial:void 0,access:!1,summary:S(),managementAuthConfigs:[`central`,`keycloak`],set:b(),reset:b(),invalid:b()},render:e=>(0,v.jsx)(_,{...e},JSON.stringify(e))},w={name:`Optimize with access`,args:{initial:{optimize:{managementAuthConfigRef:`central`}},access:!0,summary:S({optimizeUrl:!0})}},T={name:`Optimize without access`,args:{initial:{optimize:{managementAuthConfigRef:`central`,externalUrl:`https://optimize.orders.example.com`},backupSchedule:{schedule:`0 2 * * *`,retained:{completed:7,failed:2}}}}},E={name:`PostgreSQL secondary storage`,args:{summary:S({secondaryStorageType:`rdbms`})}},D={name:`No ManagementAuthConfig`,args:{managementAuthConfigs:[]}},O={name:`Schedule without backup storage`,args:{summary:S({backupStorage:void 0})}},k=[`OptimizeWithAccess`,`OptimizeWithoutAccess`,`PostgreSQLSecondaryStorage`,`NoManagementAuthConfig`,`ScheduleWithoutBackupStorage`],w.parameters={...w.parameters,docs:{...w.parameters?.docs,source:{originalSource:`{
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