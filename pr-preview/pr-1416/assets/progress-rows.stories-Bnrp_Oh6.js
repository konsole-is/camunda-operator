import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-JFDTvmPg.js";import{t as r}from"./jsx-runtime-CGaD2xCj.js";import{n as i,t as a}from"./link-Dh6BJGed.js";import{n as o,t as s}from"./progress-rows-kD_Svt23.js";var c,l,u,d,f,p,m,h;function g(){return(g=n((()=>{t(),c=r(),a(),o(),e(),{expect:l,within:u}=__STORYBOOK_MODULE_TEST__,d={title:`fleet/ProgressRows`,component:s},f={name:`Waiting for outputs`,args:{ready:{status:`False`,reason:`WaitingForOutputs`,message:`Waiting for Backup storage and Secondary storage`},rows:[{id:`backup`,label:`Backup storage`,detail:`New S3 bucket`,summary:`Creating the bucket orders-backups`,checks:[{label:`Outputs`,condition:{status:`False`,reason:`Provisioning`}},{label:`Ready`,condition:{status:`False`,reason:`Provisioning`}}]},{id:`storage`,label:`Secondary storage`,detail:`New search server`,checks:[{label:`Outputs`,condition:{status:`True`}},{label:`Ready`,condition:{status:`Unknown`,reason:`Converging`}}]},{id:`cluster`,label:`Cluster`,checks:[{label:`RequestsReady`,condition:{status:`False`,reason:`Waiting`}},{label:`ClusterReady`}]}]}},p={name:`Ready`,args:{ready:{status:`True`,reason:`Healthy`},rows:[{id:`cluster`,label:`Cluster`,checks:[{label:`RequestsReady`,condition:{status:`True`}},{label:`ClusterReady`,condition:{status:`True`}}]}],done:(0,c.jsx)(i,{href:`/fleet/clusters/team-a/orders`,className:`relative text-sm text-info hit-area`,children:`Open the cluster orders`})}},m={name:`Rows with different checks`,args:{rows:[{id:`backup`,label:`Backup storage`,detail:`New S3 bucket`,checks:[{label:`Outputs`,condition:{status:`True`}},{label:`Ready`,condition:{status:`True`}}]},{id:`request`,label:`Cloud identity`,checks:[{label:`Ready`,condition:{status:`False`}}]},{id:`plane`,label:`Management identity`,checks:[{label:`Policy`,condition:{status:`Unknown`}},{label:`Ready`,condition:{status:`Unknown`}}]}]},play:async({canvasElement:n})=>{if(window.innerWidth<640)return;let e=u(n).getAllByRole(`img`,{name:/^Ready: /}).map(n=>n.getBoundingClientRect().left);await l(e).toHaveLength(3);for(let n of e)await l(n).toBe(e[0]);for(let e of u(n).getAllByRole(`listitem`)){let n=u(e).getAllByRole(`img`).map(n=>n.getBoundingClientRect().top);for(let e of n)await l(e).toBe(n[0])}}},h=[`WaitingForOutputs`,`Ready`,`RowsWithDifferentChecks`],f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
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
        detail: "New search server",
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