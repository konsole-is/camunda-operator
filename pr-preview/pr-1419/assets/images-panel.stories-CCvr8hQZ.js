import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{n as s,t as a}from"./fixtures-yafM6C8a.js";import{i,n as o,r,t as c}from"./images-panel-7OFqnXoW.js";var l,u,d,f,p,m;function h(){return(h=n((()=>{t(),s(),r(),o(),e(),{fn:l}=__STORYBOOK_MODULE_TEST__,u={title:`setup/releases/ImagesPanel`,component:c,args:{rows:i({version:`8.9.0`,connectors:{version:`8.9.7`}},a),minor:`8.9`,onPin:l()}},d={name:`Defaults for 8.9`},f={name:`Pinned images`,args:{pinned:{camunda:`registry.example.com/camunda/camunda:8.9.0-patched`,connectors:`registry.example.com/camunda/connectors-bundle:8.9.7`}}},p={name:`Minor not in the table`,args:{rows:void 0,minor:`8.10`}},m=[`DefaultsFor89`,`PinnedImages`,`MinorNotInTheTable`],d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{ name: "Defaults for 8.9" }`,...d.parameters?.docs?.source}}},f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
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