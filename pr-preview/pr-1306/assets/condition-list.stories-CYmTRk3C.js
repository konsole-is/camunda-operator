import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";import{n,t as r}from"./condition-list-7mezEhxe.js";var i,a,o,s,c,l,u,d;function f(){return(f=e((()=>{i=t(),n(),{expect:a,within:o}=__STORYBOOK_MODULE_TEST__,s={title:`fleet/ConditionList`,component:r,args:{now:`2026-10-15T12:00:00Z`,label:`Optimize conditions`,conditions:[]},decorators:[e=>(0,i.jsx)(`div`,{className:`max-w-80`,children:(0,i.jsx)(e,{})})]},c={name:`One app degraded`,args:{conditions:[{type:`Ready`,status:`False`,reason:`Degraded`,message:`The importer has 0 of 1 pods ready.`,lastTransitionTime:`2026-10-15T11:48:00Z`},{type:`WebappReady`,status:`True`,reason:`Healthy`,message:``,lastTransitionTime:`2026-10-14T09:00:00Z`},{type:`ImporterReady`,status:`False`,reason:`Degraded`,message:`0 of 1 pods ready`,lastTransitionTime:`2026-10-15T11:48:00Z`}]}},l={name:`No conditions`},u={name:`Reasons of different length`,decorators:[e=>(0,i.jsx)(`div`,{className:`w-[min(40rem,100%)]`,children:(0,i.jsx)(e,{})})],args:{label:`orders-db conditions`,conditions:[{type:`Ready`,status:`True`,reason:`Healthy`,lastTransitionTime:`2026-10-15T11:40:00Z`},{type:`ParametersReady`,status:`False`,reason:`ParameterRefused`,message:`The server does not give these parameters to PostgreSQL: log_destination: CloudNativePG refused it: Can't set fixed configuration parameter.`,lastTransitionTime:`2026-10-15T11:40:00Z`},{type:`ArchiveReady`,status:`Unknown`,reason:`WaitingForTheFirstWalArchiveOfTheServer`}]},play:async({canvasElement:e})=>{let t=o(e).getAllByRole(`listitem`).map(e=>{let t=o(e).getByRole(`img`),n=t.parentElement.parentElement,r=n.lastElementChild;return{type:o(e).getByText(/Ready$/).getBoundingClientRect(),dot:t.getBoundingClientRect(),reason:r,label:n.getBoundingClientRect(),row:e.getBoundingClientRect()}});for(let e of t)await a(e.dot.left).toBe(t[0].dot.left),await a(e.reason.getBoundingClientRect().left).toBe(t[0].reason.getBoundingClientRect().left);for(let e of t)await a(e.dot.top+e.dot.height/2).toBe(e.type.top+8),await a(e.reason.scrollWidth).toBeLessThanOrEqual(e.reason.clientWidth),await a(e.label.right).toBeLessThanOrEqual(e.row.right)}},d=[`OneAppDegraded`,`NoConditions`,`ReasonsOfDifferentLength`],c.parameters={...c.parameters,docs:{...c.parameters?.docs,source:{originalSource:`{
  name: "One app degraded",
  args: {
    conditions: [{
      type: "Ready",
      status: "False",
      reason: "Degraded",
      message: "The importer has 0 of 1 pods ready.",
      lastTransitionTime: "2026-10-15T11:48:00Z"
    }, {
      type: "WebappReady",
      status: "True",
      reason: "Healthy",
      message: "",
      lastTransitionTime: "2026-10-14T09:00:00Z"
    }, {
      type: "ImporterReady",
      status: "False",
      reason: "Degraded",
      message: "0 of 1 pods ready",
      lastTransitionTime: "2026-10-15T11:48:00Z"
    }]
  }
}`,...c.parameters?.docs?.source}}},l.parameters={...l.parameters,docs:{...l.parameters?.docs,source:{originalSource:`{
  name: "No conditions"
}`,...l.parameters?.docs?.source}}},u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{
  name: "Reasons of different length",
  decorators: [Story => <div className="w-[min(40rem,100%)]">
        <Story />
      </div>],
  args: {
    label: "orders-db conditions",
    conditions: [{
      type: "Ready",
      status: "True",
      reason: "Healthy",
      lastTransitionTime: "2026-10-15T11:40:00Z"
    }, {
      type: "ParametersReady",
      status: "False",
      reason: "ParameterRefused",
      message: "The server does not give these parameters to PostgreSQL: log_destination: CloudNativePG refused it: Can't set fixed configuration parameter.",
      lastTransitionTime: "2026-10-15T11:40:00Z"
    }, {
      type: "ArchiveReady",
      status: "Unknown",
      reason: "WaitingForTheFirstWalArchiveOfTheServer"
    }]
  },
  // The dots and the reasons are one column, each dot is level with the
  // first line of its type, and a long reason wraps inside its row.
  play: async ({
    canvasElement
  }) => {
    const boxes = within(canvasElement).getAllByRole("listitem").map(item => {
      const dot = within(item).getByRole("img");
      const label = dot.parentElement!.parentElement!;
      const reason = label.lastElementChild as HTMLElement;
      return {
        type: within(item).getByText(/Ready$/).getBoundingClientRect(),
        dot: dot.getBoundingClientRect(),
        reason,
        label: label.getBoundingClientRect(),
        row: item.getBoundingClientRect()
      };
    });
    for (const box of boxes) {
      await expect(box.dot.left).toBe(boxes[0].dot.left);
      await expect(box.reason.getBoundingClientRect().left).toBe(boxes[0].reason.getBoundingClientRect().left);
    }
    for (const box of boxes) {
      await expect(box.dot.top + box.dot.height / 2).toBe(box.type.top + 8);
      await expect(box.reason.scrollWidth).toBeLessThanOrEqual(box.reason.clientWidth);
      await expect(box.label.right).toBeLessThanOrEqual(box.row.right);
    }
  }
}`,...u.parameters?.docs?.source}}}})))()}f();export{l as NoConditions,c as OneAppDegraded,u as ReasonsOfDifferentLength,d as __namedExportsOrder,s as default};