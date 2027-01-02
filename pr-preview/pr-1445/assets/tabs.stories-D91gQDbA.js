import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{t as s}from"./jsx-runtime-CGaD2xCj.js";import{a,i,n as o,r,t as c}from"./tabs-DTO00FP-.js";var l,u,d,f,p,m;function h(){return(h=n((()=>{t(),l=s(),a(),e(),{fn:u}=__STORYBOOK_MODULE_TEST__,d={title:`ui/Tabs`,component:c,args:{defaultValue:`overview`,onValueChange:u()}},f={name:`Default`,render:n=>(0,l.jsxs)(c,{...n,children:[(0,l.jsxs)(r,{children:[(0,l.jsx)(i,{value:`overview`,children:`Overview`}),(0,l.jsx)(i,{value:`logs`,children:`Logs`})]}),(0,l.jsx)(o,{value:`overview`,children:`Overview of the cluster`}),(0,l.jsx)(o,{value:`logs`,children:`Logs of the cluster`})]})},p={name:`Line`,render:n=>(0,l.jsxs)(c,{...n,children:[(0,l.jsxs)(r,{variant:`line`,children:[(0,l.jsx)(i,{value:`overview`,children:`Overview`}),(0,l.jsx)(i,{value:`logs`,children:`Logs`})]}),(0,l.jsx)(o,{value:`overview`,children:`Overview of the cluster`}),(0,l.jsx)(o,{value:`logs`,children:`Logs of the cluster`})]})},m=[`Default`,`Line`],f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "Default",
  render: (args) => (
    <Tabs {...args}>
      <TabsList>
        <TabsTrigger value="overview">Overview</TabsTrigger>
        <TabsTrigger value="logs">Logs</TabsTrigger>
      </TabsList>
      <TabsContent value="overview">Overview of the cluster</TabsContent>
      <TabsContent value="logs">Logs of the cluster</TabsContent>
    </Tabs>
  ),
}`,...f.parameters?.docs?.source}}},p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{
  name: "Line",
  render: (args) => (
    <Tabs {...args}>
      <TabsList variant="line">
        <TabsTrigger value="overview">Overview</TabsTrigger>
        <TabsTrigger value="logs">Logs</TabsTrigger>
      </TabsList>
      <TabsContent value="overview">Overview of the cluster</TabsContent>
      <TabsContent value="logs">Logs of the cluster</TabsContent>
    </Tabs>
  ),
}`,...p.parameters?.docs?.source}}}})))()}h();export{f as Default,p as Line,m as __namedExportsOrder,d as default};