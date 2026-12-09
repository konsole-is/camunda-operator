import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{n as r,t as i}from"./key-value-editor-DpLfSd99.js";var a,o,s,c,l,u,d,f;function p(){return(p=e((()=>{n(),r(),t(),{fn:a}=__STORYBOOK_MODULE_TEST__,o={title:`fleet/KeyValueEditor`,component:i,args:{label:`Annotations`,onChange:a()}},s={name:`Labels`,args:{label:`Pod labels`,format:`label`,defaultValue:{team:`payments`,tier:`gold`}}},c={name:`Empty`},l={name:`No entries over an inherited value`,args:{label:`Pod labels`,format:`label`,emptyMap:`inherited`}},u={name:`Empty map over an inherited value`,args:{label:`Pod labels`,format:`label`,emptyMap:`inherited`,defaultValue:{}}},d={name:`Empty map as a value`,args:{label:`Value`,emptyMap:`unset`,defaultValue:{}}},f=[`Labels`,`Empty`,`NoEntriesOverInherited`,`EmptyMap`,`EmptyChoice`],s.parameters={...s.parameters,docs:{...s.parameters?.docs,source:{originalSource:`{
  name: "Labels",
  args: {
    label: "Pod labels",
    format: "label",
    defaultValue: { team: "payments", tier: "gold" },
  },
}`,...s.parameters?.docs?.source}}},c.parameters={...c.parameters,docs:{...c.parameters?.docs,source:{originalSource:`{ name: "Empty" }`,...c.parameters?.docs?.source}}},l.parameters={...l.parameters,docs:{...l.parameters?.docs,source:{originalSource:`{
  name: "No entries over an inherited value",
  args: { label: "Pod labels", format: "label", emptyMap: "inherited" },
}`,...l.parameters?.docs?.source}}},u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{
  name: "Empty map over an inherited value",
  args: {
    label: "Pod labels",
    format: "label",
    emptyMap: "inherited",
    defaultValue: {},
  },
}`,...u.parameters?.docs?.source}}},d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{
  name: "Empty map as a value",
  args: { label: "Value", emptyMap: "unset", defaultValue: {} },
}`,...d.parameters?.docs?.source}}}})))()}p();export{c as Empty,d as EmptyChoice,u as EmptyMap,s as Labels,l as NoEntriesOverInherited,f as __namedExportsOrder,o as default};