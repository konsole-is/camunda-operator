import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{n as r,t as i}from"./not-attached-chip-Bh8I-Vxe.js";import{n as a,t as o}from"./fixtures-DzJgzsfg.js";async function s(e,t){await c(e.scrollWidth).toBeLessThanOrEqual(e.clientWidth);let n=e.getBoundingClientRect();for(let e of t){if(e.closest(`.sr-only`))continue;let{left:t,right:r}=e.getBoundingClientRect();await c(t).toBeGreaterThanOrEqual(n.left-.5),await c(r).toBeLessThanOrEqual(n.right+.5)}}var c,l,u,d,f,p,m;function h(){return(h=e((()=>{n(),o(),r(),t(),{expect:c,screen:l}=__STORYBOOK_MODULE_TEST__,u={title:`planes/NotAttachedChip`,component:i,args:{clusters:a}},d=`ordersprocessingproductioneuwestonebluegreencanaryzeebegateway7d9f8c6b5x2q4z`,f={name:`Open`,args:{defaultOpen:!0}},p={name:`Long unbroken values`,args:{defaultOpen:!0,clusters:[{namespace:d,name:d,reason:d,message:d}]},play:async()=>{let e=await l.findByRole(`dialog`);await s(e,e.querySelectorAll(`*`))}},m=[`Open`,`LongUnbrokenValues`],f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{ name: "Open", args: { defaultOpen: true } }`,...f.parameters?.docs?.source}}},p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{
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