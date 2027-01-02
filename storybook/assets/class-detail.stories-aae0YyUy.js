import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{i,n as l}from"./kinds-B_WSF6M3.js";import{n as s,t as o}from"./class-detail-BYEWklwV.js";import{a,i as c,r,t as u}from"./fixtures-BytCbqS1.js";var d,f,p,m,h,g,_,v,y,b,x,S;function C(){return(C=n((()=>{t(),i(),s(),r(),e(),{expect:d,userEvent:f,within:p}=__STORYBOOK_MODULE_TEST__,m={title:`setup/search-classes/ClassDetail`,component:o,args:{kind:l,name:`eck`,sources:a(),errors:[]}},h={name:`Accepted class with its settings and its server`},g={name:`Class that its controller refused, settings that do not exist`,args:{name:`eck-large`}},_={name:`Class that no controller serves, settings kind not installed`,args:{name:`managed-search`,read:{ref:u,state:`not-installed`}}},v={name:`Settings of another kind, read as YAML`,args:{name:`managed-search`,read:c},play:async({canvasElement:n})=>{let e=p(n);await f.click(e.getByRole(`button`,{name:`Show YAML`})),await d(e.getByRole(`region`,{name:`ManagedSearchSettings YAML`})).toHaveTextContent(`region: eu-west-1`)}},y={name:`Settings of another kind that the fleet manager may not read`,args:{name:`managed-search`,read:{ref:u,state:`forbidden`}}},b={name:`Class and settings lists that are not current`,args:{stale:[`SearchServerClass`,`ECKSettings`]}},x={name:`Class that no longer exists`,args:{name:`removed`}},S=[`Accepted`,`Refused`,`WithoutController`,`OtherKindRead`,`OtherKindForbidden`,`NotCurrent`,`Gone`],h.parameters={...h.parameters,docs:{...h.parameters?.docs,source:{originalSource:`{
  name: "Accepted class with its settings and its server",
}`,...h.parameters?.docs?.source}}},g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{
  name: "Class that its controller refused, settings that do not exist",
  args: { name: "eck-large" },
}`,...g.parameters?.docs?.source}}},_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
  name: "Class that no controller serves, settings kind not installed",
  args: {
    name: "managed-search",
    read: { ref: MANAGED_SEARCH_REF, state: "not-installed" },
  },
}`,..._.parameters?.docs?.source}}},v.parameters={...v.parameters,docs:{...v.parameters?.docs,source:{originalSource:`{
  name: "Settings of another kind, read as YAML",
  args: { name: "managed-search", read: managedSearchRead },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(canvas.getByRole("button", { name: "Show YAML" }));
    await expect(
      canvas.getByRole("region", { name: "ManagedSearchSettings YAML" }),
    ).toHaveTextContent("region: eu-west-1");
  },
}`,...v.parameters?.docs?.source}}},y.parameters={...y.parameters,docs:{...y.parameters?.docs,source:{originalSource:`{
  name: "Settings of another kind that the fleet manager may not read",
  args: {
    name: "managed-search",
    read: { ref: MANAGED_SEARCH_REF, state: "forbidden" },
  },
}`,...y.parameters?.docs?.source}}},b.parameters={...b.parameters,docs:{...b.parameters?.docs,source:{originalSource:`{
  name: "Class and settings lists that are not current",
  args: { stale: ["SearchServerClass", "ECKSettings"] },
}`,...b.parameters?.docs?.source}}},x.parameters={...x.parameters,docs:{...x.parameters?.docs,source:{originalSource:`{
  name: "Class that no longer exists",
  args: { name: "removed" },
}`,...x.parameters?.docs?.source}}}})))()}C();export{h as Accepted,x as Gone,b as NotCurrent,y as OtherKindForbidden,v as OtherKindRead,g as Refused,_ as WithoutController,S as __namedExportsOrder,m as default};