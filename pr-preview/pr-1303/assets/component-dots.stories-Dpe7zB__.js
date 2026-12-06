import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{d as t,h as n,m as r,n as i,s as a}from"./model-DNwsug1s.js";import{n as o,t as s}from"./component-dots-B8DhWtrI.js";var c,l,u,d,f,p,m,h;function g(){return(g=e((()=>{o(),n(),a(),{expect:c,screen:l,userEvent:u,within:d}=__STORYBOOK_MODULE_TEST__,f={title:`fleet-view/ComponentDots`,component:s,args:{dots:i(r,t).find(e=>e.name===`returns`).components,name:`returns`}},p={name:`Closed`,play:async({canvasElement:e})=>{let t=d(e).getByRole(`button`,{name:/^5 components: /});await c(t).toHaveAttribute(`aria-expanded`,`false`)}},m={name:`Open`,play:async({canvasElement:e})=>{await u.click(d(e).getByRole(`button`));let t=await l.findByRole(`dialog`,{name:`Components of returns`}),n=d(t).getAllByText(/^(Ready|Not ready|Unknown|No status|Not used)$/).map(e=>e.getBoundingClientRect());await c(n).toHaveLength(5);for(let e of n)await c(e.left).toBe(n[0].left)}},h=[`Closed`,`Open`],p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{
  name: "Closed",
  play: async ({
    canvasElement
  }) => {
    const button = within(canvasElement).getByRole("button", {
      name: /^5 components: /
    });
    await expect(button).toHaveAttribute("aria-expanded", "false");
  }
}`,...p.parameters?.docs?.source}}},m.parameters={...m.parameters,docs:{...m.parameters?.docs,source:{originalSource:`{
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
}`,...m.parameters?.docs?.source}}}})))()}g();export{p as Closed,m as Open,h as __namedExportsOrder,f as default};