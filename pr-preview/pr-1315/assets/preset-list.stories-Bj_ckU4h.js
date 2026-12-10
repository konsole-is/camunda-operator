import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{i as r,n as i}from"./rows-C--Yad0S.js";import{n as a,t as o}from"./fixtures-Buwfy0_U.js";import{n as s,r as c}from"./preset-list-DKD7CnPB.js";var l,u,d,f,p,m,h,g;function _(){return(_=e((()=>{n(),o(),c(),i(),t(),{fn:l}=__STORYBOOK_MODULE_TEST__,u={title:`setup/presets/PresetList`,component:s,args:{rows:r(a(),[]),errors:[],mode:`direct`,actions:{previewChange:l(async()=>({objects:[],errors:[]})),applyChange:l(async()=>({ok:!0,mode:`direct`}))}}},d={name:`Both kinds, used and unused`},f={name:`No preset`,args:{rows:[]}},p=[{kind:`ElasticsearchCluster`,message:`forbidden`}],m={name:`A list that cannot be read`,args:{rows:r(a(),p),errors:p}},h={name:`Git mode`,args:{mode:`git`}},g=[`BothKindsUsedAndUnused`,`NoPreset`,`AListThatCannotBeRead`,`GitMode`],d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{
  name: "Both kinds, used and unused",
}`,...d.parameters?.docs?.source}}},f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "No preset",
  args: { rows: [] },
}`,...f.parameters?.docs?.source}}},m.parameters={...m.parameters,docs:{...m.parameters?.docs,source:{originalSource:`{
  name: "A list that cannot be read",
  args: { rows: presetRows(presetFixtures(), unreadable), errors: unreadable },
}`,...m.parameters?.docs?.source}}},h.parameters={...h.parameters,docs:{...h.parameters?.docs,source:{originalSource:`{
  name: "Git mode",
  args: { mode: "git" },
}`,...h.parameters?.docs?.source}}}})))()}_();export{m as AListThatCannotBeRead,d as BothKindsUsedAndUnused,h as GitMode,f as NoPreset,g as __namedExportsOrder,u as default};