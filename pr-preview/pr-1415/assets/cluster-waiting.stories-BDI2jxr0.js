import{n}from"./rolldown-runtime-BFuRBzZv.js";import{t}from"./jsx-runtime-CGaD2xCj.js";import{r,t as e}from"./not-read-D38qe2O2.js";function i({waits:n,deleting:t=!1,unread:r}){let i=r.includes(`CamundaCluster`),o=i?`Cluster`:t?`The cluster no longer exists`:`The cluster does not exist yet`;return(0,a.jsxs)(`section`,{"aria-label":o,className:`flex flex-col gap-3 rounded-lg border border-border bg-panel p-4`,children:[(0,a.jsx)(`h2`,{className:`font-heading text-base font-semibold`,children:o}),t&&!i?(0,a.jsx)(`p`,{className:`text-sm text-text-2`,children:`The claim is being deleted.`}):r.length>0?(0,a.jsx)(e,{kinds:r}):n&&n.length>0&&(0,a.jsxs)(a.Fragment,{children:[(0,a.jsx)(`p`,{className:`text-sm text-text-2`,children:`The claim waits for the outputs of these requests:`}),(0,a.jsx)(`ul`,{"aria-label":`Requests the claim waits for`,className:`flex flex-col gap-1 text-sm`,children:n.map((n,t)=>(0,a.jsxs)(`li`,{className:`text-text`,children:[n.label,`:`,` `,n.request?(0,a.jsx)(`span`,{className:`font-mono text-text-2`,children:n.request}):(0,a.jsx)(`span`,{className:`text-muted`,children:`Not made yet`})]},`${n.section}/${t}`))})]})]})}var a;function o(){return(o=n((()=>{a=t(),r()})))()}var s,c,l,u,d,f,p;function m(){return(m=n((()=>{o(),s={title:`cluster/ClusterWaiting`,component:i,args:{unread:[]}},c={name:`Waiting for two requests`,args:{waits:[{section:`secondary-storage`,label:`Secondary storage`,request:`orders-secondary-storage`},{section:`access`,label:`Access`}]}},l={name:`Waiting for nothing`,args:{waits:[]}},u={name:`Requests not known`,args:{waits:[],unread:[`PluginRequest`]}},d={name:`Claim being deleted`,args:{waits:[],deleting:!0}},f={name:`Cluster not known`,args:{waits:[],unread:[`CamundaCluster`]}},p=[`WaitingForTwoRequests`,`WaitingForNothing`,`RequestsNotKnown`,`ClaimBeingDeleted`,`ClusterNotKnown`],c.parameters={...c.parameters,docs:{...c.parameters?.docs,source:{originalSource:`{
  name: "Waiting for two requests",
  args: {
    waits: [
      {
        section: "secondary-storage",
        label: "Secondary storage",
        request: "orders-secondary-storage",
      },
      { section: "access", label: "Access" },
    ],
  },
}`,...c.parameters?.docs?.source}}},l.parameters={...l.parameters,docs:{...l.parameters?.docs,source:{originalSource:`{
  name: "Waiting for nothing",
  args: { waits: [] },
}`,...l.parameters?.docs?.source}}},u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{
  name: "Requests not known",
  args: { waits: [], unread: ["PluginRequest"] },
}`,...u.parameters?.docs?.source}}},d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{
  name: "Claim being deleted",
  args: { waits: [], deleting: true },
}`,...d.parameters?.docs?.source}}},f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "Cluster not known",
  args: { waits: [], unread: ["CamundaCluster"] },
}`,...f.parameters?.docs?.source}}}})))()}m();export{d as ClaimBeingDeleted,f as ClusterNotKnown,u as RequestsNotKnown,l as WaitingForNothing,c as WaitingForTwoRequests,p as __namedExportsOrder,s as default};