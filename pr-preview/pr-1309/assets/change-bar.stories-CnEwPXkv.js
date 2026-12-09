import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{n as r,t as i}from"./change-bar-D_FF8Qhm.js";var a,o,s,c,l,u,d;function f(){return(f=e((()=>{n(),r(),t(),{fn:a}=__STORYBOOK_MODULE_TEST__,o={title:`fleet/ChangeBar`,component:i,args:{count:1,onDiscard:a(),onReview:a()}},s={name:`One change`},c={name:`Three changes`,args:{count:3}},l={name:`Blocked by errors`,args:{count:2,errors:[{path:`spec.releaseRef`,message:`Release camunda-8-10-0 does not exist.`},{message:`The section access does not allow the registration aws-alb.`}]}},u={name:`Blocked`,args:{blocked:`The default release must be one of the allowed releases.`}},d=[`OneChange`,`ThreeChanges`,`BlockedByErrors`,`Blocked`],s.parameters={...s.parameters,docs:{...s.parameters?.docs,source:{originalSource:`{ name: "One change" }`,...s.parameters?.docs?.source}}},c.parameters={...c.parameters,docs:{...c.parameters?.docs,source:{originalSource:`{
  name: "Three changes",
  args: { count: 3 },
}`,...c.parameters?.docs?.source}}},l.parameters={...l.parameters,docs:{...l.parameters?.docs,source:{originalSource:`{
  name: "Blocked by errors",
  args: {
    count: 2,
    errors: [
      {
        path: "spec.releaseRef",
        message: "Release camunda-8-10-0 does not exist.",
      },
      {
        message: "The section access does not allow the registration aws-alb.",
      },
    ],
  },
}`,...l.parameters?.docs?.source}}},u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{
  name: "Blocked",
  args: {
    blocked: "The default release must be one of the allowed releases.",
  },
}`,...u.parameters?.docs?.source}}}})))()}f();export{u as Blocked,l as BlockedByErrors,s as OneChange,c as ThreeChanges,d as __namedExportsOrder,o as default};