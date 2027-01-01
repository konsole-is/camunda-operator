import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-JFDTvmPg.js";import{i,n as c}from"./rows-Do0AeyxD.js";import{n as a,t as o}from"./fixtures-CkTj1DJN.js";import{n as s,r}from"./preset-list-BM1-4K_N.js";var l,u,d,f,p,m,h,g;function _(){return(_=n((()=>{t(),o(),r(),c(),e(),{fn:l}=__STORYBOOK_MODULE_TEST__,u={title:`setup/presets/PresetList`,component:s,args:{rows:i(a(),[]),errors:[],mode:`direct`,actions:{previewChange:l(async()=>({objects:[],errors:[]})),applyChange:l(async()=>({ok:!0,mode:`direct`}))}}},d={name:`Used and unused`},f={name:`No preset`,args:{rows:[]}},p=[{kind:`CamundaClusterClaim`,message:`forbidden`}],m={name:`A list that cannot be read`,args:{rows:i(a(),p),errors:p}},h={name:`Git mode`,args:{mode:`git`}},g=[`UsedAndUnused`,`NoPreset`,`AListThatCannotBeRead`,`GitMode`],d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{
  name: "Used and unused",
}`,...d.parameters?.docs?.source}}},f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "No preset",
  args: { rows: [] },
}`,...f.parameters?.docs?.source}}},m.parameters={...m.parameters,docs:{...m.parameters?.docs,source:{originalSource:`{
  name: "A list that cannot be read",
  args: { rows: presetRows(presetFixtures(), unreadable), errors: unreadable },
}`,...m.parameters?.docs?.source}}},h.parameters={...h.parameters,docs:{...h.parameters?.docs,source:{originalSource:`{
  name: "Git mode",
  args: { mode: "git" },
}`,...h.parameters?.docs?.source}}}})))()}_();export{m as AListThatCannotBeRead,h as GitMode,f as NoPreset,d as UsedAndUnused,g as __namedExportsOrder,u as default};