import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./jsx-runtime-CndCZlyt.js";import{r as i,t as a}from"./button-CbOaxXjj.js";var o,s,c,l,u,d,f;function p(){return(p=e((()=>{n(),o=r(),i(),t(),{fn:s}=__STORYBOOK_MODULE_TEST__,c={title:`ui/Button`,component:a,args:{children:`Create cluster`,onClick:s()}},l={name:`Variants`,render:e=>(0,o.jsxs)(`div`,{className:`flex flex-wrap gap-3`,children:[(0,o.jsx)(a,{...e,children:`Create cluster`}),(0,o.jsx)(a,{...e,variant:`secondary`,children:`Cancel`}),(0,o.jsx)(a,{...e,variant:`outline`,children:`Edit`}),(0,o.jsx)(a,{...e,variant:`ghost`,children:`More`}),(0,o.jsx)(a,{...e,variant:`destructive`,children:`Delete`}),(0,o.jsx)(a,{...e,variant:`link`,children:`View`})]})},u={name:`Disabled`,args:{children:`Saving`,disabled:!0}},d={name:`Sizes`,render:e=>(0,o.jsxs)(`div`,{className:`flex flex-wrap items-center gap-3`,children:[(0,o.jsx)(a,{...e,size:`xs`,children:`Extra small`}),(0,o.jsx)(a,{...e,size:`sm`,children:`Small`}),(0,o.jsx)(a,{...e,children:`Default`}),(0,o.jsx)(a,{...e,size:`lg`,children:`Large`})]})},f=[`Variants`,`Disabled`,`Sizes`],l.parameters={...l.parameters,docs:{...l.parameters?.docs,source:{originalSource:`{
  name: "Variants",
  render: (args) => (
    <div className="flex flex-wrap gap-3">
      <Button {...args}>Create cluster</Button>
      <Button {...args} variant="secondary">
        Cancel
      </Button>
      <Button {...args} variant="outline">
        Edit
      </Button>
      <Button {...args} variant="ghost">
        More
      </Button>
      <Button {...args} variant="destructive">
        Delete
      </Button>
      <Button {...args} variant="link">
        View
      </Button>
    </div>
  ),
}`,...l.parameters?.docs?.source}}},u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{
  name: "Disabled",
  args: { children: "Saving", disabled: true },
}`,...u.parameters?.docs?.source}}},d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{
  name: "Sizes",
  render: (args) => (
    <div className="flex flex-wrap items-center gap-3">
      <Button {...args} size="xs">
        Extra small
      </Button>
      <Button {...args} size="sm">
        Small
      </Button>
      <Button {...args}>Default</Button>
      <Button {...args} size="lg">
        Large
      </Button>
    </div>
  ),
}`,...d.parameters?.docs?.source}}}})))()}p();export{u as Disabled,d as Sizes,l as Variants,f as __namedExportsOrder,c as default};