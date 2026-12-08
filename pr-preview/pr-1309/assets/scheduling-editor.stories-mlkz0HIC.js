import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{n as r,t as i}from"./scheduling-editor-DqJj4Zvq.js";var a,o,s,c,l;function u(){return(u=e((()=>{n(),r(),t(),{fn:a}=__STORYBOOK_MODULE_TEST__,o={title:`fleet/SchedulingEditor`,component:i,args:{label:`Tolerations`,onChange:a()}},s={name:`Tolerations`,args:{defaultValue:[{key:`dedicated`,operator:`Equal`,value:`camunda`,effect:`NoSchedule`},{key:`node.kubernetes.io/unreachable`,operator:`Exists`,effect:`NoExecute`,tolerationSeconds:300}]}},c={name:`Empty`},l=[`Tolerations`,`Empty`],s.parameters={...s.parameters,docs:{...s.parameters?.docs,source:{originalSource:`{
  name: "Tolerations",
  args: {
    defaultValue: [
      {
        key: "dedicated",
        operator: "Equal",
        value: "camunda",
        effect: "NoSchedule",
      },
      {
        key: "node.kubernetes.io/unreachable",
        operator: "Exists",
        effect: "NoExecute",
        tolerationSeconds: 300,
      },
    ],
  },
}`,...s.parameters?.docs?.source}}},c.parameters={...c.parameters,docs:{...c.parameters?.docs,source:{originalSource:`{ name: "Empty" }`,...c.parameters?.docs?.source}}}})))()}u();export{c as Empty,s as Tolerations,l as __namedExportsOrder,o as default};