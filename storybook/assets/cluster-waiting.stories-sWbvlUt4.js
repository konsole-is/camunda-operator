import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./cluster-waiting-C-bMA0LS.js";var r,i,a,o,s,c,l;function u(){return(u=n((()=>{e(),r={title:`cluster/ClusterWaiting`,component:t,args:{unread:[]}},i={name:`Waiting for two requests`,args:{waits:[{section:`secondary-storage`,label:`Secondary storage`,request:`orders-secondary-storage`},{section:`access`,label:`Access`}]}},a={name:`Waiting for nothing`,args:{waits:[]}},o={name:`Requests not known`,args:{waits:[],unread:[`PluginRequest`]}},s={name:`Claim being deleted`,args:{waits:[],deleting:!0}},c={name:`Cluster not known`,args:{waits:[],unread:[`CamundaCluster`]}},l=[`WaitingForTwoRequests`,`WaitingForNothing`,`RequestsNotKnown`,`ClaimBeingDeleted`,`ClusterNotKnown`],i.parameters={...i.parameters,docs:{...i.parameters?.docs,source:{originalSource:`{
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
}`,...i.parameters?.docs?.source}}},a.parameters={...a.parameters,docs:{...a.parameters?.docs,source:{originalSource:`{
  name: "Waiting for nothing",
  args: { waits: [] },
}`,...a.parameters?.docs?.source}}},o.parameters={...o.parameters,docs:{...o.parameters?.docs,source:{originalSource:`{
  name: "Requests not known",
  args: { waits: [], unread: ["PluginRequest"] },
}`,...o.parameters?.docs?.source}}},s.parameters={...s.parameters,docs:{...s.parameters?.docs,source:{originalSource:`{
  name: "Claim being deleted",
  args: { waits: [], deleting: true },
}`,...s.parameters?.docs?.source}}},c.parameters={...c.parameters,docs:{...c.parameters?.docs,source:{originalSource:`{
  name: "Cluster not known",
  args: { waits: [], unread: ["CamundaCluster"] },
}`,...c.parameters?.docs?.source}}}})))()}u();export{s as ClaimBeingDeleted,c as ClusterNotKnown,o as RequestsNotKnown,a as WaitingForNothing,i as WaitingForTwoRequests,l as __namedExportsOrder,r as default};