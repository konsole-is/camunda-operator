import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./diff-BpAic7pv.js";import{i,r}from"./review-panel-D5aqzMZ1.js";import{c,i as o,s}from"./fixtures-BaPqNxR1.js";var a,l,u,d,f;function p(){return(p=n((()=>{t(),i(),o(),a={title:`fleet/DiffView`,component:r,args:{label:`Claim orders`,lines:c}},l={name:`Changed field`},u={name:`New object`,args:{lines:e(void 0,s)}},d={name:`No changes`,args:{lines:e(s,s)}},f=[`ChangedField`,`NewObject`,`NoChanges`],l.parameters={...l.parameters,docs:{...l.parameters?.docs,source:{originalSource:`{ name: "Changed field" }`,...l.parameters?.docs?.source}}},u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{
  name: "New object",
  args: { lines: objectDiff(undefined, ordersClaim) },
}`,...u.parameters?.docs?.source}}},d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{
  name: "No changes",
  args: { lines: objectDiff(ordersClaim, ordersClaim) },
}`,...d.parameters?.docs?.source}}}})))()}p();export{l as ChangedField,u as NewObject,d as NoChanges,f as __namedExportsOrder,a as default};