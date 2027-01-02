import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as i,r}from"./fixtures-BSZSuEV5.js";import{n as e,t}from"./partition-table-DPReRC66.js";var a,o,s,c;function l(){return(l=n((()=>{r(),e(),a={title:`cluster/PartitionTable`,component:t},o={name:`Health from Prometheus`,args:{partitions:i}},s={name:`No Prometheus`,args:{partitions:i.map(n=>({...n,health:`unknown`}))}},c=[`HealthFromPrometheus`,`NoPrometheus`],o.parameters={...o.parameters,docs:{...o.parameters?.docs,source:{originalSource:`{
  name: "Health from Prometheus",
  args: { partitions: degraded },
}`,...o.parameters?.docs?.source}}},s.parameters={...s.parameters,docs:{...s.parameters?.docs,source:{originalSource:`{
  name: "No Prometheus",
  args: { partitions: degraded.map((p) => ({ ...p, health: "unknown" })) },
}`,...s.parameters?.docs?.source}}}})))()}l();export{o as HealthFromPrometheus,s as NoPrometheus,c as __namedExportsOrder,a as default};