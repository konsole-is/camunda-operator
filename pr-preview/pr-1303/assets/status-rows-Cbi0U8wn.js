import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";function n({rows:e,label:t}){return(0,r.jsx)(`ul`,{"aria-label":t,className:`grid grid-cols-[minmax(6rem,1fr)_fit-content(50%)] gap-x-3 divide-y divide-border`,children:e.map(e=>(0,r.jsxs)(`li`,{className:`col-span-full grid grid-cols-subgrid items-start gap-y-0.5 py-2.5 first:pt-0 last:pb-0`,children:[(0,r.jsx)(`div`,{className:`min-w-0 break-words`,children:e.name}),(0,r.jsx)(`div`,{className:`flex min-w-0`,children:e.status}),e.detail&&(0,r.jsx)(`div`,{className:`col-span-full flex min-w-0 flex-col gap-0.5`,children:e.detail})]},e.key))})}var r;function i(){return(i=e((()=>{r=t(),n.__docgenInfo={description:`StatusRows lists rows of a name and a status label, in the order given.
The labels form one column, at most half the list wide, so each label
starts at the same x position. The top of a label is level with the top
of its name. detail spans the row under both. label names the list.`,methods:[],displayName:`StatusRows`,props:{rows:{required:!0,tsType:{name:`Array`,elements:[{name:`signature`,type:`object`,raw:`{
  key: string;
  name: ReactNode;
  status: ReactNode;
  detail?: ReactNode;
}`,signature:{properties:[{key:`key`,value:{name:`string`,required:!0}},{key:`name`,value:{name:`ReactNode`,required:!0}},{key:`status`,value:{name:`ReactNode`,required:!0}},{key:`detail`,value:{name:`ReactNode`,required:!1}}]}}],raw:`StatusRow[]`},description:``},label:{required:!0,tsType:{name:`string`},description:``}}}})))()}export{i as n,n as t};