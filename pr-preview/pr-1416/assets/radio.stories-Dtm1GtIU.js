import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{t as r}from"./jsx-runtime-CGaD2xCj.js";import{n as i,t as a}from"./radio-9zopCj5f.js";var o,s,c,l,u,d;function f(){return(f=n((()=>{t(),o=r(),i(),e(),{fn:s}=__STORYBOOK_MODULE_TEST__,c={title:`ui/Radio`,component:a,args:{onChange:s(),name:`deletion`}},l={name:`Group`,render:n=>(0,o.jsxs)(`fieldset`,{className:`flex flex-col gap-2`,children:[(0,o.jsx)(`legend`,{className:`mb-1 text-sm font-medium`,children:`When the cluster is deleted`}),(0,o.jsxs)(`label`,{className:`flex items-center gap-2`,children:[(0,o.jsx)(a,{...n,value:`keep`,defaultChecked:!0}),` Keep the resources`]}),(0,o.jsxs)(`label`,{className:`flex items-center gap-2`,children:[(0,o.jsx)(a,{...n,value:`delete`}),` Delete the resources`]})]})},u={name:`Disabled`,render:n=>(0,o.jsxs)(`label`,{className:`flex items-center gap-2`,children:[(0,o.jsx)(a,{...n,disabled:!0}),` Keep the resources`]})},d=[`Group`,`Disabled`],l.parameters={...l.parameters,docs:{...l.parameters?.docs,source:{originalSource:`{
  name: "Group",
  render: (args) => (
    <fieldset className="flex flex-col gap-2">
      <legend className="mb-1 text-sm font-medium">
        When the cluster is deleted
      </legend>
      <label className="flex items-center gap-2">
        <Radio {...args} value="keep" defaultChecked /> Keep the resources
      </label>
      <label className="flex items-center gap-2">
        <Radio {...args} value="delete" /> Delete the resources
      </label>
    </fieldset>
  ),
}`,...l.parameters?.docs?.source}}},u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{
  name: "Disabled",
  render: (args) => (
    <label className="flex items-center gap-2">
      <Radio {...args} disabled /> Keep the resources
    </label>
  ),
}`,...u.parameters?.docs?.source}}}})))()}f();export{u as Disabled,l as Group,d as __namedExportsOrder,c as default};