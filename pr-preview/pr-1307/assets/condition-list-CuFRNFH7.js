import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";import{n,t as r}from"./status-label-H42NN0la.js";import{n as i,t as a}from"./age-f6c5OgJq.js";import{n as o,t as s}from"./status-dot-Ba5YIudc.js";import{n as c,t as l}from"./status-rows-B_IasM-N.js";function u({conditions:e,label:t,now:n}){return e.length===0?(0,d.jsx)(`p`,{className:`text-sm text-muted`,children:`No conditions`}):(0,d.jsx)(l,{label:t,rows:e.map(e=>({key:e.type,name:(0,d.jsx)(`span`,{className:`block font-mono text-xs text-text`,children:e.type}),status:(0,d.jsx)(r,{dot:(0,d.jsx)(s,{label:e.type,condition:e}),className:`text-xs text-text-2`,children:e.reason}),detail:(e.message||e.lastTransitionTime)&&(0,d.jsxs)(d.Fragment,{children:[e.message&&(0,d.jsx)(`p`,{className:`text-xs break-words text-muted`,children:e.message}),e.lastTransitionTime&&(0,d.jsxs)(`p`,{className:`text-xs text-muted`,children:[`Changed `,a(e.lastTransitionTime,n),` ago`]})]})}))})}var d;function f(){return(f=e((()=>{d=t(),i(),o(),n(),c(),u.__docgenInfo={description:`ConditionList lists conditions in the order given, for a narrow column:
the type, a dot of the state with the reason, and under them the message
and the time since the last change, as far as the condition has them.
label names the list. now is the time that the ages count to.`,methods:[],displayName:`ConditionList`,props:{conditions:{required:!0,tsType:{name:`Array`,elements:[{name:`intersection`,raw:`ConditionLike & {
  type: string;
  lastTransitionTime?: string | Date;
}`,elements:[{name:`signature`,type:`object`,raw:`{
  status: ConditionStatus;
  reason?: string;
  message?: string;
}`,signature:{properties:[{key:`status`,value:{name:`union`,raw:`"True" | "False" | "Unknown"`,elements:[{name:`literal`,value:`"True"`},{name:`literal`,value:`"False"`},{name:`literal`,value:`"Unknown"`}],required:!0}},{key:`reason`,value:{name:`string`,required:!1}},{key:`message`,value:{name:`string`,required:!1}}]}},{name:`signature`,type:`object`,raw:`{
  type: string;
  lastTransitionTime?: string | Date;
}`,signature:{properties:[{key:`type`,value:{name:`string`,required:!0}},{key:`lastTransitionTime`,value:{name:`union`,raw:`string | Date`,elements:[{name:`string`},{name:`Date`}],required:!1}}]}}]}],raw:`ConditionRow[]`},description:``},label:{required:!0,tsType:{name:`string`},description:``},now:{required:!0,tsType:{name:`string`},description:``}}}})))()}export{f as n,u as t};