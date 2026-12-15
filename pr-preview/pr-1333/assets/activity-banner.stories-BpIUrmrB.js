import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{r,t as i}from"./banners-BMhFapWh.js";var a,o,s,c,l;function u(){return(u=e((()=>{n(),r(),t(),{fn:a}=__STORYBOOK_MODULE_TEST__,o={title:`cluster/ActivityBanner`,component:i,args:{backupsHref:`?tab=backups`,onOpenBackups:a()}},s={name:`Backup running`,args:{backup:{kind:`LogicalBackupRDBMS`,namespace:`team-a`,name:`nightly-1`}}},c={name:`Point-in-time restore running`,args:{restore:{kind:`PointInTimeRestore`,namespace:`team-a`,name:`before-incident`}}},l=[`BackupRunning`,`PointInTimeRestoreRunning`],s.parameters={...s.parameters,docs:{...s.parameters?.docs,source:{originalSource:`{
  name: "Backup running",
  args: {
    backup: {
      kind: "LogicalBackupRDBMS",
      namespace: "team-a",
      name: "nightly-1",
    },
  },
}`,...s.parameters?.docs?.source}}},c.parameters={...c.parameters,docs:{...c.parameters?.docs,source:{originalSource:`{
  name: "Point-in-time restore running",
  args: {
    restore: {
      kind: "PointInTimeRestore",
      namespace: "team-a",
      name: "before-incident",
    },
  },
}`,...c.parameters?.docs?.source}}}})))()}u();export{s as BackupRunning,c as PointInTimeRestoreRunning,l as __namedExportsOrder,o as default};