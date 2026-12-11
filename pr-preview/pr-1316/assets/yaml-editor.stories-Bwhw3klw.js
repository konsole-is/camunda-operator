import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{n as r,t as i}from"./yaml-editor-BvrJgEOv.js";var a,o,s,c,l;function u(){return(u=e((()=>{n(),r(),t(),{fn:a}=__STORYBOOK_MODULE_TEST__,o={title:`fleet/YamlEditor`,component:i,args:{label:`Extra environment sources`,onChange:a()}},s={name:`Node affinity`,args:{label:`Node affinity`,defaultValue:{requiredDuringSchedulingIgnoredDuringExecution:{nodeSelectorTerms:[{matchExpressions:[{key:`pool`,operator:`In`,values:[`camunda`]}]}]}}}},c={name:`Empty`},l=[`NodeAffinity`,`Empty`],s.parameters={...s.parameters,docs:{...s.parameters?.docs,source:{originalSource:`{
  name: "Node affinity",
  args: {
    label: "Node affinity",
    defaultValue: {
      requiredDuringSchedulingIgnoredDuringExecution: {
        nodeSelectorTerms: [
          {
            matchExpressions: [
              { key: "pool", operator: "In", values: ["camunda"] },
            ],
          },
        ],
      },
    },
  },
}`,...s.parameters?.docs?.source}}},c.parameters={...c.parameters,docs:{...c.parameters?.docs,source:{originalSource:`{ name: "Empty" }`,...c.parameters?.docs?.source}}}})))()}u();export{c as Empty,s as NodeAffinity,l as __namedExportsOrder,o as default};