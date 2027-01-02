import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{i,t as r}from"./kinds-B_WSF6M3.js";import{n as s,t as o}from"./class-detail-Ex0n-miO.js";import{a,i as c,n as l,t as u}from"./fixtures-DfpQBMeF.js";var d,f,p,m,h,g,_,v,y,b,x,S;function C(){return(C=n((()=>{t(),i(),s(),c(),e(),{expect:d,userEvent:f,within:p}=__STORYBOOK_MODULE_TEST__,m={title:`setup/database-classes/ClassDetail`,component:o,args:{kind:r,name:`cloudnative-pg`,sources:l(),errors:[]}},h={name:`Accepted class with its settings, size offers, and servers`},g={name:`Class that its controller refused`,args:{name:`cloudnative-pg-large`}},_={name:`Class that no controller serves, settings kind not installed`,args:{name:`managed-postgres`,read:{ref:u,state:`not-installed`}}},v={name:`Settings of another kind, read as YAML`,args:{name:`managed-postgres`,read:a},play:async({canvasElement:n})=>{let e=p(n);await f.click(e.getByRole(`button`,{name:`Show YAML`})),await d(e.getByRole(`region`,{name:`ManagedPostgresSettings YAML`})).toHaveTextContent(`region: eu-west-1`)}},y={name:`Settings of another kind that the fleet manager may not read`,args:{name:`managed-postgres`,read:{ref:u,state:`forbidden`}}},b={name:`Class and settings lists that are not current`,args:{stale:[`DatabaseServerClass`,`CloudNativePGSettings`]}},x={name:`Class that no longer exists`,args:{name:`removed`}},S=[`Accepted`,`Refused`,`WithoutController`,`OtherKindRead`,`OtherKindForbidden`,`NotCurrent`,`Gone`],h.parameters={...h.parameters,docs:{...h.parameters?.docs,source:{originalSource:`{
  name: "Accepted class with its settings, size offers, and servers",
}`,...h.parameters?.docs?.source}}},g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{
  name: "Class that its controller refused",
  args: { name: "cloudnative-pg-large" },
}`,...g.parameters?.docs?.source}}},_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
  name: "Class that no controller serves, settings kind not installed",
  args: {
    name: "managed-postgres",
    read: { ref: MANAGED_REF, state: "not-installed" },
  },
}`,..._.parameters?.docs?.source}}},v.parameters={...v.parameters,docs:{...v.parameters?.docs,source:{originalSource:`{
  name: "Settings of another kind, read as YAML",
  args: { name: "managed-postgres", read: managedRead },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(canvas.getByRole("button", { name: "Show YAML" }));
    await expect(
      canvas.getByRole("region", { name: "ManagedPostgresSettings YAML" }),
    ).toHaveTextContent("region: eu-west-1");
  },
}`,...v.parameters?.docs?.source}}},y.parameters={...y.parameters,docs:{...y.parameters?.docs,source:{originalSource:`{
  name: "Settings of another kind that the fleet manager may not read",
  args: {
    name: "managed-postgres",
    read: { ref: MANAGED_REF, state: "forbidden" },
  },
}`,...y.parameters?.docs?.source}}},b.parameters={...b.parameters,docs:{...b.parameters?.docs,source:{originalSource:`{
  name: "Class and settings lists that are not current",
  args: { stale: ["DatabaseServerClass", "CloudNativePGSettings"] },
}`,...b.parameters?.docs?.source}}},x.parameters={...x.parameters,docs:{...x.parameters?.docs,source:{originalSource:`{
  name: "Class that no longer exists",
  args: { name: "removed" },
}`,...x.parameters?.docs?.source}}}})))()}C();export{h as Accepted,x as Gone,b as NotCurrent,y as OtherKindForbidden,v as OtherKindRead,g as Refused,_ as WithoutController,S as __namedExportsOrder,m as default};