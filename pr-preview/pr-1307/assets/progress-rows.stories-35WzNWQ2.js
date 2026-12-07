import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";import{n,t as r}from"./link-DOLMGIR2.js";import{n as i,t as a}from"./progress-rows-BIswjR14.js";var o,s,c,l,u,d,f,p;function m(){return(m=e((()=>{o=t(),r(),i(),{expect:s,within:c}=__STORYBOOK_MODULE_TEST__,l={title:`fleet/ProgressRows`,component:a},u={name:`Waiting for outputs`,args:{ready:{status:`False`,reason:`WaitingForOutputs`,message:`Waiting for Backup storage and Secondary storage`},rows:[{id:`backup`,label:`Backup storage`,detail:`New S3 bucket`,summary:`Creating the bucket orders-backups`,checks:[{label:`Outputs`,condition:{status:`False`,reason:`Provisioning`}},{label:`Ready`,condition:{status:`False`,reason:`Provisioning`}}]},{id:`storage`,label:`Secondary storage`,detail:`New Elasticsearch`,checks:[{label:`Outputs`,condition:{status:`True`}},{label:`Ready`,condition:{status:`Unknown`,reason:`Converging`}}]},{id:`cluster`,label:`Cluster`,checks:[{label:`RequestsReady`,condition:{status:`False`,reason:`Waiting`}},{label:`ClusterReady`}]}]}},d={name:`Ready`,args:{ready:{status:`True`,reason:`Healthy`},rows:[{id:`cluster`,label:`Cluster`,checks:[{label:`RequestsReady`,condition:{status:`True`}},{label:`ClusterReady`,condition:{status:`True`}}]}],done:(0,o.jsx)(n,{href:`/fleet/clusters/team-a/orders`,className:`relative text-sm text-info hit-area`,children:`Open the cluster orders`})}},f={name:`Rows with different checks`,args:{rows:[{id:`backup`,label:`Backup storage`,detail:`New S3 bucket`,checks:[{label:`Outputs`,condition:{status:`True`}},{label:`Ready`,condition:{status:`True`}}]},{id:`request`,label:`Cloud identity`,checks:[{label:`Ready`,condition:{status:`False`}}]},{id:`plane`,label:`Management identity`,checks:[{label:`Policy`,condition:{status:`Unknown`}},{label:`Ready`,condition:{status:`Unknown`}}]}]},play:async({canvasElement:e})=>{if(window.innerWidth<640)return;let t=c(e).getAllByRole(`img`,{name:/^Ready: /}).map(e=>e.getBoundingClientRect().left);await s(t).toHaveLength(3);for(let e of t)await s(e).toBe(t[0]);for(let t of c(e).getAllByRole(`listitem`)){let e=c(t).getAllByRole(`img`).map(e=>e.getBoundingClientRect().top);for(let t of e)await s(t).toBe(e[0])}}},p=[`WaitingForOutputs`,`Ready`,`RowsWithDifferentChecks`],u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{
  name: "Waiting for outputs",
  args: {
    ready: {
      status: "False",
      reason: "WaitingForOutputs",
      message: "Waiting for Backup storage and Secondary storage"
    },
    rows: [{
      id: "backup",
      label: "Backup storage",
      detail: "New S3 bucket",
      summary: "Creating the bucket orders-backups",
      checks: [{
        label: "Outputs",
        condition: {
          status: "False",
          reason: "Provisioning"
        }
      }, {
        label: "Ready",
        condition: {
          status: "False",
          reason: "Provisioning"
        }
      }]
    }, {
      id: "storage",
      label: "Secondary storage",
      detail: "New Elasticsearch",
      checks: [{
        label: "Outputs",
        condition: {
          status: "True"
        }
      }, {
        label: "Ready",
        condition: {
          status: "Unknown",
          reason: "Converging"
        }
      }]
    }, {
      id: "cluster",
      label: "Cluster",
      checks: [{
        label: "RequestsReady",
        condition: {
          status: "False",
          reason: "Waiting"
        }
      }, {
        label: "ClusterReady"
      }]
    }]
  }
}`,...u.parameters?.docs?.source}}},d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{
  name: "Ready",
  args: {
    ready: {
      status: "True",
      reason: "Healthy"
    },
    rows: [{
      id: "cluster",
      label: "Cluster",
      checks: [{
        label: "RequestsReady",
        condition: {
          status: "True"
        }
      }, {
        label: "ClusterReady",
        condition: {
          status: "True"
        }
      }]
    }],
    done: <Link href="/fleet/clusters/team-a/orders" className="relative text-sm text-info hit-area">
        Open the cluster orders
      </Link>
  }
}`,...d.parameters?.docs?.source}}},f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "Rows with different checks",
  args: {
    rows: [{
      id: "backup",
      label: "Backup storage",
      detail: "New S3 bucket",
      checks: [{
        label: "Outputs",
        condition: {
          status: "True"
        }
      }, {
        label: "Ready",
        condition: {
          status: "True"
        }
      }]
    }, {
      id: "request",
      label: "Cloud identity",
      checks: [{
        label: "Ready",
        condition: {
          status: "False"
        }
      }]
    }, {
      id: "plane",
      label: "Management identity",
      checks: [{
        label: "Policy",
        condition: {
          status: "Unknown"
        }
      }, {
        label: "Ready",
        condition: {
          status: "Unknown"
        }
      }]
    }]
  },
  // From sm, the dots of one check stand in one column, whatever the other
  // checks of the row, and the checks of a row stay on one line.
  play: async ({
    canvasElement
  }) => {
    if (window.innerWidth < 640) return;
    const ready = within(canvasElement).getAllByRole("img", {
      name: /^Ready: /
    }).map(dot => dot.getBoundingClientRect().left);
    await expect(ready).toHaveLength(3);
    for (const left of ready) await expect(left).toBe(ready[0]);
    for (const row of within(canvasElement).getAllByRole("listitem")) {
      const tops = within(row).getAllByRole("img").map(dot => dot.getBoundingClientRect().top);
      for (const top of tops) await expect(top).toBe(tops[0]);
    }
  }
}`,...f.parameters?.docs?.source}}}})))()}m();export{d as Ready,f as RowsWithDifferentChecks,u as WaitingForOutputs,p as __namedExportsOrder,l as default};