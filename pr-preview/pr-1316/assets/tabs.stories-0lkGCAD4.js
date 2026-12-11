import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./jsx-runtime-CndCZlyt.js";import{a as i,i as a,n as o,r as s,t as c}from"./tabs-CpSvauiN.js";var l,u,d,f,p,m;function h(){return(h=e((()=>{n(),l=r(),i(),t(),{fn:u}=__STORYBOOK_MODULE_TEST__,d={title:`ui/Tabs`,component:c,args:{defaultValue:`overview`,onValueChange:u()}},f={name:`Default`,render:e=>(0,l.jsxs)(c,{...e,children:[(0,l.jsxs)(s,{children:[(0,l.jsx)(a,{value:`overview`,children:`Overview`}),(0,l.jsx)(a,{value:`logs`,children:`Logs`})]}),(0,l.jsx)(o,{value:`overview`,children:`Overview of the cluster`}),(0,l.jsx)(o,{value:`logs`,children:`Logs of the cluster`})]})},p={name:`Line`,render:e=>(0,l.jsxs)(c,{...e,children:[(0,l.jsxs)(s,{variant:`line`,children:[(0,l.jsx)(a,{value:`overview`,children:`Overview`}),(0,l.jsx)(a,{value:`logs`,children:`Logs`})]}),(0,l.jsx)(o,{value:`overview`,children:`Overview of the cluster`}),(0,l.jsx)(o,{value:`logs`,children:`Logs of the cluster`})]})},m=[`Default`,`Line`],f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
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