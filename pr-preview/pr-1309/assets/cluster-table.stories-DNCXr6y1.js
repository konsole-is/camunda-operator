import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{d as r,h as i,m as a,n as o,s}from"./model-CW4pTlkC.js";import{r as c,t as l}from"./cluster-table-Dh63BcdW.js";async function u(e,t){await d(e.scrollWidth).toBeLessThanOrEqual(e.clientWidth);let n=e.getBoundingClientRect();for(let e of t){if(e.closest(`.sr-only`))continue;let{left:t,right:r}=e.getBoundingClientRect();await d(t).toBeGreaterThanOrEqual(n.left-.5),await d(r).toBeLessThanOrEqual(n.right+.5)}}var d,f,p,m,h,g,_;function v(){return(v=e((()=>{n(),c(),i(),s(),t(),{expect:d,within:f}=__STORYBOOK_MODULE_TEST__,p={title:`fleet-view/ClusterTable`,component:l},m=`ordersprocessingproductioneuwestonebluegreencanaryzeebegateway7d9f8c6b5x2q4z`,h={name:`Mixed states`,args:{label:`Production`,rows:o(a,r),warnings:new Map,now:r}},g={name:`Long unbroken values`,args:{label:`Production`,rows:o(a,r).slice(0,1).map(e=>({...e,ready:{status:`False`,reason:m,message:m}})),warnings:new Map(o(a,r).slice(0,1).map(e=>[e.id,[{kind:`request`,severity:`Error`,label:m,detail:m},{kind:`backup`,severity:`Warning`,label:`Backup failed`,detail:m}]])),now:r},play:async({canvasElement:e})=>{for(let t of f(e).getAllByRole(`cell`))await u(t,t.querySelectorAll(`*`))}},_=[`MixedStates`,`LongUnbrokenValues`],h.parameters={...h.parameters,docs:{...h.parameters?.docs,source:{originalSource:`{
  name: "Mixed states",
  args: {
    label: "Production",
    rows: clusterRows(fleet, NOW),
    warnings: new Map(),
    now: NOW,
  },
}`,...h.parameters?.docs?.source}}},g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{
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
}`,...g.parameters?.docs?.source}}}})))()}v();export{g as LongUnbrokenValues,h as MixedStates,_ as __namedExportsOrder,p as default};