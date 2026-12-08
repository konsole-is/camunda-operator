import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./jsx-runtime-CndCZlyt.js";import{n as i,t as a}from"./condition-list-B7yUxuzv.js";var o,s,c,l,u,d,f,p;function m(){return(m=e((()=>{n(),o=r(),i(),t(),{expect:s,within:c}=__STORYBOOK_MODULE_TEST__,l={title:`fleet/ConditionList`,component:a,args:{now:`2026-10-15T12:00:00Z`,label:`Optimize conditions`,conditions:[]},decorators:[e=>(0,o.jsx)(`div`,{className:`max-w-80`,children:(0,o.jsx)(e,{})})]},u={name:`One app degraded`,args:{conditions:[{type:`Ready`,status:`False`,reason:`Degraded`,message:`The importer has 0 of 1 pods ready.`,lastTransitionTime:`2026-10-15T11:48:00Z`},{type:`WebappReady`,status:`True`,reason:`Healthy`,message:``,lastTransitionTime:`2026-10-14T09:00:00Z`},{type:`ImporterReady`,status:`False`,reason:`Degraded`,message:`0 of 1 pods ready`,lastTransitionTime:`2026-10-15T11:48:00Z`}]}},d={name:`No conditions`},f={name:`Reasons of different length`,decorators:[e=>(0,o.jsx)(`div`,{className:`w-[min(40rem,100%)]`,children:(0,o.jsx)(e,{})})],args:{label:`orders-db conditions`,conditions:[{type:`Ready`,status:`True`,reason:`Healthy`,lastTransitionTime:`2026-10-15T11:40:00Z`},{type:`ParametersReady`,status:`False`,reason:`ParameterRefused`,message:`The server does not give these parameters to PostgreSQL: log_destination: CloudNativePG refused it: Can't set fixed configuration parameter.`,lastTransitionTime:`2026-10-15T11:40:00Z`},{type:`ArchiveReady`,status:`Unknown`,reason:`WaitingForTheFirstWalArchiveOfTheServer`}]},play:async({canvasElement:e})=>{let t=c(e).getAllByRole(`listitem`).map(e=>{let t=c(e).getByRole(`img`),n=t.parentElement.parentElement,r=n.lastElementChild;return{type:c(e).getByText(/Ready$/).getBoundingClientRect(),dot:t.getBoundingClientRect(),reason:r,label:n.getBoundingClientRect(),row:e.getBoundingClientRect()}});for(let e of t)await s(e.dot.left).toBe(t[0].dot.left),await s(e.reason.getBoundingClientRect().left).toBe(t[0].reason.getBoundingClientRect().left);for(let e of t)await s(e.dot.top+e.dot.height/2).toBe(e.type.top+8),await s(e.reason.scrollWidth).toBeLessThanOrEqual(e.reason.clientWidth),await s(e.label.right).toBeLessThanOrEqual(e.row.right)}},p=[`OneAppDegraded`,`NoConditions`,`ReasonsOfDifferentLength`],u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{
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