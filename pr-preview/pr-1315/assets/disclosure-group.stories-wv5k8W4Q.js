import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./react-DZrhAQ_7.js";import{t as i}from"./jsx-runtime-CndCZlyt.js";import{n as a,t as o}from"./disclosure-group-Bg4d0K7D.js";function s({startsOpen:e=!1,...t}){let[n,r]=(0,u.useState)(e);return(0,l.jsx)(o,{...t,open:n,onToggle:r})}function c(e){let t=f(e).getByRole(`button`,{name:/^Brokers/});return{row:t,body:document.getElementById(t.getAttribute(`aria-controls`))}}var l,u,d,f,p,m,h,g,_;function v(){return(v=e((()=>{n(),l=i(),u=r(),a(),t(),{expect:d,within:f}=__STORYBOOK_MODULE_TEST__,p={title:`fleet/DisclosureGroup`,component:s,args:{label:`Brokers`,counts:[{text:`0`}],children:(0,l.jsx)(`p`,{className:`text-sm text-muted`,children:`3 settings: 2 from the preset, 1 default value`})}},m={name:`Closed`,args:{children:(0,l.jsx)(`input`,{"aria-label":`replicas`,defaultValue:`3`})},play:async({canvasElement:e})=>{let{row:t,body:n}=c(e);await d(t).toHaveAttribute(`aria-expanded`,`false`),await d(n.getBoundingClientRect().height).toBe(0);let r=n.querySelector(`input`);await d(r.checkVisibility()).toBe(!1),r.focus(),await d(document.activeElement).not.toBe(r)}},h={name:`Open`,args:{startsOpen:!0},play:async({canvasElement:e})=>{await d(c(e).row).toHaveAttribute(`aria-expanded`,`true`),await d(f(e).getByText(/^3 settings:/)).toBeVisible()}},g={name:`Error count`,args:{heading:!0,counts:[{text:`1`,label:`1 changed in the claim`},{text:`2 errors`,bad:!0}]},play:async({canvasElement:e})=>{let t=f(e);await d(t.getByRole(`heading`,{level:3,name:`Brokers`})).toBeVisible(),await d(t.getByRole(`button`,{name:`Brokers 1 changed in the claim 2 errors`})).toBeVisible(),await d(t.getByText(`2 errors`)).toBeVisible()}},_=[`Closed`,`Open`,`ErrorCount`],m.parameters={...m.parameters,docs:{...m.parameters?.docs,source:{originalSource:`{
  name: "Closed",
  args: {
    children: <input aria-label="replicas" defaultValue="3" />,
  },
  play: async ({ canvasElement }) => {
    const { row, body: closed } = rowAndBody(canvasElement);
    await expect(row).toHaveAttribute("aria-expanded", "false");
    await expect(closed.getBoundingClientRect().height).toBe(0);
    const field = closed.querySelector("input")!;
    await expect(field.checkVisibility()).toBe(false);
    field.focus();
    await expect(document.activeElement).not.toBe(field);
  },
}`,...m.parameters?.docs?.source}}},h.parameters={...h.parameters,docs:{...h.parameters?.docs,source:{originalSource:`{
  name: "Open",
  args: { startsOpen: true },
  play: async ({ canvasElement }) => {
    await expect(rowAndBody(canvasElement).row).toHaveAttribute(
      "aria-expanded",
      "true",
    );
    await expect(within(canvasElement).getByText(/^3 settings:/)).toBeVisible();
  },
}`,...h.parameters?.docs?.source}}},g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{
  name: "Error count",
  args: {
    heading: true,
    counts: [
      { text: "1", label: "1 changed in the claim" },
      { text: "2 errors", bad: true },
    ],
  },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(
      canvas.getByRole("heading", { level: 3, name: "Brokers" }),
    ).toBeVisible();
    await expect(
      canvas.getByRole("button", {
        name: "Brokers 1 changed in the claim 2 errors",
      }),
    ).toBeVisible();
    await expect(canvas.getByText("2 errors")).toBeVisible();
  },
}`,...g.parameters?.docs?.source}}}})))()}v();export{m as Closed,g as ErrorCount,h as Open,_ as __namedExportsOrder,p as default};