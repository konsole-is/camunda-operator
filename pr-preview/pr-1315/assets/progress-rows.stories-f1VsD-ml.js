import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./jsx-runtime-CndCZlyt.js";import{n as i,t as a}from"./link-C2zFYH3z.js";import{n as o,t as s}from"./progress-rows-CcXiM6_J.js";var c,l,u,d,f,p,m,h;function g(){return(g=e((()=>{n(),c=r(),a(),o(),t(),{expect:l,within:u}=__STORYBOOK_MODULE_TEST__,d={title:`fleet/ProgressRows`,component:s},f={name:`Waiting for outputs`,args:{ready:{status:`False`,reason:`WaitingForOutputs`,message:`Waiting for Backup storage and Secondary storage`},rows:[{id:`backup`,label:`Backup storage`,detail:`New S3 bucket`,summary:`Creating the bucket orders-backups`,checks:[{label:`Outputs`,condition:{status:`False`,reason:`Provisioning`}},{label:`Ready`,condition:{status:`False`,reason:`Provisioning`}}]},{id:`storage`,label:`Secondary storage`,detail:`New Elasticsearch`,checks:[{label:`Outputs`,condition:{status:`True`}},{label:`Ready`,condition:{status:`Unknown`,reason:`Converging`}}]},{id:`cluster`,label:`Cluster`,checks:[{label:`RequestsReady`,condition:{status:`False`,reason:`Waiting`}},{label:`ClusterReady`}]}]}},p={name:`Ready`,args:{ready:{status:`True`,reason:`Healthy`},rows:[{id:`cluster`,label:`Cluster`,checks:[{label:`RequestsReady`,condition:{status:`True`}},{label:`ClusterReady`,condition:{status:`True`}}]}],done:(0,c.jsx)(i,{href:`/fleet/clusters/team-a/orders`,className:`relative text-sm text-info hit-area`,children:`Open the cluster orders`})}},m={name:`Rows with different checks`,args:{rows:[{id:`backup`,label:`Backup storage`,detail:`New S3 bucket`,checks:[{label:`Outputs`,condition:{status:`True`}},{label:`Ready`,condition:{status:`True`}}]},{id:`request`,label:`Cloud identity`,checks:[{label:`Ready`,condition:{status:`False`}}]},{id:`plane`,label:`Management identity`,checks:[{label:`Policy`,condition:{status:`Unknown`}},{label:`Ready`,condition:{status:`Unknown`}}]}]},play:async({canvasElement:e})=>{if(window.innerWidth<640)return;let t=u(e).getAllByRole(`img`,{name:/^Ready: /}).map(e=>e.getBoundingClientRect().left);await l(t).toHaveLength(3);for(let e of t)await l(e).toBe(t[0]);for(let t of u(e).getAllByRole(`listitem`)){let e=u(t).getAllByRole(`img`).map(e=>e.getBoundingClientRect().top);for(let t of e)await l(t).toBe(e[0])}}},h=[`WaitingForOutputs`,`Ready`,`RowsWithDifferentChecks`],f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "Waiting for outputs",
  args: {
    ready: {
      status: "False",
      reason: "WaitingForOutputs",
      message: "Waiting for Backup storage and Secondary storage",
    },
    rows: [
      {
        id: "backup",
        label: "Backup storage",
        detail: "New S3 bucket",
        summary: "Creating the bucket orders-backups",
        checks: [
          {
            label: "Outputs",
            condition: { status: "False", reason: "Provisioning" },
          },
          {
            label: "Ready",
            condition: { status: "False", reason: "Provisioning" },
          },
        ],
      },
      {
        id: "storage",
        label: "Secondary storage",
        detail: "New Elasticsearch",
        checks: [
          { label: "Outputs", condition: { status: "True" } },
          {
            label: "Ready",
            condition: { status: "Unknown", reason: "Converging" },
          },
        ],
      },
      {
        id: "cluster",
        label: "Cluster",
        checks: [
          {
            label: "RequestsReady",
            condition: { status: "False", reason: "Waiting" },
          },
          { label: "ClusterReady" },
        ],
      },
    ],
  },
}`,...f.parameters?.docs?.source}}},p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{
  name: "Ready",
  args: {
    ready: { status: "True", reason: "Healthy" },
    rows: [
      {
        id: "cluster",
        label: "Cluster",
        checks: [
          { label: "RequestsReady", condition: { status: "True" } },
          { label: "ClusterReady", condition: { status: "True" } },
        ],
      },
    ],
    done: (
      <Link
        href="/fleet/clusters/team-a/orders"
        className="relative text-sm text-info hit-area"
      >
        Open the cluster orders
      </Link>
    ),
  },
}`,...p.parameters?.docs?.source}}},m.parameters={...m.parameters,docs:{...m.parameters?.docs,source:{originalSource:`{
  name: "Rows with different checks",
  args: {
    rows: [
      {
        id: "backup",
        label: "Backup storage",
        detail: "New S3 bucket",
        checks: [
          { label: "Outputs", condition: { status: "True" } },
          { label: "Ready", condition: { status: "True" } },
        ],
      },
      {
        id: "request",
        label: "Cloud identity",
        checks: [{ label: "Ready", condition: { status: "False" } }],
      },
      {
        id: "plane",
        label: "Management identity",
        checks: [
          { label: "Policy", condition: { status: "Unknown" } },
          { label: "Ready", condition: { status: "Unknown" } },
        ],
      },
    ],
  },
  // From sm, the dots of one check stand in one column, whatever the other
  // checks of the row, and the checks of a row stay on one line.
  play: async ({ canvasElement }) => {
    if (window.innerWidth < 640) return;
    const ready = within(canvasElement)
      .getAllByRole("img", { name: /^Ready: / })
      .map((dot) => dot.getBoundingClientRect().left);
    await expect(ready).toHaveLength(3);
    for (const left of ready) await expect(left).toBe(ready[0]);
    for (const row of within(canvasElement).getAllByRole("listitem")) {
      const tops = within(row)
        .getAllByRole("img")
        .map((dot) => dot.getBoundingClientRect().top);
      for (const top of tops) await expect(top).toBe(tops[0]);
    }
  },
}`,...m.parameters?.docs?.source}}}})))()}g();export{p as Ready,m as RowsWithDifferentChecks,f as WaitingForOutputs,h as __namedExportsOrder,d as default};