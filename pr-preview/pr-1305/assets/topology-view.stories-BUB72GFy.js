import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";import{o as n,x as r}from"./labels-B2zybmgY.js";import{n as i,o as a}from"./topology-6TEpAp4v.js";import{n as o,r as s}from"./topology-view-Ds7J9fTR.js";function c(e,t,r,i=!1){return{kind:`Pod`,metadata:{name:e,labels:{[n]:t},deletionTimestamp:i?`2026-10-18T10:00:00Z`:void 0},status:r}}async function l(e,t){await d(e.scrollWidth).toBeLessThanOrEqual(e.clientWidth);let n=e.getBoundingClientRect();for(let e of t){if(e.closest(`.sr-only`))continue;let{left:t,right:r}=e.getBoundingClientRect();await d(t).toBeGreaterThanOrEqual(n.left-.5),await d(r).toBeLessThanOrEqual(n.right+.5)}}var u,d,f,p,m,h,g,_,v,y,b,x;function S(){return(S=e((()=>{u=t(),r(),i(),s(),{expect:d,within:f}=__STORYBOOK_MODULE_TEST__,p={phase:`Running`,conditions:[{type:`Ready`,status:`True`}]},m=e=>({phase:`Pending`,containerStatuses:[{name:`zeebe`,image:`camunda/zeebe`,imageID:``,ready:!1,restartCount:4,state:{waiting:{reason:e}}}]}),h={title:`cluster/TopologyView`,component:o},g=`ordersprocessingproductioneuwestonebluegreencanaryzeebegateway7d9f8c6b5x2q4z`,_={name:`Standalone gateway`,args:{boxes:a({},[c(`orders-zeebe-0`,`zeebe`,p),c(`orders-zeebe-1`,`zeebe`,p),c(`orders-zeebe-2`,`zeebe`,p),c(`orders-gateway-7d9f-x2`,`gateway`,p)])}},v={name:`Embedded gateway`,args:{boxes:a({gateway:{mode:`Embedded`},connectors:{enabled:!0}},[c(`orders-zeebe-0`,`zeebe`,p),c(`orders-connectors-5c-a1`,`connectors`,p)])}},y={name:`Pods in every state`,args:{boxes:a({operate:{mode:`Standalone`}},[c(`orders-zeebe-0`,`zeebe`,p),c(`orders-zeebe-1`,`zeebe`,m(`CrashLoopBackOff`)),c(`orders-zeebe-2`,`zeebe`,m(`ContainerCreating`)),c(`orders-gateway-7d9f-x2`,`gateway`,{phase:`Failed`}),c(`orders-gateway-7d9f-y3`,`gateway`,p,!0)])}},b={name:`Long pod names`,decorators:[e=>(0,u.jsx)(`div`,{className:`w-56`,children:(0,u.jsx)(e,{})})],args:{boxes:a({},[c(`${g}-0`,`zeebe`,m(`CrashLoopBackOffWithAVeryLongReason`)),c(`orders-zeebe-1`,`zeebe`,p)])},play:async({canvasElement:e})=>{let t=f(e).getByRole(`list`,{name:/^Pods of /});await l(t.closest(`li`),t.querySelectorAll(`*`))}},x=[`StandaloneGateway`,`EmbeddedGateway`,`PodsInEveryState`,`LongPodNames`],_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
  name: "Standalone gateway",
  args: {
    boxes: topologyOf({} as CamundaClusterSpec, [pod("orders-zeebe-0", "zeebe", ready), pod("orders-zeebe-1", "zeebe", ready), pod("orders-zeebe-2", "zeebe", ready), pod("orders-gateway-7d9f-x2", "gateway", ready)])
  }
}`,..._.parameters?.docs?.source}}},v.parameters={...v.parameters,docs:{...v.parameters?.docs,source:{originalSource:`{
  name: "Embedded gateway",
  args: {
    boxes: topologyOf({
      gateway: {
        mode: "Embedded"
      },
      connectors: {
        enabled: true
      }
    } as CamundaClusterSpec, [pod("orders-zeebe-0", "zeebe", ready), pod("orders-connectors-5c-a1", "connectors", ready)])
  }
}`,...v.parameters?.docs?.source}}},y.parameters={...y.parameters,docs:{...y.parameters?.docs,source:{originalSource:`{
  name: "Pods in every state",
  args: {
    boxes: topologyOf({
      operate: {
        mode: "Standalone"
      }
    } as CamundaClusterSpec, [pod("orders-zeebe-0", "zeebe", ready), pod("orders-zeebe-1", "zeebe", waiting("CrashLoopBackOff")), pod("orders-zeebe-2", "zeebe", waiting("ContainerCreating")), pod("orders-gateway-7d9f-x2", "gateway", {
      phase: "Failed"
    }), pod("orders-gateway-7d9f-y3", "gateway", ready, true)])
  }
}`,...y.parameters?.docs?.source}}},b.parameters={...b.parameters,docs:{...b.parameters?.docs,source:{originalSource:`{
  name: "Long pod names",
  decorators: [Story => <div className="w-56">
        <Story />
      </div>],
  args: {
    boxes: topologyOf({} as CamundaClusterSpec, [pod(\`\${LONG}-0\`, "zeebe", waiting("CrashLoopBackOffWithAVeryLongReason")), pod("orders-zeebe-1", "zeebe", ready)])
  },
  play: async ({
    canvasElement
  }) => {
    const list = within(canvasElement).getByRole("list", {
      name: /^Pods of /
    });
    await expectInside(list.closest("li")!, list.querySelectorAll("*"));
  }
}`,...b.parameters?.docs?.source}}}})))()}S();export{v as EmbeddedGateway,b as LongPodNames,y as PodsInEveryState,_ as StandaloneGateway,x as __namedExportsOrder,h as default};