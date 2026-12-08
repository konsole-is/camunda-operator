import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{n as r,t as i}from"./fixtures-CfeChFvH.js";import{i as a,n as o,r as s,t as c}from"./images-panel-e7oH1Ct5.js";var l,u,d,f,p,m;function h(){return(h=e((()=>{n(),r(),s(),o(),t(),{fn:l}=__STORYBOOK_MODULE_TEST__,u={title:`setup/releases/ImagesPanel`,component:c,args:{rows:a({version:`8.9.0`,connectors:{version:`8.9.7`}},i),minor:`8.9`,onPin:l()}},d={name:`Defaults for 8.9`},f={name:`Pinned images`,args:{pinned:{camunda:`registry.example.com/camunda/camunda:8.9.0-patched`,connectors:`registry.example.com/camunda/connectors-bundle:8.9.7`}}},p={name:`Minor not in the table`,args:{rows:void 0,minor:`8.10`}},m=[`DefaultsFor89`,`PinnedImages`,`MinorNotInTheTable`],d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{ name: "Defaults for 8.9" }`,...d.parameters?.docs?.source}}},f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "Pinned images",
  args: {
    pinned: {
      camunda: "registry.example.com/camunda/camunda:8.9.0-patched",
      connectors: "registry.example.com/camunda/connectors-bundle:8.9.7",
    },
  },
}`,...f.parameters?.docs?.source}}},p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{
  name: "Minor not in the table",
  args: { rows: undefined, minor: "8.10" },
}`,...p.parameters?.docs?.source}}}})))()}h();export{d as DefaultsFor89,p as MinorNotInTheTable,f as PinnedImages,m as __namedExportsOrder,u as default};