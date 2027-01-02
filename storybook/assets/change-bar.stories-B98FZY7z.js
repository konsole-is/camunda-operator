import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{n as r,t as i}from"./change-bar-Dxzewsv7.js";var a,o,s,c,l,u,d;function f(){return(f=n((()=>{t(),r(),e(),{fn:a}=__STORYBOOK_MODULE_TEST__,o={title:`fleet/ChangeBar`,component:i,args:{count:1,onDiscard:a(),onReview:a()}},s={name:`One change`},c={name:`Three changes`,args:{count:3}},l={name:`Blocked by errors`,args:{count:2,errors:[{path:`spec.releaseRef`,message:`Release camunda-8-10-0 does not exist.`},{message:`The section access does not allow the registration aws-alb.`}]}},u={name:`Blocked`,args:{blocked:`The default release must be one of the allowed releases.`}},d=[`OneChange`,`ThreeChanges`,`BlockedByErrors`,`Blocked`],s.parameters={...s.parameters,docs:{...s.parameters?.docs,source:{originalSource:`{ name: "One change" }`,...s.parameters?.docs?.source}}},c.parameters={...c.parameters,docs:{...c.parameters?.docs,source:{originalSource:`{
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