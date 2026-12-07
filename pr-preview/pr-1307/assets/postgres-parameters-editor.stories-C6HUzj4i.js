import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./react-DZrhAQ_7.js";import{t as n}from"./jsx-runtime-CndCZlyt.js";import{n as r,t as i}from"./postgres-parameters-editor-C25DraTq.js";var a,o,s,c,l,u,d,f;function p(){return(p=e((()=>{a=n(),o=t(),r(),{fn:s}=__STORYBOOK_MODULE_TEST__,c={title:`fleet/PostgresParametersEditor`,component:i,args:{rows:[],onChange:s()},render:function(e){let[t,n]=(0,o.useState)([...e.rows]);return(0,a.jsx)(i,{...e,rows:t,onChange:t=>{n(t),e.onChange(t)}})}},l={name:`No parameters`},u={name:`Parameters`,args:{rows:[{name:`max_connections`,value:`200`},{name:`pg_stat_statements.max`,value:`10000`},{name:`work_mem`,value:`16MB`}]}},d={name:`Refused rows`,args:{rows:[{name:`wal_level`,value:`minimal`},{name:`PORT`,value:`5433`},{name:`cnpg.x`,value:`1`},{name:`log_line_prefix`,value:`a
b`},{name:`work_mem`,value:`16MB`},{name:`work_mem`,value:`32MB`}]}},f=[`Empty`,`Set`,`Refused`],l.parameters={...l.parameters,docs:{...l.parameters?.docs,source:{originalSource:`{
  name: "No parameters"
}`,...l.parameters?.docs?.source}}},u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{
  name: "Parameters",
  args: {
    rows: [{
      name: "max_connections",
      value: "200"
    }, {
      name: "pg_stat_statements.max",
      value: "10000"
    }, {
      name: "work_mem",
      value: "16MB"
    }]
  }
}`,...u.parameters?.docs?.source}}},d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{
  name: "Refused rows",
  args: {
    rows: [{
      name: "wal_level",
      value: "minimal"
    }, {
      name: "PORT",
      value: "5433"
    }, {
      name: "cnpg.x",
      value: "1"
    }, {
      name: "log_line_prefix",
      value: "a\\nb"
    }, {
      name: "work_mem",
      value: "16MB"
    }, {
      name: "work_mem",
      value: "32MB"
    }]
  }
}`,...d.parameters?.docs?.source}}}})))()}p();export{l as Empty,d as Refused,u as Set,f as __namedExportsOrder,c as default};