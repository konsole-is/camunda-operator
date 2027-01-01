import{n}from"./rolldown-runtime-BFuRBzZv.js";import{t}from"./jsx-runtime-CGaD2xCj.js";import{a,n as i,r,t as e}from"./field-help-BXW_E0dE.js";var o,s,c,l,u,d;function f(){return(f=n((()=>{o=t(),a(),i(),s={title:`fleet/FieldHelp`,component:e,args:{label:`Partitions`,doc:r(`core.camunda.io`,`CamundaCluster`,`spec.zeebe.partitions`),operatorVersion:`0.2.3`,defaultOpen:!1},render:n=>(0,o.jsxs)(`div`,{className:`flex items-center gap-1 text-sm font-medium text-muted`,children:[(0,o.jsx)(`span`,{children:`Partitions`}),(0,o.jsx)(e,{...n})]})},c={name:`Closed`},l={name:`Open`,args:{defaultOpen:!0},decorators:[n=>(0,o.jsx)(`div`,{className:`pb-48`,children:(0,o.jsx)(n,{})})]},u={name:`Open at the right edge`,args:{defaultOpen:!0},decorators:[n=>(0,o.jsx)(`div`,{className:`flex justify-end pb-48`,children:(0,o.jsx)(n,{})})]},d=[`Closed`,`Open`,`OpenAtTheRightEdge`],c.parameters={...c.parameters,docs:{...c.parameters?.docs,source:{originalSource:`{ name: "Closed" }`,...c.parameters?.docs?.source}}},l.parameters={...l.parameters,docs:{...l.parameters?.docs,source:{originalSource:`{
  name: "Open",
  args: { defaultOpen: true },
  decorators: [
    (Story) => (
      <div className="pb-48">
        <Story />
      </div>
    ),
  ],
}`,...l.parameters?.docs?.source}}},u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{
  name: "Open at the right edge",
  args: { defaultOpen: true },
  decorators: [
    (Story) => (
      <div className="flex justify-end pb-48">
        <Story />
      </div>
    ),
  ],
}`,...u.parameters?.docs?.source}}}})))()}f();export{c as Closed,l as Open,u as OpenAtTheRightEdge,d as __namedExportsOrder,s as default};