import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{n as r,t as i}from"./not-attached-chip-Cl0C7Y61.js";import{n as a,t as o}from"./fixtures-BhWiGh-R.js";async function s(n,e){await c(n.scrollWidth).toBeLessThanOrEqual(n.clientWidth);let t=n.getBoundingClientRect();for(let n of e){if(n.closest(`.sr-only`))continue;let{left:e,right:r}=n.getBoundingClientRect();await c(e).toBeGreaterThanOrEqual(t.left-.5),await c(r).toBeLessThanOrEqual(t.right+.5)}}var c,l,u,d,f,p,m;function h(){return(h=n((()=>{t(),o(),r(),e(),{expect:c,screen:l}=__STORYBOOK_MODULE_TEST__,u={title:`planes/NotAttachedChip`,component:i,args:{clusters:a}},d=`ordersprocessingproductioneuwestonebluegreencanaryzeebegateway7d9f8c6b5x2q4z`,f={name:`Open`,args:{defaultOpen:!0}},p={name:`Long unbroken values`,args:{defaultOpen:!0,clusters:[{namespace:d,name:d,reason:d,message:d}]},play:async()=>{let n=await l.findByRole(`dialog`);await s(n,n.querySelectorAll(`*`))}},m=[`Open`,`LongUnbrokenValues`],f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{ name: "Open", args: { defaultOpen: true } }`,...f.parameters?.docs?.source}}},p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{
  name: "Long unbroken values",
  args: {
    defaultOpen: true,
    clusters: [{ namespace: LONG, name: LONG, reason: LONG, message: LONG }],
  },
  play: async () => {
    const list = await screen.findByRole("dialog");
    await expectInside(list, list.querySelectorAll("*"));
  },
}`,...p.parameters?.docs?.source}}}})))()}h();export{p as LongUnbrokenValues,f as Open,m as __namedExportsOrder,u as default};