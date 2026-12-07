import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";import{n,t as r}from"./status-rows-wPqYrOke.js";import{n as i,r as a}from"./status-chip-C6r47Fbf.js";async function o(e,t){await l(e.scrollWidth).toBeLessThanOrEqual(e.clientWidth);let n=e.getBoundingClientRect();for(let e of t){if(e.closest(`.sr-only`))continue;let{left:t,right:r}=e.getBoundingClientRect();await l(t).toBeGreaterThanOrEqual(n.left-.5),await l(r).toBeLessThanOrEqual(n.right+.5)}}async function s(e,t=!1){let n=u(e).getAllByRole(`listitem`).map(e=>{let[t,n]=[...e.children],r=n.firstElementChild,i=r.lastElementChild;return{row:e.getBoundingClientRect(),name:t.getBoundingClientRect(),chip:r.getBoundingClientRect(),dot:r.querySelector(`[aria-hidden]`).getBoundingClientRect(),text:i}});for(let e of n)await l(e.dot.left).toBe(n[0].dot.left),await l(e.text.getBoundingClientRect().left).toBe(n[0].text.getBoundingClientRect().left),await l(e.chip.top).toBe(e.name.top),await l(e.text.scrollWidth).toBeLessThanOrEqual(e.text.clientWidth),await l(e.chip.right).toBeLessThanOrEqual(e.row.right);t&&await l(n.some(e=>e.name.height>e.chip.height)).toBe(!0)}var c,l,u,d,f,p,m,h,g;function _(){return(_=e((()=>{c=t(),a(),n(),{expect:l,within:u}=__STORYBOOK_MODULE_TEST__,d={title:`fleet/StatusRows`,component:r,args:{label:`Environments of the release`,rows:[{key:`production`,name:(0,c.jsx)(`span`,{className:`text-sm font-medium`,children:`Production`}),status:(0,c.jsx)(i,{tone:`ok`,children:`Default`})},{key:`sandbox`,name:(0,c.jsx)(`span`,{className:`text-sm font-medium`,children:`sandbox-for-the-team-that-tests-the-orders-flow-on-each-push`}),status:(0,c.jsx)(i,{tone:`muted`,children:`Not allowed`}),detail:(0,c.jsx)(`p`,{className:`text-xs text-muted`,children:`Changed 2d ago`})},{key:`staging`,name:(0,c.jsx)(`span`,{className:`text-sm font-medium`,children:`Staging`}),status:(0,c.jsx)(i,{tone:`bad`,children:`Not ready · EnvironmentNamespaceSelectorDoesNotMatchAnything`})}]}},f=`ordersprocessingproductioneuwestonebluegreencanaryzeebegateway7d9f8c6b5x2q4z`,p={name:`Labels of different length`,play:({canvasElement:e})=>s(e)},m={name:`Narrow column`,decorators:[e=>(0,c.jsx)(`div`,{className:`max-w-72`,children:(0,c.jsx)(e,{})})],play:({canvasElement:e})=>s(e,!0)},h={name:`Long unbroken values`,decorators:[e=>(0,c.jsx)(`div`,{"data-box":!0,className:`w-60`,children:(0,c.jsx)(e,{})})],args:{rows:[{key:`long`,name:(0,c.jsx)(`span`,{className:`text-sm font-medium`,children:f}),status:(0,c.jsx)(i,{tone:`bad`,children:f}),detail:(0,c.jsx)(`p`,{className:`text-xs text-muted`,children:f})}]},play:async({canvasElement:e})=>{let t=e.querySelector(`[data-box]`);await o(t,t.querySelectorAll(`*`))}},g=[`LabelsOfDifferentLength`,`NarrowColumn`,`LongUnbrokenValues`],p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{
  name: "Labels of different length",
  play: ({
    canvasElement
  }) => expectOneColumn(canvasElement)
}`,...p.parameters?.docs?.source}}},m.parameters={...m.parameters,docs:{...m.parameters?.docs,source:{originalSource:`{
  name: "Narrow column",
  decorators: [Story => <div className="max-w-72">
        <Story />
      </div>],
  play: ({
    canvasElement
  }) => expectOneColumn(canvasElement, true)
}`,...m.parameters?.docs?.source}}},h.parameters={...h.parameters,docs:{...h.parameters?.docs,source:{originalSource:`{
  name: "Long unbroken values",
  decorators: [Story => <div data-box className="w-60">
        <Story />
      </div>],
  args: {
    rows: [{
      key: "long",
      name: <span className="text-sm font-medium">{LONG}</span>,
      status: <ToneChip tone="bad">{LONG}</ToneChip>,
      detail: <p className="text-xs text-muted">{LONG}</p>
    }]
  },
  play: async ({
    canvasElement
  }) => {
    const box = canvasElement.querySelector("[data-box]")!;
    await expectInside(box, box.querySelectorAll("*"));
  }
}`,...h.parameters?.docs?.source}}}})))()}_();export{p as LabelsOfDifferentLength,h as LongUnbrokenValues,m as NarrowColumn,g as __namedExportsOrder,d as default};