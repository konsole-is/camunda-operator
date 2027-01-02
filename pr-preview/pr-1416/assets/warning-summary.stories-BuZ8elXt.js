import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-JFDTvmPg.js";import{t as a}from"./jsx-runtime-CGaD2xCj.js";import{n as i,r}from"./warning-summary-CBxz_IEH.js";async function o(n,e){await c(n.scrollWidth).toBeLessThanOrEqual(n.clientWidth);let t=n.getBoundingClientRect();for(let n of e){if(n.closest(`.sr-only`))continue;let{left:e,right:a}=n.getBoundingClientRect();await c(e).toBeGreaterThanOrEqual(t.left-.5),await c(a).toBeLessThanOrEqual(t.right+.5)}}var s,c,l,u,d,f,p,m,h,g,_,v,y,b,x;function S(){return(S=n((()=>{t(),s=a(),r(),e(),{expect:c,screen:l,userEvent:u,within:d}=__STORYBOOK_MODULE_TEST__,f=`2026-11-10T12:00:00Z`,p=[{kind:`restarts`,severity:`Warning`,label:`Restarts`,detail:`Container zeebe of pod orders-zeebe-1 restarted 5 times`,since:`2026-11-10T11:55:00Z`},{kind:`memory`,severity:`Error`,label:`Near memory limit`,detail:`Pod orders-zeebe-0 uses 93 % of its memory limit`},{kind:`backpressure`,severity:`Warning`,label:`Backpressure`,detail:`The brokers dropped 4 % of the requests in the last 5 minutes`}],m={title:`fleet-view/WarningSummary`,component:i,args:{warnings:p,name:`orders`,now:f}},h=`ordersprocessingproductioneuwestonebluegreencanaryzeebegateway7d9f8c6b5x2q4z`,g={name:`One warning`,args:{warnings:p.slice(0,1)},play:async({canvasElement:n})=>{let e=d(n).getByRole(`button`,{name:`1 warning: Warning: Restarts`});await c(e).toHaveAttribute(`aria-expanded`,`false`)}},_={name:`One warning, open`,args:{warnings:p.slice(0,1)},play:async({canvasElement:n})=>{await u.click(d(n).getByRole(`button`)),await l.findByRole(`dialog`,{name:`Warnings of orders`})}},v={name:`Several warnings`,play:async({canvasElement:n})=>{let e=d(n).getByRole(`button`,{name:`3 warnings, most severe: Error: Near memory limit`});await c(e).toHaveAttribute(`aria-expanded`,`false`)}},y={name:`Several warnings, open`,play:async({canvasElement:n})=>{await u.click(d(n).getByRole(`button`));let e=await l.findByRole(`dialog`,{name:`Warnings of orders`});await c(d(e).getAllByRole(`listitem`)).toHaveLength(3)}},b={name:`Long unbroken values`,decorators:[n=>(0,s.jsx)(`div`,{"data-box":!0,className:`w-48`,children:(0,s.jsx)(n,{})})],args:{warnings:[{kind:`request`,severity:`Error`,label:h,detail:h},{kind:`request`,severity:`Warning`,label:`Restarts`,detail:h}]},play:async({canvasElement:n})=>{let e=n.querySelector(`[data-box]`);await o(e,e.querySelectorAll(`*`)),await u.click(d(n).getByRole(`button`));let t=await l.findByRole(`dialog`);await o(t,t.querySelectorAll(`*`))}},x=[`OneWarning`,`OneWarningOpen`,`SeveralWarnings`,`SeveralWarningsOpen`,`LongUnbrokenValues`],g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{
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