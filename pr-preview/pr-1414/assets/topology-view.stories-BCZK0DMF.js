import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{t as l}from"./jsx-runtime-CGaD2xCj.js";import{o,x}from"./labels-BCdMnIH1.js";import{n as i,o as s}from"./topology-BjDcyUsK.js";import{n as c,r}from"./topology-view-UKLr47Lx.js";function u(n,e,t,l=!1){return{kind:`Pod`,metadata:{name:n,labels:{[o]:e},deletionTimestamp:l?`2026-10-18T10:00:00Z`:void 0},status:t}}async function d(n,e){await p(n.scrollWidth).toBeLessThanOrEqual(n.clientWidth);let t=n.getBoundingClientRect();for(let n of e){if(n.closest(`.sr-only`))continue;let{left:e,right:l}=n.getBoundingClientRect();await p(e).toBeGreaterThanOrEqual(t.left-.5),await p(l).toBeLessThanOrEqual(t.right+.5)}}var f,p,m,h,g,_,v,y,b,a,S,C;function w(){return(w=n((()=>{t(),f=l(),x(),i(),r(),e(),{expect:p,within:m}=__STORYBOOK_MODULE_TEST__,h={phase:`Running`,conditions:[{type:`Ready`,status:`True`}]},g=n=>({phase:`Pending`,containerStatuses:[{name:`zeebe`,image:`camunda/zeebe`,imageID:``,ready:!1,restartCount:4,state:{waiting:{reason:n}}}]}),_={title:`cluster/TopologyView`,component:c},v=`ordersprocessingproductioneuwestonebluegreencanaryzeebegateway7d9f8c6b5x2q4z`,y={name:`Standalone gateway`,args:{boxes:s({},[u(`orders-zeebe-0`,`zeebe`,h),u(`orders-zeebe-1`,`zeebe`,h),u(`orders-zeebe-2`,`zeebe`,h),u(`orders-gateway-7d9f-x2`,`gateway`,h)])}},b={name:`Embedded gateway`,args:{boxes:s({gateway:{mode:`Embedded`},connectors:{enabled:!0}},[u(`orders-zeebe-0`,`zeebe`,h),u(`orders-connectors-5c-a1`,`connectors`,h)])}},a={name:`Pods in every state`,args:{boxes:s({operate:{mode:`Standalone`}},[u(`orders-zeebe-0`,`zeebe`,h),u(`orders-zeebe-1`,`zeebe`,g(`CrashLoopBackOff`)),u(`orders-zeebe-2`,`zeebe`,g(`ContainerCreating`)),u(`orders-gateway-7d9f-x2`,`gateway`,{phase:`Failed`}),u(`orders-gateway-7d9f-y3`,`gateway`,h,!0)])}},S={name:`Long pod names`,decorators:[n=>(0,f.jsx)(`div`,{className:`w-56`,children:(0,f.jsx)(n,{})})],args:{boxes:s({},[u(`${v}-0`,`zeebe`,g(`CrashLoopBackOffWithAVeryLongReason`)),u(`orders-zeebe-1`,`zeebe`,h)])},play:async({canvasElement:n})=>{let e=m(n).getByRole(`list`,{name:/^Pods of /});await d(e.closest(`li`),e.querySelectorAll(`*`))}},C=[`StandaloneGateway`,`EmbeddedGateway`,`PodsInEveryState`,`LongPodNames`],y.parameters={...y.parameters,docs:{...y.parameters?.docs,source:{originalSource:`{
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
}`,...b.parameters?.docs?.source}}},a.parameters={...a.parameters,docs:{...a.parameters?.docs,source:{originalSource:`{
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
}`,...a.parameters?.docs?.source}}},S.parameters={...S.parameters,docs:{...S.parameters?.docs,source:{originalSource:`{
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
}`,...S.parameters?.docs?.source}}}})))()}w();export{b as EmbeddedGateway,S as LongPodNames,a as PodsInEveryState,y as StandaloneGateway,C as __namedExportsOrder,_ as default};