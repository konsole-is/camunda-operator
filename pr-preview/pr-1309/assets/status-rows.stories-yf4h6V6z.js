import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./jsx-runtime-CndCZlyt.js";import{n as i,t as a}from"./status-rows-B5KrVZDu.js";import{n as o,r as s}from"./status-chip-CIm-krdz.js";async function c(e,t){await d(e.scrollWidth).toBeLessThanOrEqual(e.clientWidth);let n=e.getBoundingClientRect();for(let e of t){if(e.closest(`.sr-only`))continue;let{left:t,right:r}=e.getBoundingClientRect();await d(t).toBeGreaterThanOrEqual(n.left-.5),await d(r).toBeLessThanOrEqual(n.right+.5)}}async function l(e,t=!1){let n=f(e).getAllByRole(`listitem`).map(e=>{let[t,n]=[...e.children],r=n.firstElementChild,i=r.lastElementChild;return{row:e.getBoundingClientRect(),name:t.getBoundingClientRect(),chip:r.getBoundingClientRect(),dot:r.querySelector(`[aria-hidden]`).getBoundingClientRect(),text:i}});for(let e of n)await d(e.dot.left).toBe(n[0].dot.left),await d(e.text.getBoundingClientRect().left).toBe(n[0].text.getBoundingClientRect().left),await d(e.chip.top).toBe(e.name.top),await d(e.text.scrollWidth).toBeLessThanOrEqual(e.text.clientWidth),await d(e.chip.right).toBeLessThanOrEqual(e.row.right);t&&await d(n.some(e=>e.name.height>e.chip.height)).toBe(!0)}var u,d,f,p,m,h,g,_,v;function y(){return(y=e((()=>{n(),u=r(),s(),i(),t(),{expect:d,within:f}=__STORYBOOK_MODULE_TEST__,p={title:`fleet/StatusRows`,component:a,args:{label:`Environments of the release`,rows:[{key:`production`,name:(0,u.jsx)(`span`,{className:`text-sm font-medium`,children:`Production`}),status:(0,u.jsx)(o,{tone:`ok`,children:`Default`})},{key:`sandbox`,name:(0,u.jsx)(`span`,{className:`text-sm font-medium`,children:`sandbox-for-the-team-that-tests-the-orders-flow-on-each-push`}),status:(0,u.jsx)(o,{tone:`muted`,children:`Not allowed`}),detail:(0,u.jsx)(`p`,{className:`text-xs text-muted`,children:`Changed 2d ago`})},{key:`staging`,name:(0,u.jsx)(`span`,{className:`text-sm font-medium`,children:`Staging`}),status:(0,u.jsx)(o,{tone:`bad`,children:`Not ready · EnvironmentNamespaceSelectorDoesNotMatchAnything`})}]}},m=`ordersprocessingproductioneuwestonebluegreencanaryzeebegateway7d9f8c6b5x2q4z`,h={name:`Labels of different length`,play:({canvasElement:e})=>l(e)},g={name:`Narrow column`,decorators:[e=>(0,u.jsx)(`div`,{className:`max-w-72`,children:(0,u.jsx)(e,{})})],play:({canvasElement:e})=>l(e,!0)},_={name:`Long unbroken values`,decorators:[e=>(0,u.jsx)(`div`,{"data-box":!0,className:`w-60`,children:(0,u.jsx)(e,{})})],args:{rows:[{key:`long`,name:(0,u.jsx)(`span`,{className:`text-sm font-medium`,children:m}),status:(0,u.jsx)(o,{tone:`bad`,children:m}),detail:(0,u.jsx)(`p`,{className:`text-xs text-muted`,children:m})}]},play:async({canvasElement:e})=>{let t=e.querySelector(`[data-box]`);await c(t,t.querySelectorAll(`*`))}},v=[`LabelsOfDifferentLength`,`NarrowColumn`,`LongUnbrokenValues`],h.parameters={...h.parameters,docs:{...h.parameters?.docs,source:{originalSource:`{
  name: "Labels of different length",
  play: ({ canvasElement }) => expectOneColumn(canvasElement),
}`,...h.parameters?.docs?.source}}},g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{
  name: "Narrow column",
  decorators: [
    (Story) => (
      <div className="max-w-72">
        <Story />
      </div>
    ),
  ],
  play: ({ canvasElement }) => expectOneColumn(canvasElement, true),
}`,...g.parameters?.docs?.source}}},_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
  name: "Long unbroken values",
  decorators: [
    (Story) => (
      <div data-box className="w-60">
        <Story />
      </div>
    ),
  ],
  args: {
    rows: [
      {
        key: "long",
        name: <span className="text-sm font-medium">{LONG}</span>,
        status: <ToneChip tone="bad">{LONG}</ToneChip>,
        detail: <p className="text-xs text-muted">{LONG}</p>,
      },
    ],
  },
  play: async ({ canvasElement }) => {
    const box = canvasElement.querySelector("[data-box]")!;
    await expectInside(box, box.querySelectorAll("*"));
  },
}`,..._.parameters?.docs?.source}}}})))()}y();export{h as LabelsOfDifferentLength,_ as LongUnbrokenValues,g as NarrowColumn,v as __namedExportsOrder,p as default};