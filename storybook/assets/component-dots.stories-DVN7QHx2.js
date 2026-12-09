import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{d as r,h as i,m as a,n as o,s}from"./model-ngVnHdse.js";import{n as c,t as l}from"./component-dots-CNMb-nKj.js";async function u(e,t){await d(e.scrollWidth).toBeLessThanOrEqual(e.clientWidth);let n=e.getBoundingClientRect();for(let e of t){if(e.closest(`.sr-only`))continue;let{left:t,right:r}=e.getBoundingClientRect();await d(t).toBeGreaterThanOrEqual(n.left-.5),await d(r).toBeLessThanOrEqual(n.right+.5)}}var d,f,p,m,h,g,_,v,y,b;function x(){return(x=e((()=>{n(),c(),i(),s(),t(),{expect:d,screen:f,userEvent:p,within:m}=__STORYBOOK_MODULE_TEST__,h={title:`fleet-view/ComponentDots`,component:l,args:{dots:o(a,r).find(e=>e.name===`returns`).components,name:`returns`}},g=`ordersprocessingproductioneuwestonebluegreencanaryzeebegateway7d9f8c6b5x2q4z`,_={name:`Closed`,play:async({canvasElement:e})=>{let t=m(e).getByRole(`button`,{name:/^5 components: /});await d(t).toHaveAttribute(`aria-expanded`,`false`)}},v={name:`Open`,play:async({canvasElement:e})=>{await p.click(m(e).getByRole(`button`));let t=await f.findByRole(`dialog`,{name:`Components of returns`}),n=m(t).getAllByText(/^(Ready|Not ready|Unknown|No status|Not used)$/).map(e=>e.getBoundingClientRect());await d(n).toHaveLength(5);for(let e of n)await d(e.left).toBe(n[0].left)}},y={name:`Long unbroken values`,args:{dots:[{id:`long`,label:g,used:!0,condition:{status:`False`,reason:g,message:g}}]},play:async({canvasElement:e})=>{await p.click(m(e).getByRole(`button`));let t=await f.findByRole(`dialog`);await u(t,t.querySelectorAll(`*`))}},b=[`Closed`,`Open`,`LongUnbrokenValues`],_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
  name: "Closed",
  play: async ({ canvasElement }) => {
    const button = within(canvasElement).getByRole("button", {
      name: /^5 components: /,
    });
    await expect(button).toHaveAttribute("aria-expanded", "false");
  },
}`,..._.parameters?.docs?.source}}},v.parameters={...v.parameters,docs:{...v.parameters?.docs,source:{originalSource:`{
  name: "Open",
  // The states in the list are one column, whatever the length of the
  // component names.
  play: async ({ canvasElement }) => {
    await userEvent.click(within(canvasElement).getByRole("button"));
    const list = await screen.findByRole("dialog", {
      name: "Components of returns",
    });
    const states = within(list)
      .getAllByText(/^(Ready|Not ready|Unknown|No status|Not used)$/)
      .map((state) => state.getBoundingClientRect());
    await expect(states).toHaveLength(5);
    for (const state of states) await expect(state.left).toBe(states[0].left);
  },
}`,...v.parameters?.docs?.source}}},y.parameters={...y.parameters,docs:{...y.parameters?.docs,source:{originalSource:`{
  name: "Long unbroken values",
  args: {
    dots: [
      {
        id: "long",
        label: LONG,
        used: true,
        condition: { status: "False", reason: LONG, message: LONG },
      },
    ],
  },
  play: async ({ canvasElement }) => {
    await userEvent.click(within(canvasElement).getByRole("button"));
    const list = await screen.findByRole("dialog");
    await expectInside(list, list.querySelectorAll("*"));
  },
}`,...y.parameters?.docs?.source}}}})))()}x();export{_ as Closed,y as LongUnbrokenValues,v as Open,b as __namedExportsOrder,h as default};