import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{d as t,h as n,m as r,n as i,s as a}from"./model-CyNqvBx5.js";import{r as o,t as s}from"./cluster-table-DVVpbnfi.js";async function c(e,t){await l(e.scrollWidth).toBeLessThanOrEqual(e.clientWidth);let n=e.getBoundingClientRect();for(let e of t){if(e.closest(`.sr-only`))continue;let{left:t,right:r}=e.getBoundingClientRect();await l(t).toBeGreaterThanOrEqual(n.left-.5),await l(r).toBeLessThanOrEqual(n.right+.5)}}var l,u,d,f,p,m,h;function g(){return(g=e((()=>{o(),n(),a(),{expect:l,within:u}=__STORYBOOK_MODULE_TEST__,d={title:`fleet-view/ClusterTable`,component:s},f=`ordersprocessingproductioneuwestonebluegreencanaryzeebegateway7d9f8c6b5x2q4z`,p={name:`Mixed states`,args:{label:`Production`,rows:i(r,t),warnings:new Map,now:t}},m={name:`Long unbroken values`,args:{label:`Production`,rows:i(r,t).slice(0,1).map(e=>({...e,ready:{status:`False`,reason:f,message:f}})),warnings:new Map(i(r,t).slice(0,1).map(e=>[e.id,[{kind:`request`,severity:`Error`,label:f,detail:f},{kind:`backup`,severity:`Warning`,label:`Backup failed`,detail:f}]])),now:t},play:async({canvasElement:e})=>{for(let t of u(e).getAllByRole(`cell`))await c(t,t.querySelectorAll(`*`))}},h=[`MixedStates`,`LongUnbrokenValues`],p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{
  name: "Mixed states",
  args: {
    label: "Production",
    rows: clusterRows(fleet, NOW),
    warnings: new Map(),
    now: NOW
  }
}`,...p.parameters?.docs?.source}}},m.parameters={...m.parameters,docs:{...m.parameters?.docs,source:{originalSource:`{
  name: "Long unbroken values",
  args: {
    label: "Production",
    rows: clusterRows(fleet, NOW).slice(0, 1).map(row => ({
      ...row,
      ready: {
        status: "False",
        reason: LONG,
        message: LONG
      }
    })),
    warnings: new Map(clusterRows(fleet, NOW).slice(0, 1).map(row => [row.id, [{
      kind: "request",
      severity: "Error",
      label: LONG,
      detail: LONG
    }, {
      kind: "backup",
      severity: "Warning",
      label: "Backup failed",
      detail: LONG
    }]])),
    now: NOW
  },
  // Each cell holds its content, the chip and the button of the warnings
  // too.
  play: async ({
    canvasElement
  }) => {
    for (const cell of within(canvasElement).getAllByRole("cell")) await expectInside(cell, cell.querySelectorAll("*"));
  }
}`,...m.parameters?.docs?.source}}}})))()}g();export{m as LongUnbrokenValues,p as MixedStates,h as __namedExportsOrder,d as default};