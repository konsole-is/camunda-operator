import{n}from"./rolldown-runtime-BFuRBzZv.js";import{t}from"./jsx-runtime-CGaD2xCj.js";import{a,c,i,n as e,o,s,t as r}from"./table-DmprZ7QV.js";var l,u,d,f,p;function m(){return(m=n((()=>{l=t(),c(),u={title:`ui/Table`,component:r},d={name:`Three rows`,render:n=>(0,l.jsxs)(r,{...n,children:[(0,l.jsx)(o,{children:(0,l.jsxs)(s,{children:[(0,l.jsx)(a,{children:`Cluster`}),(0,l.jsx)(a,{children:`Namespace`}),(0,l.jsx)(a,{children:`Version`})]})}),(0,l.jsxs)(e,{children:[(0,l.jsxs)(s,{children:[(0,l.jsx)(i,{children:`orders`}),(0,l.jsx)(i,{children:`team-orders`}),(0,l.jsx)(i,{children:`8.9.23`})]}),(0,l.jsxs)(s,{children:[(0,l.jsx)(i,{children:`payments`}),(0,l.jsx)(i,{children:`team-payments`}),(0,l.jsx)(i,{children:`8.9.23`})]}),(0,l.jsxs)(s,{children:[(0,l.jsx)(i,{children:`shipping`}),(0,l.jsx)(i,{children:`team-orders`}),(0,l.jsx)(i,{children:`8.9.22`})]})]})]})},f={name:`Wide`,args:{label:`Clusters`},render:n=>(0,l.jsxs)(r,{...n,children:[(0,l.jsx)(o,{children:(0,l.jsxs)(s,{children:[(0,l.jsx)(a,{children:`Cluster`}),(0,l.jsx)(a,{children:`Namespace`}),(0,l.jsx)(a,{children:`Environment`}),(0,l.jsx)(a,{children:`Release`}),(0,l.jsx)(a,{children:`Image`})]})}),(0,l.jsx)(e,{children:(0,l.jsxs)(s,{children:[(0,l.jsx)(i,{children:`orders`}),(0,l.jsx)(i,{children:`team-orders`}),(0,l.jsx)(i,{children:`production-eu-north-1`}),(0,l.jsx)(i,{children:`8.9 long-term support`}),(0,l.jsx)(i,{children:`registry.example.com/camunda/zeebe:8.9.23`})]})})]})},p=[`ThreeRows`,`Wide`],d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{
  name: "Three rows",
  render: (args) => (
    <Table {...args}>
      <TableHeader>
        <TableRow>
          <TableHead>Cluster</TableHead>
          <TableHead>Namespace</TableHead>
          <TableHead>Version</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow>
          <TableCell>orders</TableCell>
          <TableCell>team-orders</TableCell>
          <TableCell>8.9.23</TableCell>
        </TableRow>
        <TableRow>
          <TableCell>payments</TableCell>
          <TableCell>team-payments</TableCell>
          <TableCell>8.9.23</TableCell>
        </TableRow>
        <TableRow>
          <TableCell>shipping</TableCell>
          <TableCell>team-orders</TableCell>
          <TableCell>8.9.22</TableCell>
        </TableRow>
      </TableBody>
    </Table>
  ),
}`,...d.parameters?.docs?.source}}},f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "Wide",
  args: { label: "Clusters" },
  render: (args) => (
    <Table {...args}>
      <TableHeader>
        <TableRow>
          <TableHead>Cluster</TableHead>
          <TableHead>Namespace</TableHead>
          <TableHead>Environment</TableHead>
          <TableHead>Release</TableHead>
          <TableHead>Image</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow>
          <TableCell>orders</TableCell>
          <TableCell>team-orders</TableCell>
          <TableCell>production-eu-north-1</TableCell>
          <TableCell>8.9 long-term support</TableCell>
          <TableCell>registry.example.com/camunda/zeebe:8.9.23</TableCell>
        </TableRow>
      </TableBody>
    </Table>
  ),
}`,...f.parameters?.docs?.source}}}})))()}m();export{d as ThreeRows,f as Wide,p as __namedExportsOrder,u as default};