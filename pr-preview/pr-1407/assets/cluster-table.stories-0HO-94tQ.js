import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-JFDTvmPg.js";import{d,h,m,n as o,s}from"./model-BsJI_oFc.js";import{r,t as l}from"./cluster-table-BUu8AetB.js";async function u(n,e){await c(n.scrollWidth).toBeLessThanOrEqual(n.clientWidth);let t=n.getBoundingClientRect();for(let n of e){if(n.closest(`.sr-only`))continue;let{left:e,right:d}=n.getBoundingClientRect();await c(e).toBeGreaterThanOrEqual(t.left-.5),await c(d).toBeLessThanOrEqual(t.right+.5)}}var c,f,p,a,i,g,_;function v(){return(v=n((()=>{t(),r(),h(),s(),e(),{expect:c,within:f}=__STORYBOOK_MODULE_TEST__,p={title:`fleet-view/ClusterTable`,component:l},a=`ordersprocessingproductioneuwestonebluegreencanaryzeebegateway7d9f8c6b5x2q4z`,i={name:`Mixed states`,args:{label:`Production`,rows:o(m,d),warnings:new Map,now:d}},g={name:`Long unbroken values`,args:{label:`Production`,rows:o(m,d).slice(0,1).map(n=>({...n,ready:{status:`False`,reason:a,message:a}})),warnings:new Map(o(m,d).slice(0,1).map(n=>[n.id,[{kind:`request`,severity:`Error`,label:a,detail:a},{kind:`backup`,severity:`Warning`,label:`Backup failed`,detail:a}]])),now:d},play:async({canvasElement:n})=>{for(let e of f(n).getAllByRole(`cell`))await u(e,e.querySelectorAll(`*`))}},_=[`MixedStates`,`LongUnbrokenValues`],i.parameters={...i.parameters,docs:{...i.parameters?.docs,source:{originalSource:`{
  name: "Mixed states",
  args: {
    label: "Production",
    rows: clusterRows(fleet, NOW),
    warnings: new Map(),
    now: NOW,
  },
}`,...i.parameters?.docs?.source}}},g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{
  name: "Long unbroken values",
  args: {
    label: "Production",
    rows: clusterRows(fleet, NOW)
      .slice(0, 1)
      .map((row) => ({
        ...row,
        ready: { status: "False", reason: LONG, message: LONG },
      })),
    warnings: new Map(
      clusterRows(fleet, NOW)
        .slice(0, 1)
        .map((row) => [
          row.id,
          [
            { kind: "request", severity: "Error", label: LONG, detail: LONG },
            {
              kind: "backup",
              severity: "Warning",
              label: "Backup failed",
              detail: LONG,
            },
          ],
        ]),
    ),
    now: NOW,
  },
  // Each cell holds its content, the chip and the button of the warnings
  // too.
  play: async ({ canvasElement }) => {
    for (const cell of within(canvasElement).getAllByRole("cell"))
      await expectInside(cell, cell.querySelectorAll("*"));
  },
}`,...g.parameters?.docs?.source}}}})))()}v();export{g as LongUnbrokenValues,i as MixedStates,_ as __namedExportsOrder,p as default};