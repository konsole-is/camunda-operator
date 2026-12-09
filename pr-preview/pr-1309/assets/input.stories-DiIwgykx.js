import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./jsx-runtime-CndCZlyt.js";import{n as i,t as a}from"./input-DUDOYAIY.js";var o,s,c,l,u,d;function f(){return(f=e((()=>{n(),o=r(),i(),t(),{fn:s}=__STORYBOOK_MODULE_TEST__,c={title:`ui/Input`,component:a,args:{onChange:s()},decorators:[e=>(0,o.jsx)(`div`,{className:`flex max-w-sm flex-col gap-2`,children:(0,o.jsx)(e,{})})]},l={name:`Enabled`,args:{id:`story-name`,defaultValue:`orders`},render:e=>(0,o.jsxs)(o.Fragment,{children:[(0,o.jsx)(`label`,{htmlFor:e.id,className:`text-sm font-medium text-muted`,children:`Name`}),(0,o.jsx)(a,{...e})]})},u={name:`Disabled`,args:{id:`story-ns`,defaultValue:`team-orders`,disabled:!0},render:e=>(0,o.jsxs)(o.Fragment,{children:[(0,o.jsx)(`label`,{htmlFor:e.id,className:`text-sm font-medium text-muted`,children:`Namespace`}),(0,o.jsx)(a,{...e})]})},d=[`Enabled`,`Disabled`],l.parameters={...l.parameters,docs:{...l.parameters?.docs,source:{originalSource:`{
  name: "Enabled",
  args: { id: "story-name", defaultValue: "orders" },
  render: (args) => (
    <>
      <label htmlFor={args.id} className="text-sm font-medium text-muted">
        Name
      </label>
      <Input {...args} />
    </>
  ),
}`,...l.parameters?.docs?.source}}},u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{
  name: "Disabled",
  args: { id: "story-ns", defaultValue: "team-orders", disabled: true },
  render: (args) => (
    <>
      <label htmlFor={args.id} className="text-sm font-medium text-muted">
        Namespace
      </label>
      <Input {...args} />
    </>
  ),
}`,...u.parameters?.docs?.source}}}})))()}f();export{u as Disabled,l as Enabled,d as __namedExportsOrder,c as default};