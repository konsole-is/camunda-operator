import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-JFDTvmPg.js";import{d,h,m,n as o,s}from"./model-CdNN96u3.js";import{n as c,t as l}from"./component-dots-CPcCu6Uh.js";async function u(n,e){await r(n.scrollWidth).toBeLessThanOrEqual(n.clientWidth);let t=n.getBoundingClientRect();for(let n of e){if(n.closest(`.sr-only`))continue;let{left:e,right:d}=n.getBoundingClientRect();await r(e).toBeGreaterThanOrEqual(t.left-.5),await r(d).toBeLessThanOrEqual(t.right+.5)}}var r,f,p,a,i,g,_,v,y,b;function x(){return(x=n((()=>{t(),c(),h(),s(),e(),{expect:r,screen:f,userEvent:p,within:a}=__STORYBOOK_MODULE_TEST__,i={title:`fleet-view/ComponentDots`,component:l,args:{dots:o(m,d).find(n=>n.name===`returns`).components,name:`returns`}},g=`ordersprocessingproductioneuwestonebluegreencanaryzeebegateway7d9f8c6b5x2q4z`,_={name:`Closed`,play:async({canvasElement:n})=>{let e=a(n).getByRole(`button`,{name:/^5 components: /});await r(e).toHaveAttribute(`aria-expanded`,`false`)}},v={name:`Open`,play:async({canvasElement:n})=>{await p.click(a(n).getByRole(`button`));let e=await f.findByRole(`dialog`,{name:`Components of returns`}),t=a(e).getAllByText(/^(Ready|Not ready|Unknown|No status|Not used)$/).map(n=>n.getBoundingClientRect());await r(t).toHaveLength(5);for(let n of t)await r(n.left).toBe(t[0].left)}},y={name:`Long unbroken values`,args:{dots:[{id:`long`,label:g,used:!0,condition:{status:`False`,reason:g,message:g}}]},play:async({canvasElement:n})=>{await p.click(a(n).getByRole(`button`));let e=await f.findByRole(`dialog`);await u(e,e.querySelectorAll(`*`))}},b=[`Closed`,`Open`,`LongUnbrokenValues`],_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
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
}`,...y.parameters?.docs?.source}}}})))()}x();export{_ as Closed,y as LongUnbrokenValues,v as Open,b as __namedExportsOrder,i as default};