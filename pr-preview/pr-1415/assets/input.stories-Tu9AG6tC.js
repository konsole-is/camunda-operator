import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-JFDTvmPg.js";import{t as r}from"./jsx-runtime-CGaD2xCj.js";import{n as i,t as a}from"./input-CRBhEBuF.js";var o,s,c,l,u,d;function f(){return(f=n((()=>{t(),o=r(),i(),e(),{fn:s}=__STORYBOOK_MODULE_TEST__,c={title:`ui/Input`,component:a,args:{onChange:s()},decorators:[n=>(0,o.jsx)(`div`,{className:`flex max-w-sm flex-col gap-2`,children:(0,o.jsx)(n,{})})]},l={name:`Enabled`,args:{id:`story-name`,defaultValue:`orders`},render:n=>(0,o.jsxs)(o.Fragment,{children:[(0,o.jsx)(`label`,{htmlFor:n.id,className:`text-sm font-medium text-muted`,children:`Name`}),(0,o.jsx)(a,{...n})]})},u={name:`Disabled`,args:{id:`story-ns`,defaultValue:`team-orders`,disabled:!0},render:n=>(0,o.jsxs)(o.Fragment,{children:[(0,o.jsx)(`label`,{htmlFor:n.id,className:`text-sm font-medium text-muted`,children:`Namespace`}),(0,o.jsx)(a,{...n})]})},d=[`Enabled`,`Disabled`],l.parameters={...l.parameters,docs:{...l.parameters?.docs,source:{originalSource:`{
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