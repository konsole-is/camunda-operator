import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./not-attached-chip-CGcamMTv.js";import{n as r,t as i}from"./fixtures-gH9Tu0N4.js";async function a(e,t){await o(e.scrollWidth).toBeLessThanOrEqual(e.clientWidth);let n=e.getBoundingClientRect();for(let e of t){if(e.closest(`.sr-only`))continue;let{left:t,right:r}=e.getBoundingClientRect();await o(t).toBeGreaterThanOrEqual(n.left-.5),await o(r).toBeLessThanOrEqual(n.right+.5)}}var o,s,c,l,u,d,f;function p(){return(p=e((()=>{i(),t(),{expect:o,screen:s}=__STORYBOOK_MODULE_TEST__,c={title:`planes/NotAttachedChip`,component:n,args:{clusters:r}},l=`ordersprocessingproductioneuwestonebluegreencanaryzeebegateway7d9f8c6b5x2q4z`,u={name:`Open`,args:{defaultOpen:!0}},d={name:`Long unbroken values`,args:{defaultOpen:!0,clusters:[{namespace:l,name:l,reason:l,message:l}]},play:async()=>{let e=await s.findByRole(`dialog`);await a(e,e.querySelectorAll(`*`))}},f=[`Open`,`LongUnbrokenValues`],u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{
  name: "Open",
  args: {
    defaultOpen: true
  }
}`,...u.parameters?.docs?.source}}},d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{
  name: "Long unbroken values",
  args: {
    defaultOpen: true,
    clusters: [{
      namespace: LONG,
      name: LONG,
      reason: LONG,
      message: LONG
    }]
  },
  play: async () => {
    const list = await screen.findByRole("dialog");
    await expectInside(list, list.querySelectorAll("*"));
  }
}`,...d.parameters?.docs?.source}}}})))()}p();export{d as LongUnbrokenValues,u as Open,f as __namedExportsOrder,c as default};