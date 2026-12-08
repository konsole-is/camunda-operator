import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./jsx-runtime-CndCZlyt.js";import{o as i,x as a}from"./labels-B2zybmgY.js";import{n as o,o as s}from"./topology-6TEpAp4v.js";import{n as c,r as l}from"./topology-view-D7x9ezuG.js";function u(e,t,n,r=!1){return{kind:`Pod`,metadata:{name:e,labels:{[i]:t},deletionTimestamp:r?`2026-10-18T10:00:00Z`:void 0},status:n}}async function d(e,t){await p(e.scrollWidth).toBeLessThanOrEqual(e.clientWidth);let n=e.getBoundingClientRect();for(let e of t){if(e.closest(`.sr-only`))continue;let{left:t,right:r}=e.getBoundingClientRect();await p(t).toBeGreaterThanOrEqual(n.left-.5),await p(r).toBeLessThanOrEqual(n.right+.5)}}var f,p,m,h,g,_,v,y,b,x,S,C;function w(){return(w=e((()=>{n(),f=r(),a(),o(),l(),t(),{expect:p,within:m}=__STORYBOOK_MODULE_TEST__,h={phase:`Running`,conditions:[{type:`Ready`,status:`True`}]},g=e=>({phase:`Pending`,containerStatuses:[{name:`zeebe`,image:`camunda/zeebe`,imageID:``,ready:!1,restartCount:4,state:{waiting:{reason:e}}}]}),_={title:`cluster/TopologyView`,component:c},v=`ordersprocessingproductioneuwestonebluegreencanaryzeebegateway7d9f8c6b5x2q4z`,y={name:`Standalone gateway`,args:{boxes:s({},[u(`orders-zeebe-0`,`zeebe`,h),u(`orders-zeebe-1`,`zeebe`,h),u(`orders-zeebe-2`,`zeebe`,h),u(`orders-gateway-7d9f-x2`,`gateway`,h)])}},b={name:`Embedded gateway`,args:{boxes:s({gateway:{mode:`Embedded`},connectors:{enabled:!0}},[u(`orders-zeebe-0`,`zeebe`,h),u(`orders-connectors-5c-a1`,`connectors`,h)])}},x={name:`Pods in every state`,args:{boxes:s({operate:{mode:`Standalone`}},[u(`orders-zeebe-0`,`zeebe`,h),u(`orders-zeebe-1`,`zeebe`,g(`CrashLoopBackOff`)),u(`orders-zeebe-2`,`zeebe`,g(`ContainerCreating`)),u(`orders-gateway-7d9f-x2`,`gateway`,{phase:`Failed`}),u(`orders-gateway-7d9f-y3`,`gateway`,h,!0)])}},S={name:`Long pod names`,decorators:[e=>(0,f.jsx)(`div`,{className:`w-56`,children:(0,f.jsx)(e,{})})],args:{boxes:s({},[u(`${v}-0`,`zeebe`,g(`CrashLoopBackOffWithAVeryLongReason`)),u(`orders-zeebe-1`,`zeebe`,h)])},play:async({canvasElement:e})=>{let t=m(e).getByRole(`list`,{name:/^Pods of /});await d(t.closest(`li`),t.querySelectorAll(`*`))}},C=[`StandaloneGateway`,`EmbeddedGateway`,`PodsInEveryState`,`LongPodNames`],y.parameters={...y.parameters,docs:{...y.parameters?.docs,source:{originalSource:`{
  name: "Standalone gateway",
  args: {
    boxes: topologyOf({} as CamundaClusterSpec, [
      pod("orders-zeebe-0", "zeebe", ready),
      pod("orders-zeebe-1", "zeebe", ready),
      pod("orders-zeebe-2", "zeebe", ready),
      pod("orders-gateway-7d9f-x2", "gateway", ready),
    ]),
  },
}`,...y.parameters?.docs?.source}}},b.parameters={...b.parameters,docs:{...b.parameters?.docs,source:{originalSource:`{
  name: "Embedded gateway",
  args: {
    boxes: topologyOf(
      {
        gateway: { mode: "Embedded" },
        connectors: { enabled: true },
      } as CamundaClusterSpec,
      [
        pod("orders-zeebe-0", "zeebe", ready),
        pod("orders-connectors-5c-a1", "connectors", ready),
      ],
    ),
  },
}`,...b.parameters?.docs?.source}}},x.parameters={...x.parameters,docs:{...x.parameters?.docs,source:{originalSource:`{
  name: "Pods in every state",
  args: {
    boxes: topologyOf(
      { operate: { mode: "Standalone" } } as CamundaClusterSpec,
      [
        pod("orders-zeebe-0", "zeebe", ready),
        pod("orders-zeebe-1", "zeebe", waiting("CrashLoopBackOff")),
        pod("orders-zeebe-2", "zeebe", waiting("ContainerCreating")),
        pod("orders-gateway-7d9f-x2", "gateway", { phase: "Failed" }),
        pod("orders-gateway-7d9f-y3", "gateway", ready, true),
      ],
    ),
  },
}`,...x.parameters?.docs?.source}}},S.parameters={...S.parameters,docs:{...S.parameters?.docs,source:{originalSource:`{
  name: "Long pod names",
  decorators: [
    (Story) => (
      <div className="w-56">
        <Story />
      </div>
    ),
  ],
  args: {
    boxes: topologyOf({} as CamundaClusterSpec, [
      pod(\`\${LONG}-0\`, "zeebe", waiting("CrashLoopBackOffWithAVeryLongReason")),
      pod("orders-zeebe-1", "zeebe", ready),
    ]),
  },
  play: async ({ canvasElement }) => {
    const list = within(canvasElement).getByRole("list", {
      name: /^Pods of /,
    });
    await expectInside(list.closest("li")!, list.querySelectorAll("*"));
  },
}`,...S.parameters?.docs?.source}}}})))()}w();export{b as EmbeddedGateway,S as LongPodNames,x as PodsInEveryState,y as StandaloneGateway,C as __namedExportsOrder,_ as default};