import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./jsx-runtime-CndCZlyt.js";import{n as i,t as a}from"./wizard-stepper-CyigpfmD.js";var o,s,c,l,u,d,f,p,m,h;function g(){return(g=e((()=>{n(),o=r(),i(),t(),{fn:s}=__STORYBOOK_MODULE_TEST__,c=(e,t)=>[{id:`namespace`,label:`Namespace`,errors:t},{id:`storage`,label:`Storage and access`,errors:e},{id:`settings`,label:`Settings`},{id:`review`,label:`Review`}],l={title:`fleet/WizardStepper`,component:a,args:{steps:c(),current:`storage`,children:(0,o.jsx)(`p`,{className:`text-sm text-text-2`,children:`The section cards of the step go here.`}),onNext:s(),onBack:s(),onStep:s()}},u={name:`Step without errors`},d={name:`Step with errors`,args:{steps:c([`Choose a secondary storage option`])}},f={name:`First step`,args:{current:`namespace`}},p={name:`Done step with errors`,args:{current:`settings`,steps:c(void 0,[`The namespace team-a is gone`])}},m={name:`Last step`,args:{current:`review`,children:(0,o.jsx)(`p`,{className:`text-sm text-text-2`,children:`The review goes here.`})}},h=[`StepWithoutErrors`,`StepWithErrors`,`FirstStep`,`DoneStepWithErrors`,`LastStep`],u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{ name: "Step without errors" }`,...u.parameters?.docs?.source}}},d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{
  name: "Step with errors",
  args: { steps: steps(["Choose a secondary storage option"]) },
}`,...d.parameters?.docs?.source}}},f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "First step",
  args: { current: "namespace" },
}`,...f.parameters?.docs?.source}}},p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{
  name: "Done step with errors",
  args: {
    current: "settings",
    steps: steps(undefined, ["The namespace team-a is gone"]),
  },
}`,...p.parameters?.docs?.source}}},m.parameters={...m.parameters,docs:{...m.parameters?.docs,source:{originalSource:`{
  name: "Last step",
  args: {
    current: "review",
    children: <p className="text-sm text-text-2">The review goes here.</p>,
  },
}`,...m.parameters?.docs?.source}}}})))()}g();export{p as DoneStepWithErrors,f as FirstStep,m as LastStep,d as StepWithErrors,u as StepWithoutErrors,h as __namedExportsOrder,l as default};