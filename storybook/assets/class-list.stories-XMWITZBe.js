import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{i as t,r as n}from"./class-view-C45G-rYB.js";import{i as r,t as i}from"./kinds-DU948QE0.js";import{i as a,n as o}from"./fixtures-vg3Atmey.js";import{n as s,t as c}from"./class-list-3r2ygP-C.js";var l,u,d,f,p,m,h;function g(){return(g=e((()=>{t(),r(),s(),a(),l=o(),u=l.classes.map(e=>n(e,l.servers)),d={title:`setup/database-classes/ClassList`,component:c,args:{kind:i,rows:u,errors:[]}},f={name:`An accepted class, a refused class, and a class without a controller`},p={name:`No class`,args:{rows:[]}},m={name:`The list of servers cannot be read`,args:{errors:[{kind:`DatabaseServer`,message:`databaseservers is forbidden`}]}},h=[`Classes`,`NoClass`,`ServersNotRead`],f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "An accepted class, a refused class, and a class without a controller",
}`,...f.parameters?.docs?.source}}},p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{ name: "No class", args: { rows: [] } }`,...p.parameters?.docs?.source}}},m.parameters={...m.parameters,docs:{...m.parameters?.docs,source:{originalSource:`{
  name: "The list of servers cannot be read",
  args: {
    errors: [
      { kind: "DatabaseServer", message: "databaseservers is forbidden" },
    ],
  },
}`,...m.parameters?.docs?.source}}}})))()}g();export{f as Classes,p as NoClass,m as ServersNotRead,h as __namedExportsOrder,d as default};