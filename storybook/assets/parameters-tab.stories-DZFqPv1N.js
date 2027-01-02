import{n}from"./rolldown-runtime-BFuRBzZv.js";import{i,o,r}from"./fixtures-DhLR75Ep.js";import{i as s,n as a,r as e,t}from"./parameters-tab-m2KcfVuO.js";var c,l,u,d,f,p,m;function h(){return(h=n((()=>{i(),e(),a(),c=o(`aws-kms`,{parameters:{type:`object`,properties:{deletionWindowDays:{type:`integer`,minimum:7,maximum:30,description:`The days between the delete of a key and its removal.`},multiRegion:{type:`boolean`,description:`Makes a key that other regions can use.`},keySpec:{type:`string`,enum:[`SYMMETRIC_DEFAULT`,`RSA_2048`]}}},parameterValues:{deletionWindowDays:30,multiRegion:!1},claimEditable:[`multiRegion`]}),l=[r(`production`,{displayName:`Production`,parameters:{"aws-kms":{deletionWindowDays:{value:14},keySpec:{claimEditable:!0}}}}),r(`staging`,{displayName:`Staging`})],u={title:`setup/plugins/ParametersTab`,component:t,args:{rows:s(c,l,[]),unread:[]}},d={name:`Three parameters and two environments`},f={name:`No parameters`,args:{rows:s(o(`rustfs`,{}),[],[])}},p={name:`Parameter values that are not an object`,args:{rows:s(o(`aws-kms`,{parameterValues:[30]}),[],[])}},m=[`ThreeParameters`,`NoParameters`,`BadValues`],d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{
  name: "Three parameters and two environments",
}`,...d.parameters?.docs?.source}}},f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "No parameters",
  args: { rows: parameterRows(pluginRegistration("rustfs", {}), [], []) },
}`,...f.parameters?.docs?.source}}},p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{
  name: "Parameter values that are not an object",
  args: {
    rows: parameterRows(
      pluginRegistration("aws-kms", { parameterValues: [30] }),
      [],
      [],
    ),
  },
}`,...p.parameters?.docs?.source}}}})))()}h();export{p as BadValues,f as NoParameters,d as ThreeParameters,m as __namedExportsOrder,u as default};