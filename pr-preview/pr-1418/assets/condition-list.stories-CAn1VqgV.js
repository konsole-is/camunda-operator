import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{t as r}from"./jsx-runtime-CGaD2xCj.js";import{n as i,t as a}from"./condition-list-IRB-kz_g.js";var o,s,c,l,u,d,f,p;function m(){return(m=n((()=>{t(),o=r(),i(),e(),{expect:s,within:c}=__STORYBOOK_MODULE_TEST__,l={title:`fleet/ConditionList`,component:a,args:{now:`2026-10-15T12:00:00Z`,label:`Optimize conditions`,conditions:[]},decorators:[n=>(0,o.jsx)(`div`,{className:`max-w-80`,children:(0,o.jsx)(n,{})})]},u={name:`One app degraded`,args:{conditions:[{type:`Ready`,status:`False`,reason:`Degraded`,message:`The importer has 0 of 1 pods ready.`,lastTransitionTime:`2026-10-15T11:48:00Z`},{type:`WebappReady`,status:`True`,reason:`Healthy`,message:``,lastTransitionTime:`2026-10-14T09:00:00Z`},{type:`ImporterReady`,status:`False`,reason:`Degraded`,message:`0 of 1 pods ready`,lastTransitionTime:`2026-10-15T11:48:00Z`}]}},d={name:`No conditions`},f={name:`Reasons of different length`,decorators:[n=>(0,o.jsx)(`div`,{className:`w-[min(40rem,100%)]`,children:(0,o.jsx)(n,{})})],args:{label:`orders-db conditions`,conditions:[{type:`Ready`,status:`True`,reason:`Healthy`,lastTransitionTime:`2026-10-15T11:40:00Z`},{type:`ParametersReady`,status:`False`,reason:`ParameterRefused`,message:`The server does not give these parameters to PostgreSQL: log_destination: CloudNativePG refused it: Can't set fixed configuration parameter.`,lastTransitionTime:`2026-10-15T11:40:00Z`},{type:`ArchiveReady`,status:`Unknown`,reason:`WaitingForTheFirstWalArchiveOfTheServer`}]},play:async({canvasElement:n})=>{let e=c(n).getAllByRole(`listitem`).map(n=>{let e=c(n).getByRole(`img`),t=e.parentElement.parentElement,r=t.lastElementChild;return{type:c(n).getByText(/Ready$/).getBoundingClientRect(),dot:e.getBoundingClientRect(),reason:r,label:t.getBoundingClientRect(),row:n.getBoundingClientRect()}});for(let n of e)await s(n.dot.left).toBe(e[0].dot.left),await s(n.reason.getBoundingClientRect().left).toBe(e[0].reason.getBoundingClientRect().left);for(let n of e)await s(n.dot.top+n.dot.height/2).toBe(n.type.top+8),await s(n.reason.scrollWidth).toBeLessThanOrEqual(n.reason.clientWidth),await s(n.label.right).toBeLessThanOrEqual(n.row.right)}},p=[`OneAppDegraded`,`NoConditions`,`ReasonsOfDifferentLength`],u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{
  name: "One app degraded",
  args: {
    conditions: [
      {
        type: "Ready",
        status: "False",
        reason: "Degraded",
        message: "The importer has 0 of 1 pods ready.",
        lastTransitionTime: "2026-10-15T11:48:00Z",
      },
      {
        type: "WebappReady",
        status: "True",
        reason: "Healthy",
        message: "",
        lastTransitionTime: "2026-10-14T09:00:00Z",
      },
      {
        type: "ImporterReady",
        status: "False",
        reason: "Degraded",
        message: "0 of 1 pods ready",
        lastTransitionTime: "2026-10-15T11:48:00Z",
      },
    ],
  },
}`,...u.parameters?.docs?.source}}},d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{ name: "No conditions" }`,...d.parameters?.docs?.source}}},f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "Reasons of different length",
  decorators: [
    (Story) => (
      <div className="w-[min(40rem,100%)]">
        <Story />
      </div>
    ),
  ],
  args: {
    label: "orders-db conditions",
    conditions: [
      {
        type: "Ready",
        status: "True",
        reason: "Healthy",
        lastTransitionTime: "2026-10-15T11:40:00Z",
      },
      {
        type: "ParametersReady",
        status: "False",
        reason: "ParameterRefused",
        message:
          "The server does not give these parameters to PostgreSQL: log_destination: CloudNativePG refused it: Can't set fixed configuration parameter.",
        lastTransitionTime: "2026-10-15T11:40:00Z",
      },
      {
        type: "ArchiveReady",
        status: "Unknown",
        reason: "WaitingForTheFirstWalArchiveOfTheServer",
      },
    ],
  },
  // The dots and the reasons are one column, each dot is level with the
  // first line of its type, and a long reason wraps inside its row.
  play: async ({ canvasElement }) => {
    const boxes = within(canvasElement)
      .getAllByRole("listitem")
      .map((item) => {
        const dot = within(item).getByRole("img");
        const label = dot.parentElement!.parentElement!;
        const reason = label.lastElementChild as HTMLElement;
        return {
          type: within(item)
            .getByText(/Ready$/)
            .getBoundingClientRect(),
          dot: dot.getBoundingClientRect(),
          reason,
          label: label.getBoundingClientRect(),
          row: item.getBoundingClientRect(),
        };
      });
    for (const box of boxes) {
      await expect(box.dot.left).toBe(boxes[0].dot.left);
      await expect(box.reason.getBoundingClientRect().left).toBe(
        boxes[0].reason.getBoundingClientRect().left,
      );
    }
    for (const box of boxes) {
      await expect(box.dot.top + box.dot.height / 2).toBe(box.type.top + 8);
      await expect(box.reason.scrollWidth).toBeLessThanOrEqual(
        box.reason.clientWidth,
      );
      await expect(box.label.right).toBeLessThanOrEqual(box.row.right);
    }
  },
}`,...f.parameters?.docs?.source}}}})))()}m();export{d as NoConditions,u as OneAppDegraded,f as ReasonsOfDifferentLength,p as __namedExportsOrder,l as default};