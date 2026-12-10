import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./jsx-runtime-CndCZlyt.js";import{n as i,t as a}from"./checkbox-BLCUlCkF.js";var o,s,c,l,u,d;function f(){return(f=e((()=>{n(),o=r(),i(),t(),{fn:s}=__STORYBOOK_MODULE_TEST__,c={title:`ui/Checkbox`,component:a,args:{onCheckedChange:s()}},l={name:`Checked`,args:{defaultChecked:!0},render:e=>(0,o.jsxs)(`label`,{className:`flex items-center gap-2`,children:[(0,o.jsx)(a,{...e}),` Keep the resources`]})},u={name:`Unchecked`,render:e=>(0,o.jsxs)(`label`,{className:`flex items-center gap-2`,children:[(0,o.jsx)(a,{...e}),` Delete the backups`]})},d=[`Checked`,`Unchecked`],l.parameters={...l.parameters,docs:{...l.parameters?.docs,source:{originalSource:`{
  name: "Checked",
  args: { defaultChecked: true },
  render: (args) => (
    <label className="flex items-center gap-2">
      <Checkbox {...args} /> Keep the resources
    </label>
  ),
}`,...l.parameters?.docs?.source}}},u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{
  name: "Unchecked",
  render: (args) => (
    <label className="flex items-center gap-2">
      <Checkbox {...args} /> Delete the backups
    </label>
  ),
}`,...u.parameters?.docs?.source}}}})))()}f();export{l as Checked,u as Unchecked,d as __namedExportsOrder,c as default};