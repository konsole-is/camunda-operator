import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{t as r}from"./react-CZ2p1054.js";import{t as i}from"./jsx-runtime-CGaD2xCj.js";import{n as a,t as o}from"./postgres-parameters-editor-CyApDPuP.js";var s,c,l,u,d,f,p,m;function h(){return(h=n((()=>{t(),s=i(),c=r(),a(),e(),{fn:l}=__STORYBOOK_MODULE_TEST__,u={title:`fleet/PostgresParametersEditor`,component:o,args:{rows:[],onChange:l()},render:function(n){let[e,t]=(0,c.useState)([...n.rows]);return(0,s.jsx)(o,{...n,rows:e,onChange:e=>{t(e),n.onChange(e)}})}},d={name:`No parameters`},f={name:`Parameters`,args:{rows:[{name:`max_connections`,value:`200`},{name:`pg_stat_statements.max`,value:`10000`},{name:`work_mem`,value:`16MB`}]}},p={name:`Refused rows`,args:{rows:[{name:`wal_level`,value:`minimal`},{name:`PORT`,value:`5433`},{name:`cnpg.x`,value:`1`},{name:`log_line_prefix`,value:`a
b`},{name:`work_mem`,value:`16MB`},{name:`work_mem`,value:`32MB`}]}},m=[`Empty`,`Set`,`Refused`],d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{ name: "No parameters" }`,...d.parameters?.docs?.source}}},f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "Parameters",
  args: {
    rows: [
      { name: "max_connections", value: "200" },
      { name: "pg_stat_statements.max", value: "10000" },
      { name: "work_mem", value: "16MB" },
    ],
  },
}`,...f.parameters?.docs?.source}}},p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{
  name: "Refused rows",
  args: {
    rows: [
      { name: "wal_level", value: "minimal" },
      { name: "PORT", value: "5433" },
      { name: "cnpg.x", value: "1" },
      { name: "log_line_prefix", value: "a\\nb" },
      { name: "work_mem", value: "16MB" },
      { name: "work_mem", value: "32MB" },
    ],
  },
}`,...p.parameters?.docs?.source}}}})))()}h();export{d as Empty,p as Refused,f as Set,m as __namedExportsOrder,u as default};