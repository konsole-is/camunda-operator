import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";import{n,r}from"./warning-summary-D0qJnFrr.js";async function i(e,t){await o(e.scrollWidth).toBeLessThanOrEqual(e.clientWidth);let n=e.getBoundingClientRect();for(let e of t){if(e.closest(`.sr-only`))continue;let{left:t,right:r}=e.getBoundingClientRect();await o(t).toBeGreaterThanOrEqual(n.left-.5),await o(r).toBeLessThanOrEqual(n.right+.5)}}var a,o,s,c,l,u,d,f,p,m,h,g,_,v,y;function b(){return(b=e((()=>{a=t(),r(),{expect:o,screen:s,userEvent:c,within:l}=__STORYBOOK_MODULE_TEST__,u=`2026-11-10T12:00:00Z`,d=[{kind:`restarts`,severity:`Warning`,label:`Restarts`,detail:`Container zeebe of pod orders-zeebe-1 restarted 5 times`,since:`2026-11-10T11:55:00Z`},{kind:`memory`,severity:`Error`,label:`Near memory limit`,detail:`Pod orders-zeebe-0 uses 93 % of its memory limit`},{kind:`backpressure`,severity:`Warning`,label:`Backpressure`,detail:`The brokers dropped 4 % of the requests in the last 5 minutes`}],f={title:`fleet-view/WarningSummary`,component:n,args:{warnings:d,name:`orders`,now:u}},p=`ordersprocessingproductioneuwestonebluegreencanaryzeebegateway7d9f8c6b5x2q4z`,m={name:`One warning`,args:{warnings:d.slice(0,1)},play:async({canvasElement:e})=>{let t=l(e).getByRole(`button`,{name:`1 warning: Warning: Restarts`});await o(t).toHaveAttribute(`aria-expanded`,`false`)}},h={name:`One warning, open`,args:{warnings:d.slice(0,1)},play:async({canvasElement:e})=>{await c.click(l(e).getByRole(`button`)),await s.findByRole(`dialog`,{name:`Warnings of orders`})}},g={name:`Several warnings`,play:async({canvasElement:e})=>{let t=l(e).getByRole(`button`,{name:`3 warnings, most severe: Error: Near memory limit`});await o(t).toHaveAttribute(`aria-expanded`,`false`)}},_={name:`Several warnings, open`,play:async({canvasElement:e})=>{await c.click(l(e).getByRole(`button`));let t=await s.findByRole(`dialog`,{name:`Warnings of orders`});await o(l(t).getAllByRole(`listitem`)).toHaveLength(3)}},v={name:`Long unbroken values`,decorators:[e=>(0,a.jsx)(`div`,{"data-box":!0,className:`w-48`,children:(0,a.jsx)(e,{})})],args:{warnings:[{kind:`request`,severity:`Error`,label:p,detail:p},{kind:`request`,severity:`Warning`,label:`Restarts`,detail:p}]},play:async({canvasElement:e})=>{let t=e.querySelector(`[data-box]`);await i(t,t.querySelectorAll(`*`)),await c.click(l(e).getByRole(`button`));let n=await s.findByRole(`dialog`);await i(n,n.querySelectorAll(`*`))}},y=[`OneWarning`,`OneWarningOpen`,`SeveralWarnings`,`SeveralWarningsOpen`,`LongUnbrokenValues`],m.parameters={...m.parameters,docs:{...m.parameters?.docs,source:{originalSource:`{
  name: "One warning",
  args: {
    warnings: warnings.slice(0, 1)
  },
  play: async ({
    canvasElement
  }) => {
    const button = within(canvasElement).getByRole("button", {
      name: "1 warning: Warning: Restarts"
    });
    await expect(button).toHaveAttribute("aria-expanded", "false");
  }
}`,...m.parameters?.docs?.source}}},h.parameters={...h.parameters,docs:{...h.parameters?.docs,source:{originalSource:`{
  name: "One warning, open",
  args: {
    warnings: warnings.slice(0, 1)
  },
  play: async ({
    canvasElement
  }) => {
    await userEvent.click(within(canvasElement).getByRole("button"));
    await screen.findByRole("dialog", {
      name: "Warnings of orders"
    });
  }
}`,...h.parameters?.docs?.source}}},g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{
  name: "Several warnings",
  play: async ({
    canvasElement
  }) => {
    const button = within(canvasElement).getByRole("button", {
      name: "3 warnings, most severe: Error: Near memory limit"
    });
    await expect(button).toHaveAttribute("aria-expanded", "false");
  }
}`,...g.parameters?.docs?.source}}},_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
  name: "Several warnings, open",
  play: async ({
    canvasElement
  }) => {
    await userEvent.click(within(canvasElement).getByRole("button"));
    const list = await screen.findByRole("dialog", {
      name: "Warnings of orders"
    });
    await expect(within(list).getAllByRole("listitem")).toHaveLength(3);
  }
}`,..._.parameters?.docs?.source}}},v.parameters={...v.parameters,docs:{...v.parameters?.docs,source:{originalSource:`{
  name: "Long unbroken values",
  decorators: [Story => <div data-box className="w-48">
        <Story />
      </div>],
  args: {
    warnings: [{
      kind: "request",
      severity: "Error",
      label: LONG,
      detail: LONG
    }, {
      kind: "request",
      severity: "Warning",
      label: "Restarts",
      detail: LONG
    }]
  },
  play: async ({
    canvasElement
  }) => {
    const box = canvasElement.querySelector("[data-box]")!;
    await expectInside(box, box.querySelectorAll("*"));
    await userEvent.click(within(canvasElement).getByRole("button"));
    const list = await screen.findByRole("dialog");
    await expectInside(list, list.querySelectorAll("*"));
  }
}`,...v.parameters?.docs?.source}}}})))()}b();export{v as LongUnbrokenValues,m as OneWarning,h as OneWarningOpen,g as SeveralWarnings,_ as SeveralWarningsOpen,y as __namedExportsOrder,f as default};