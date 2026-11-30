import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";import{r as n,t as r}from"./kinds-C3Sp2hx2.js";function i(e){let t=e.replace(/^\/+|\/+$/g,``);if(t===``)return``;if(!t.includes(`\\`))return t.split(`/`).some(e=>e===``||e===`.`||e===`..`)?void 0:t}function a(e,t,n){let r=`${t.scope===`Cluster`?`_cluster`:n.namespace}/${t.plural}/${n.name}.yaml`;return e===``?r:`${e}/${r}`}function o({path:e,namespaced:t,clusterScoped:n}){let r=i(e);if(r===void 0)return(0,c.jsx)(`p`,{role:`alert`,className:`text-sm text-bad`,children:`git.path must name a folder in the repository.`});let o=[a(r,t,s(`orders`,`team-a`)),a(r,n,s(`production`))];return(0,c.jsxs)(`div`,{className:`space-y-1 text-sm`,children:[(0,c.jsx)(`p`,{className:`text-muted`,children:`A save writes each object to its own file:`}),(0,c.jsx)(`ul`,{className:`space-y-0.5`,children:o.map(e=>(0,c.jsx)(`li`,{children:(0,c.jsx)(`code`,{className:`font-mono text-xs text-text-2 [overflow-wrap:anywhere]`,children:e})},e))})]})}function s(e,t){return{apiVersion:``,kind:``,name:e,namespace:t}}var c;function l(){return(l=e((()=>{c=t(),o.__docgenInfo={description:`GitLayoutPreview shows the file that a save in Git mode writes for the
claim team-a/orders of namespaced and for the object production of
clusterScoped, under path. A path that names no folder shows an alert and
no file.`,methods:[],displayName:`GitLayoutPreview`,props:{path:{required:!0,tsType:{name:`string`},description:``},namespaced:{required:!0,tsType:{name:`KindInfo`},description:``},clusterScoped:{required:!0,tsType:{name:`KindInfo`},description:``}}}})))()}var u,d,f,p,m;function h(){return(h=e((()=>{n(),l(),u={title:`setup/GitLayoutPreview`,component:o,args:{path:`clusters/prod`,namespaced:r.CamundaClusterClaim,clusterScoped:r.Environment}},d={name:`Under a folder`},f={name:`At the root`,args:{path:``}},p={name:`Invalid path`,args:{path:`a/../b`}},m=[`UnderAFolder`,`AtTheRoot`,`InvalidPath`],d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{
  name: "Under a folder"
}`,...d.parameters?.docs?.source}}},f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "At the root",
  args: {
    path: ""
  }
}`,...f.parameters?.docs?.source}}},p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{
  name: "Invalid path",
  args: {
    path: "a/../b"
  }
}`,...p.parameters?.docs?.source}}}})))()}h();export{f as AtTheRoot,p as InvalidPath,d as UnderAFolder,m as __namedExportsOrder,u as default};