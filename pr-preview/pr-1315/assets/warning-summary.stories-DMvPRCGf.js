import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./jsx-runtime-CndCZlyt.js";import{n as i,r as a}from"./warning-summary-XRPsoRKx.js";async function o(e,t){await c(e.scrollWidth).toBeLessThanOrEqual(e.clientWidth);let n=e.getBoundingClientRect();for(let e of t){if(e.closest(`.sr-only`))continue;let{left:t,right:r}=e.getBoundingClientRect();await c(t).toBeGreaterThanOrEqual(n.left-.5),await c(r).toBeLessThanOrEqual(n.right+.5)}}var s,c,l,u,d,f,p,m,h,g,_,v,y,b,x;function S(){return(S=e((()=>{n(),s=r(),a(),t(),{expect:c,screen:l,userEvent:u,within:d}=__STORYBOOK_MODULE_TEST__,f=`2026-11-10T12:00:00Z`,p=[{kind:`restarts`,severity:`Warning`,label:`Restarts`,detail:`Container zeebe of pod orders-zeebe-1 restarted 5 times`,since:`2026-11-10T11:55:00Z`},{kind:`memory`,severity:`Error`,label:`Near memory limit`,detail:`Pod orders-zeebe-0 uses 93 % of its memory limit`},{kind:`backpressure`,severity:`Warning`,label:`Backpressure`,detail:`The brokers dropped 4 % of the requests in the last 5 minutes`}],m={title:`fleet-view/WarningSummary`,component:i,args:{warnings:p,name:`orders`,now:f}},h=`ordersprocessingproductioneuwestonebluegreencanaryzeebegateway7d9f8c6b5x2q4z`,g={name:`One warning`,args:{warnings:p.slice(0,1)},play:async({canvasElement:e})=>{let t=d(e).getByRole(`button`,{name:`1 warning: Warning: Restarts`});await c(t).toHaveAttribute(`aria-expanded`,`false`)}},_={name:`One warning, open`,args:{warnings:p.slice(0,1)},play:async({canvasElement:e})=>{await u.click(d(e).getByRole(`button`)),await l.findByRole(`dialog`,{name:`Warnings of orders`})}},v={name:`Several warnings`,play:async({canvasElement:e})=>{let t=d(e).getByRole(`button`,{name:`3 warnings, most severe: Error: Near memory limit`});await c(t).toHaveAttribute(`aria-expanded`,`false`)}},y={name:`Several warnings, open`,play:async({canvasElement:e})=>{await u.click(d(e).getByRole(`button`));let t=await l.findByRole(`dialog`,{name:`Warnings of orders`});await c(d(t).getAllByRole(`listitem`)).toHaveLength(3)}},b={name:`Long unbroken values`,decorators:[e=>(0,s.jsx)(`div`,{"data-box":!0,className:`w-48`,children:(0,s.jsx)(e,{})})],args:{warnings:[{kind:`request`,severity:`Error`,label:h,detail:h},{kind:`request`,severity:`Warning`,label:`Restarts`,detail:h}]},play:async({canvasElement:e})=>{let t=e.querySelector(`[data-box]`);await o(t,t.querySelectorAll(`*`)),await u.click(d(e).getByRole(`button`));let n=await l.findByRole(`dialog`);await o(n,n.querySelectorAll(`*`))}},x=[`OneWarning`,`OneWarningOpen`,`SeveralWarnings`,`SeveralWarningsOpen`,`LongUnbrokenValues`],g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{
  name: "One warning",
  args: { warnings: warnings.slice(0, 1) },
  play: async ({ canvasElement }) => {
    const button = within(canvasElement).getByRole("button", {
      name: "1 warning: Warning: Restarts",
    });
    await expect(button).toHaveAttribute("aria-expanded", "false");
  },
}`,...g.parameters?.docs?.source}}},_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
  name: "One warning, open",
  args: { warnings: warnings.slice(0, 1) },
  play: async ({ canvasElement }) => {
    await userEvent.click(within(canvasElement).getByRole("button"));
    await screen.findByRole("dialog", { name: "Warnings of orders" });
  },
}`,..._.parameters?.docs?.source}}},v.parameters={...v.parameters,docs:{...v.parameters?.docs,source:{originalSource:`{
  name: "Several warnings",
  play: async ({ canvasElement }) => {
    const button = within(canvasElement).getByRole("button", {
      name: "3 warnings, most severe: Error: Near memory limit",
    });
    await expect(button).toHaveAttribute("aria-expanded", "false");
  },
}`,...v.parameters?.docs?.source}}},y.parameters={...y.parameters,docs:{...y.parameters?.docs,source:{originalSource:`{
  name: "Several warnings, open",
  play: async ({ canvasElement }) => {
    await userEvent.click(within(canvasElement).getByRole("button"));
    const list = await screen.findByRole("dialog", {
      name: "Warnings of orders",
    });
    await expect(within(list).getAllByRole("listitem")).toHaveLength(3);
  },
}`,...y.parameters?.docs?.source}}},b.parameters={...b.parameters,docs:{...b.parameters?.docs,source:{originalSource:`{
  name: "Long unbroken values",
  decorators: [
    (Story) => (
      <div data-box className="w-48">
        <Story />
      </div>
    ),
  ],
  args: {
    warnings: [
      { kind: "request", severity: "Error", label: LONG, detail: LONG },
      { kind: "request", severity: "Warning", label: "Restarts", detail: LONG },
    ],
  },
  play: async ({ canvasElement }) => {
    const box = canvasElement.querySelector("[data-box]")!;
    await expectInside(box, box.querySelectorAll("*"));
    await userEvent.click(within(canvasElement).getByRole("button"));
    const list = await screen.findByRole("dialog");
    await expectInside(list, list.querySelectorAll("*"));
  },
}`,...b.parameters?.docs?.source}}}})))()}S();export{b as LongUnbrokenValues,g as OneWarning,_ as OneWarningOpen,v as SeveralWarnings,y as SeveralWarningsOpen,x as __namedExportsOrder,m as default};