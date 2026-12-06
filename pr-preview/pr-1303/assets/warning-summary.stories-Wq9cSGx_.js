import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,r as n}from"./warning-summary-CaMYadRK.js";var r,i,a,o,s,c,l,u,d,f,p,m;function h(){return(h=e((()=>{n(),{expect:r,screen:i,userEvent:a,within:o}=__STORYBOOK_MODULE_TEST__,s=`2026-11-10T12:00:00Z`,c=[{kind:`restarts`,severity:`Warning`,label:`Restarts`,detail:`Container zeebe of pod orders-zeebe-1 restarted 5 times`,since:`2026-11-10T11:55:00Z`},{kind:`memory`,severity:`Error`,label:`Near memory limit`,detail:`Pod orders-zeebe-0 uses 93 % of its memory limit`},{kind:`backpressure`,severity:`Warning`,label:`Backpressure`,detail:`The brokers dropped 4 % of the requests in the last 5 minutes`}],l={title:`fleet-view/WarningSummary`,component:t,args:{warnings:c,name:`orders`,now:s}},u={name:`One warning`,args:{warnings:c.slice(0,1)},play:async({canvasElement:e})=>{let t=o(e).getByRole(`button`,{name:`1 warning: Warning: Restarts`});await r(t).toHaveAttribute(`aria-expanded`,`false`)}},d={name:`One warning, open`,args:{warnings:c.slice(0,1)},play:async({canvasElement:e})=>{await a.click(o(e).getByRole(`button`)),await i.findByRole(`dialog`,{name:`Warnings of orders`})}},f={name:`Several warnings`,play:async({canvasElement:e})=>{let t=o(e).getByRole(`button`,{name:`3 warnings, most severe: Error: Near memory limit`});await r(t).toHaveAttribute(`aria-expanded`,`false`)}},p={name:`Several warnings, open`,play:async({canvasElement:e})=>{await a.click(o(e).getByRole(`button`));let t=await i.findByRole(`dialog`,{name:`Warnings of orders`});await r(o(t).getAllByRole(`listitem`)).toHaveLength(3)}},m=[`OneWarning`,`OneWarningOpen`,`SeveralWarnings`,`SeveralWarningsOpen`],u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{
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
}`,...u.parameters?.docs?.source}}},d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{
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
}`,...d.parameters?.docs?.source}}},f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "Several warnings",
  play: async ({
    canvasElement
  }) => {
    const button = within(canvasElement).getByRole("button", {
      name: "3 warnings, most severe: Error: Near memory limit"
    });
    await expect(button).toHaveAttribute("aria-expanded", "false");
  }
}`,...f.parameters?.docs?.source}}},p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{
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
}`,...p.parameters?.docs?.source}}}})))()}h();export{u as OneWarning,d as OneWarningOpen,f as SeveralWarnings,p as SeveralWarningsOpen,m as __namedExportsOrder,l as default};