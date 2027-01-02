import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{n as i,r,t as a}from"./fixtures-yafM6C8a.js";import{n as o,t as s}from"./release-settings-C5rIGsj9.js";var c,l,u,d,f,p,m,h,g,_,v;function y(){return(y=n((()=>{t(),i(),o(),e(),{expect:c,fn:l,userEvent:u,within:d}=__STORYBOOK_MODULE_TEST__,f={title:`setup/releases/ReleaseSettings`,component:s,args:{sources:{...r(),errors:[]},name:`camunda-8-9-0`,imagesTable:a,secrets:{"team-orders":[{name:`orders-db`,keys:[`password`]}],"team-billing":[{name:`billing-db`,keys:[`password`]}]},mode:`direct`,actions:{previewChange:l(async()=>({objects:[],errors:[]})),applyChange:l(async()=>({ok:!0,mode:`direct`})),previewMove:l(async()=>({objects:[],errors:[]})),applyMove:l(async()=>({ok:!0,mode:`direct`}))}}},p={name:`Existing release`},m={name:`Release that can be deleted`,args:{name:`camunda-8-9-1`,secrets:{}}},h={name:`New release from a copy`,args:{name:void 0,copyFrom:`camunda-8-9-0`,secrets:{}}},g={name:`Elasticsearch below the floor`,play:async({canvasElement:n})=>{let e=d(n),t=e.getByLabelText(`Elasticsearch version`);await u.clear(t),await u.type(t,`9.1.4`);let[i]=e.getAllByText(`Camunda needs Elasticsearch 8.19 or later, or 9.2 or later. A search server refuses a lower version.`);await c(i).toBeVisible()}},_={name:`Elasticsearch below the floor of the minor`,args:{name:`camunda-8-10-0`},play:async({canvasElement:n})=>{let e=d(n),t=e.getByLabelText(`Elasticsearch version`);await u.clear(t),await u.type(t,`9.2.4`),await c(e.getByText(`Camunda 8.10 needs Elasticsearch 8.19 or later, or 9.4 or later. A cluster of this release is not Ready while its search server runs a lower version.`)).toBeVisible()}},v=[`ExistingRelease`,`ReleaseThatCanBeDeleted`,`NewReleaseFromACopy`,`ElasticsearchBelowTheFloor`,`ElasticsearchBelowTheFloorOfTheMinor`],p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{ name: "Existing release" }`,...p.parameters?.docs?.source}}},m.parameters={...m.parameters,docs:{...m.parameters?.docs,source:{originalSource:`{
  name: "Release that can be deleted",
  args: { name: "camunda-8-9-1", secrets: {} },
}`,...m.parameters?.docs?.source}}},h.parameters={...h.parameters,docs:{...h.parameters?.docs,source:{originalSource:`{
  name: "New release from a copy",
  args: { name: undefined, copyFrom: "camunda-8-9-0", secrets: {} },
}`,...h.parameters?.docs?.source}}},g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{
  name: "Elasticsearch below the floor",
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    const field = canvas.getByLabelText("Elasticsearch version");
    await userEvent.clear(field);
    await userEvent.type(field, "9.1.4");
    const [message] = canvas.getAllByText(
      "Camunda needs Elasticsearch 8.19 or later, or 9.2 or later. A search server refuses a lower version.",
    );
    await expect(message).toBeVisible();
  },
}`,...g.parameters?.docs?.source}}},_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
  name: "Elasticsearch below the floor of the minor",
  args: { name: "camunda-8-10-0" },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    const field = canvas.getByLabelText("Elasticsearch version");
    await userEvent.clear(field);
    await userEvent.type(field, "9.2.4");
    await expect(
      canvas.getByText(
        "Camunda 8.10 needs Elasticsearch 8.19 or later, or 9.4 or later. A cluster of this release is not Ready while its search server runs a lower version.",
      ),
    ).toBeVisible();
  },
}`,..._.parameters?.docs?.source}}}})))()}y();export{g as ElasticsearchBelowTheFloor,_ as ElasticsearchBelowTheFloorOfTheMinor,p as ExistingRelease,h as NewReleaseFromACopy,m as ReleaseThatCanBeDeleted,v as __namedExportsOrder,f as default};