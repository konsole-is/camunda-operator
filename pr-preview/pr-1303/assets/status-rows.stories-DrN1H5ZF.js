import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";import{n,t as r}from"./status-rows-Cbi0U8wn.js";import{n as i,r as a}from"./status-chip-D46gt3xW.js";async function o(e,t=!1){let n=l(e).getAllByRole(`listitem`).map(e=>{let[t,n]=[...e.children],r=n.firstElementChild,i=r.lastElementChild;return{row:e.getBoundingClientRect(),name:t.getBoundingClientRect(),chip:r.getBoundingClientRect(),dot:r.querySelector(`[aria-hidden]`).getBoundingClientRect(),text:i}});for(let e of n)await c(e.dot.left).toBe(n[0].dot.left),await c(e.text.getBoundingClientRect().left).toBe(n[0].text.getBoundingClientRect().left),await c(e.chip.top).toBe(e.name.top),await c(e.text.scrollWidth).toBeLessThanOrEqual(e.text.clientWidth),await c(e.chip.right).toBeLessThanOrEqual(e.row.right);t&&await c(n.some(e=>e.name.height>e.chip.height)).toBe(!0)}var s,c,l,u,d,f,p;function m(){return(m=e((()=>{s=t(),a(),n(),{expect:c,within:l}=__STORYBOOK_MODULE_TEST__,u={title:`fleet/StatusRows`,component:r,args:{label:`Environments of the release`,rows:[{key:`production`,name:(0,s.jsx)(`span`,{className:`text-sm font-medium`,children:`Production`}),status:(0,s.jsx)(i,{tone:`ok`,children:`Default`})},{key:`sandbox`,name:(0,s.jsx)(`span`,{className:`text-sm font-medium`,children:`sandbox-for-the-team-that-tests-the-orders-flow-on-each-push`}),status:(0,s.jsx)(i,{tone:`muted`,children:`Not allowed`}),detail:(0,s.jsx)(`p`,{className:`text-xs text-muted`,children:`Changed 2d ago`})},{key:`staging`,name:(0,s.jsx)(`span`,{className:`text-sm font-medium`,children:`Staging`}),status:(0,s.jsx)(i,{tone:`bad`,children:`Not ready · EnvironmentNamespaceSelectorDoesNotMatchAnything`})}]}},d={name:`Labels of different length`,play:({canvasElement:e})=>o(e)},f={name:`Narrow column`,decorators:[e=>(0,s.jsx)(`div`,{className:`max-w-72`,children:(0,s.jsx)(e,{})})],play:({canvasElement:e})=>o(e,!0)},p=[`LabelsOfDifferentLength`,`NarrowColumn`],d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{
  name: "Labels of different length",
  play: ({
    canvasElement
  }) => expectOneColumn(canvasElement)
}`,...d.parameters?.docs?.source}}},f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "Narrow column",
  decorators: [Story => <div className="max-w-72">
        <Story />
      </div>],
  play: ({
    canvasElement
  }) => expectOneColumn(canvasElement, true)
}`,...f.parameters?.docs?.source}}}})))()}m();export{d as LabelsOfDifferentLength,f as NarrowColumn,p as __namedExportsOrder,u as default};