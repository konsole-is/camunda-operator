import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{d as t,h as n,m as r,n as i,s as a}from"./model-CyNqvBx5.js";import{n as o,t as s}from"./component-dots-CZcZ1MnY.js";async function c(e,t){await l(e.scrollWidth).toBeLessThanOrEqual(e.clientWidth);let n=e.getBoundingClientRect();for(let e of t){if(e.closest(`.sr-only`))continue;let{left:t,right:r}=e.getBoundingClientRect();await l(t).toBeGreaterThanOrEqual(n.left-.5),await l(r).toBeLessThanOrEqual(n.right+.5)}}var l,u,d,f,p,m,h,g,_,v;function y(){return(y=e((()=>{o(),n(),a(),{expect:l,screen:u,userEvent:d,within:f}=__STORYBOOK_MODULE_TEST__,p={title:`fleet-view/ComponentDots`,component:s,args:{dots:i(r,t).find(e=>e.name===`returns`).components,name:`returns`}},m=`ordersprocessingproductioneuwestonebluegreencanaryzeebegateway7d9f8c6b5x2q4z`,h={name:`Closed`,play:async({canvasElement:e})=>{let t=f(e).getByRole(`button`,{name:/^5 components: /});await l(t).toHaveAttribute(`aria-expanded`,`false`)}},g={name:`Open`,play:async({canvasElement:e})=>{await d.click(f(e).getByRole(`button`));let t=await u.findByRole(`dialog`,{name:`Components of returns`}),n=f(t).getAllByText(/^(Ready|Not ready|Unknown|No status|Not used)$/).map(e=>e.getBoundingClientRect());await l(n).toHaveLength(5);for(let e of n)await l(e.left).toBe(n[0].left)}},_={name:`Long unbroken values`,args:{dots:[{id:`long`,label:m,used:!0,condition:{status:`False`,reason:m,message:m}}]},play:async({canvasElement:e})=>{await d.click(f(e).getByRole(`button`));let t=await u.findByRole(`dialog`);await c(t,t.querySelectorAll(`*`))}},v=[`Closed`,`Open`,`LongUnbrokenValues`],h.parameters={...h.parameters,docs:{...h.parameters?.docs,source:{originalSource:`{
  name: "Closed",
  play: async ({
    canvasElement
  }) => {
    const button = within(canvasElement).getByRole("button", {
      name: /^5 components: /
    });
    await expect(button).toHaveAttribute("aria-expanded", "false");
  }
}`,...h.parameters?.docs?.source}}},g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{
  name: "Open",
  // The states in the list are one column, whatever the length of the
  // component names.
  play: async ({
    canvasElement
  }) => {
    await userEvent.click(within(canvasElement).getByRole("button"));
    const list = await screen.findByRole("dialog", {
      name: "Components of returns"
    });
    const states = within(list).getAllByText(/^(Ready|Not ready|Unknown|No status|Not used)$/).map(state => state.getBoundingClientRect());
    await expect(states).toHaveLength(5);
    for (const state of states) await expect(state.left).toBe(states[0].left);
  }
}`,...g.parameters?.docs?.source}}},_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
  name: "Long unbroken values",
  args: {
    dots: [{
      id: "long",
      label: LONG,
      used: true,
      condition: {
        status: "False",
        reason: LONG,
        message: LONG
      }
    }]
  },
  play: async ({
    canvasElement
  }) => {
    await userEvent.click(within(canvasElement).getByRole("button"));
    const list = await screen.findByRole("dialog");
    await expectInside(list, list.querySelectorAll("*"));
  }
}`,..._.parameters?.docs?.source}}}})))()}y();export{h as Closed,_ as LongUnbrokenValues,g as Open,v as __namedExportsOrder,p as default};