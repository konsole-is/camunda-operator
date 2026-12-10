import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{c as r,t as i}from"./session-CVVRxIjn.js";import{i as a,s as o,t as s}from"./fixtures-CuDqMDSW.js";var c,l,u,d,f,p,m,h,g,_,v,y,b;function x(){return(x=e((()=>{n(),i(),a(),t(),{expect:c,fn:l,waitFor:u,within:d}=__STORYBOOK_MODULE_TEST__,f=[{field:`spec`},{field:`cluster`},{field:`zeebe`},{field:`replicas`}],p={title:`fleet/ClaimReview`,component:s,args:{claim:{...o,metadata:{...o.metadata,resourceVersion:`41`}},changes:[{steps:f,value:5}],mode:`direct`,impacts:[`Broker pods restart.`],preview:l(async()=>({objects:[],errors:[]})),apply:l(async()=>({ok:!0,mode:`direct`})),show:l(),onWritten:l(),onRefused:l(),onCancel:l()}},m={name:`Direct`},h={name:`Git`,args:{mode:`git`}},g={name:`With caution`,args:{caution:`A backup of orders runs now. The rollout makes it fail.`}},_={name:`Refused by the page`,args:{blocking:[`zeebe.resources: The CPU limit of 1 is below the CPU request of 2. A field that you cleared stays in the claim that the save leaves, or gets its default value again. That causes this error. Go back and change the edit, or take the fields over when the review offers that.`]},play:async({canvasElement:e,args:t})=>{let n=d(e);await u(()=>c(t.preview).toHaveBeenCalled()),await c(n.getByRole(`alert`)).toHaveTextContent(`A field that you cleared stays in the claim that the save leaves`),await c(n.getByRole(`button`,{name:`Save`})).toBeDisabled()}},v={name:`Preview refused`,args:{changes:[{steps:f,value:0}],impacts:[],preview:l(async()=>({objects:[],errors:[{code:`Invalid`,message:`Invalid value: 0: must be greater than or equal to 1`,path:`spec.cluster.zeebe.replicas`}]}))}},y={name:`Stale`,args:{preview:l(async()=>({objects:[],errors:[{code:`Stale`,message:r}]}))}},b=[`Direct`,`Git`,`WithCaution`,`RefusedByThePage`,`PreviewRefused`,`Stale`],m.parameters={...m.parameters,docs:{...m.parameters?.docs,source:{originalSource:`{ name: "Direct" }`,...m.parameters?.docs?.source}}},h.parameters={...h.parameters,docs:{...h.parameters?.docs,source:{originalSource:`{ name: "Git", args: { mode: "git" } }`,...h.parameters?.docs?.source}}},g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{
  name: "With caution",
  args: {
    caution: "A backup of orders runs now. The rollout makes it fail.",
  },
}`,...g.parameters?.docs?.source}}},_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
  name: "Refused by the page",
  args: {
    blocking: [
      "zeebe.resources: The CPU limit of 1 is below the CPU request of 2. A field that you cleared stays in the claim that the save leaves, or gets its default value again. That causes this error. Go back and change the edit, or take the fields over when the review offers that.",
    ],
  },
  play: async ({ canvasElement, args }) => {
    const canvas = within(canvasElement);
    await waitFor(() => expect(args.preview).toHaveBeenCalled());
    await expect(canvas.getByRole("alert")).toHaveTextContent(
      "A field that you cleared stays in the claim that the save leaves",
    );
    await expect(canvas.getByRole("button", { name: "Save" })).toBeDisabled();
  },
}`,..._.parameters?.docs?.source}}},v.parameters={...v.parameters,docs:{...v.parameters?.docs,source:{originalSource:`{
  name: "Preview refused",
  args: {
    changes: [{ steps: replicas, value: 0 }],
    impacts: [],
    preview: fn(async (): Promise<Preview> => ({
      objects: [],
      errors: [
        {
          code: "Invalid",
          message: "Invalid value: 0: must be greater than or equal to 1",
          path: "spec.cluster.zeebe.replicas",
        },
      ],
    })),
  },
}`,...v.parameters?.docs?.source}}},y.parameters={...y.parameters,docs:{...y.parameters?.docs,source:{originalSource:`{
  name: "Stale",
  args: {
    preview: fn(async (): Promise<Preview> => ({
      objects: [],
      errors: [{ code: "Stale", message: STALE_CLAIM_MESSAGE }],
    })),
  },
}`,...y.parameters?.docs?.source}}}})))()}x();export{m as Direct,h as Git,v as PreviewRefused,_ as RefusedByThePage,y as Stale,g as WithCaution,b as __namedExportsOrder,p as default};