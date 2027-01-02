import{n}from"./rolldown-runtime-BFuRBzZv.js";import{r,t}from"./diff-LNGFNORc.js";import{n as e,t as o}from"./diff-view-BOhMTykf.js";import{c,i,s}from"./fixtures-CBUQZcuH.js";var a,l,u,d,f;function p(){return(p=n((()=>{t(),e(),i(),a={title:`fleet/DiffView`,component:o,args:{label:`Claim orders`,lines:c}},l={name:`Changed field`},u={name:`New object`,args:{lines:r(void 0,s)}},d={name:`No changes`,args:{lines:r(s,s)}},f=[`ChangedField`,`NewObject`,`NoChanges`],l.parameters={...l.parameters,docs:{...l.parameters?.docs,source:{originalSource:`{ name: "Changed field" }`,...l.parameters?.docs?.source}}},u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{
  name: "New object",
  args: { lines: objectDiff(undefined, ordersClaim) },
}`,...u.parameters?.docs?.source}}},d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{
  name: "No changes",
  args: { lines: objectDiff(ordersClaim, ordersClaim) },
}`,...d.parameters?.docs?.source}}}})))()}p();export{l as ChangedField,u as NewObject,d as NoChanges,f as __namedExportsOrder,a as default};