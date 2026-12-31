import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-OXVNg_XM.js";import{t as r}from"./react-DZrhAQ_7.js";import{t as i}from"./jsx-runtime-CndCZlyt.js";import{x as a,y as o}from"./labels-CDoxw-wk.js";import{c as ee,s}from"./iframe-C9_9qmM_.js";import{b as c,t as l,y as u}from"./merge-BhpR32ba.js";import{n as te}from"./refs-CNug01Rr.js";import{$ as d,ot as f,t as p}from"./session-DQJwr6b_.js";import{n as m,o as ne}from"./ownership-B6IQOze9.js";import{n as re,t as h}from"./link-GXMz9UN4.js";import{n as ie,r as g,t as _}from"./button-BvrWh3Jd.js";import{n as v,t as y}from"./inline-confirm-BkQFjrrh.js";import{i as b,n as x,r as S,t as C}from"./take-over-choice-BNG-EI8V.js";import{n as w,r as ae,t as oe}from"./toast-CECuaup-.js";import{r as T}from"./claim-edit-BrfMe_f1.js";import{n as E,t as se}from"./git-waiting-line-DfpSaLsN.js";function D(e,t){let{session:n}=f({claim:e,pending:new Map,locks:()=>void 0},[{field:`spec`},{field:`suspend`}],t),r=e.metadata.name??``;return d(n,`${t?`Suspend`:`Resume`} the management plane ${r}`)}function O(){return(O=e((()=>{p()})))()}function k({claim:e,served:t,ownKeycloak:n=!1,apply:r,preview:i,deleteHref:a,writeMode:s,unread:c=[],now:l}){let{toast:u,show:d,dismiss:f}=ae(),{pushes:p}=ee(),{namespace:m,name:h=``,resourceVersion:g}=e.metadata??{},v=te({kind:`CamundaManagementClusterClaim`,namespace:m,name:h}),x=p.find(e=>e.key===v),w=e.metadata?.annotations?.[o],T=x!==void 0&&(`deleted`in x||x.revision!==w),[E,O]=(0,N.useState)(!1),[k,F]=(0,N.useState)(),I=c.length>0||E||T||k!==void 0&&k===g,L=e.metadata?.deletionTimestamp!=null,R=I||L||s===void 0,{uid:z,generation:B}=e.metadata??{},V=A(e),[H,U]=(0,N.useState)(),[W,G]=(0,N.useState)();H!==void 0&&R?U(void 0):H!==void 0&&(H.uid!==z||H.generation!==B||H.owners!==V)&&(U(void 0),G(H.suspend));let K=(0,N.useRef)(null),q=(0,N.useRef)(!1);(0,N.useEffect)(()=>{q.current&&(q.current=!1,K.current?.querySelector(`button`)?.focus())});let J=async(t,n=D(e,t))=>{if(R)return;O(!0),U(void 0),G(void 0);let a=await r(n).catch(e=>({ok:!1,errors:[j(e)]})),o;if(!a.ok&&s===`direct`&&n.takeOver===void 0&&a.errors.some(e=>e.code===`Conflict`)){let e=await i(n).catch(e=>({objects:[],errors:[j(e)]})),r=e.ownership??[];r.length>0&&(o={suspend:t,ownership:r,errors:b(e.errors,r),chosen:!1,uid:z,generation:B,owners:V})}O(!1),o?U(o):(a.ok&&F(g),d(a,`${t?`Suspended`:`Resumed`} the management plane ${h}.`))},Y=e.spec.suspend===!0,X=[`Every workload of the plane stops. Sign-in to ${e.spec.management?.hub?`Hub and Optimize`:`Console, Web Modeler, and Optimize`} stops for every cluster that this plane serves (${t}).`,...n?[P]:[]],Z=[`The served clusters keep running, and the databases keep the data of the plane.`];return(0,M.jsxs)(`div`,{className:`flex max-w-xl flex-col items-end gap-2`,children:[(0,M.jsxs)(`div`,{ref:K,className:`flex flex-wrap items-start justify-end gap-2`,children:[H?(0,M.jsxs)(y,{defaultOpen:!0,danger:H.suspend,triggerLabel:H.suspend?`Suspend`:`Resume`,confirmLabel:`${H.suspend?`Suspend`:`Resume`} the management plane`,goes:H.suspend?X:[],stays:H.suspend?Z:[],confirmDisabled:H.errors.length>0||S(H.ownership,H.chosen),onCancel:()=>{q.current=!0,U(void 0)},onConfirm:()=>void J(H.suspend,ne(D(e,H.suspend),H.ownership)),children:[(0,M.jsx)(C,{ownership:H.ownership,chosen:H.chosen,onChoose:e=>U({...H,chosen:e})}),H.errors.length>0&&(0,M.jsx)(`ul`,{role:`alert`,className:`flex flex-col gap-1 text-bad`,children:H.errors.map((e,t)=>(0,M.jsx)(`li`,{children:e.message},t))})]},`take-over-${H.suspend}`):Y||R?(0,M.jsx)(_,{variant:`outline`,disabled:R,onClick:()=>void J(!1),children:Y?`Resume`:`Suspend`}):(0,M.jsx)(y,{triggerLabel:`Suspend`,confirmLabel:`Suspend the management plane`,goes:X,stays:Z,onOpen:()=>G(void 0),onConfirm:()=>void J(!0)}),I?(0,M.jsx)(_,{variant:`outline`,disabled:!0,children:`Delete`}):(0,M.jsx)(re,{href:a,className:ie({variant:`outline`}),children:`Delete`})]}),W!==void 0&&(0,M.jsxs)(`p`,{className:`text-right text-sm text-muted`,children:[`The plane changed.`,W!==Y&&` Select ${W?`Suspend`:`Resume`} again.`]}),s===void 0&&(0,M.jsx)(`p`,{className:`text-right text-sm text-muted`,children:`Changes are off: the fleet manager could not read its settings.`}),L&&(0,M.jsx)(`p`,{className:`text-right text-sm text-muted`,children:`Suspend and Resume are off while the claim is being deleted.`}),c.length>0&&(0,M.jsxs)(`p`,{className:`text-right text-sm text-muted`,children:[`Suspend and Delete are possible when the fleet manager can read`,` `,c.join(`, `),`.`]}),(0,M.jsx)(se,{pushed:x,liveRevision:w,now:l}),u&&(0,M.jsx)(oe,{result:u,onDismiss:f})]})}function A(e){let t=e;return(c(t,e=>!e.subresource).children.get(`f:spec`)?.children.get(`f:suspend`)?.owners??[]).map(e=>JSON.stringify([e.manager,e.operation,u(e.manager,t)])).sort().join(`
`)}function j(e){return{code:`Unavailable`,message:String(e)}}var M,N,P;function F(){return(F=e((()=>{M=i(),h(),N=r(),T(),s(),E(),v(),x(),w(),g(),a(),l(),O(),m(),P=`Each cluster that uses the Keycloak of this plane as its OIDC issuer loses sign-in: its users and API clients cannot sign in or get tokens until the plane resumes.`})))()}var I,L,R,z,B,V,H,U,W,G,K,q,J,Y,X,Z,Q;function $(){return($=e((()=>{n(),F(),t(),{expect:I,fn:L,userEvent:R,within:z}=__STORYBOOK_MODULE_TEST__,B=e=>({apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaManagementClusterClaim`,metadata:{namespace:`platform`,name:`plane-a`,resourceVersion:`7`},spec:{environments:[`platform`],...e&&{suspend:e}}}),V={title:`planes/PlaneActions`,component:k,args:{claim:B(),served:3,apply:L(async()=>({ok:!0,mode:`direct`})),preview:L(async()=>({objects:[],errors:[]})),deleteHref:`/fleet/planes/platform/plane-a/delete`,writeMode:`direct`,now:`2026-11-15T12:00:00Z`}},H={name:`Running plane`},U={name:`Suspend open`,play:async({canvasElement:e})=>{let t=z(e);await R.click(t.getByRole(`button`,{name:`Suspend`})),await I(t.getByRole(`button`,{name:`Suspend the management plane`})).toBeVisible()}},W={name:`Suspended, with Resume`,args:{claim:B(!0)}},G={name:`Plane not read`,args:{unread:[`CamundaManagementCluster`]}},K={name:`Suspend open, own Keycloak`,args:{ownKeycloak:!0},play:async({canvasElement:e})=>{let t=z(e);await R.click(t.getByRole(`button`,{name:`Suspend`})),await I(t.getByText(/uses the Keycloak of this plane as its OIDC issuer/)).toBeVisible()}},q={name:`Claim being deleted`,args:{claim:{...B(),metadata:{...B().metadata,deletionTimestamp:`2026-11-15T11:00:00Z`}}}},J={name:`Write mode not known`,args:{writeMode:void 0}},Y={apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaManagementClusterClaim`,namespace:`platform`,name:`plane-a`},X={code:`Conflict`,message:`conflict with "kubectl"`,path:`spec.suspend`,manager:`kubectl`,ref:Y},Z={name:`Suspend asks to take over`,args:{apply:L(async e=>e.takeOver?{ok:!0,mode:`direct`}:{ok:!1,errors:[X]}),preview:L(async()=>({objects:[],errors:[X],ownership:[{ref:Y,changed:[{path:`spec.suspend`,steps:[{field:`spec`},{field:`suspend`}],managers:[{name:`kubectl`,operation:`Apply`,kind:`other`,known:!0}]}],cleared:[]}]}))},play:async({canvasElement:e})=>{let t=z(e);await R.click(t.getByRole(`button`,{name:`Suspend`})),await R.click(t.getByRole(`button`,{name:`Suspend the management plane`})),await I(await t.findByRole(`group`,{name:`Fields that another tool set`})).toBeVisible(),await I(t.getByRole(`button`,{name:`Suspend the management plane`})).toBeDisabled()}},Q=[`Running`,`SuspendOpen`,`Suspended`,`NotRead`,`KeycloakSuspendOpen`,`ClaimDeleting`,`ChangesOff`,`SuspendAsksToTakeOver`],H.parameters={...H.parameters,docs:{...H.parameters?.docs,source:{originalSource:`{ name: "Running plane" }`,...H.parameters?.docs?.source}}},U.parameters={...U.parameters,docs:{...U.parameters?.docs,source:{originalSource:`{
  name: "Suspend open",
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(canvas.getByRole("button", { name: "Suspend" }));
    await expect(
      canvas.getByRole("button", { name: "Suspend the management plane" }),
    ).toBeVisible();
  },
}`,...U.parameters?.docs?.source}}},W.parameters={...W.parameters,docs:{...W.parameters?.docs,source:{originalSource:`{
  name: "Suspended, with Resume",
  args: { claim: claim(true) },
}`,...W.parameters?.docs?.source}}},G.parameters={...G.parameters,docs:{...G.parameters?.docs,source:{originalSource:`{
  name: "Plane not read",
  args: { unread: ["CamundaManagementCluster"] },
}`,...G.parameters?.docs?.source}}},K.parameters={...K.parameters,docs:{...K.parameters?.docs,source:{originalSource:`{
  name: "Suspend open, own Keycloak",
  args: { ownKeycloak: true },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(canvas.getByRole("button", { name: "Suspend" }));
    await expect(
      canvas.getByText(/uses the Keycloak of this plane as its OIDC issuer/),
    ).toBeVisible();
  },
}`,...K.parameters?.docs?.source}}},q.parameters={...q.parameters,docs:{...q.parameters?.docs,source:{originalSource:`{
  name: "Claim being deleted",
  args: {
    claim: {
      ...claim(),
      metadata: {
        ...claim().metadata,
        deletionTimestamp: "2026-11-15T11:00:00Z",
      },
    } as Resource<"CamundaManagementClusterClaim">,
  },
}`,...q.parameters?.docs?.source}}},J.parameters={...J.parameters,docs:{...J.parameters?.docs,source:{originalSource:`{
  name: "Write mode not known",
  args: { writeMode: undefined },
}`,...J.parameters?.docs?.source}}},Z.parameters={...Z.parameters,docs:{...Z.parameters?.docs,source:{originalSource:`{
  name: "Suspend asks to take over",
  args: {
    // kubectl set spec.suspend, so a write without the take-over conflicts.
    apply: fn(async (change: Change): Promise<WriteResult> =>
      change.takeOver
        ? { ok: true, mode: "direct" }
        : { ok: false, errors: [conflict] },
    ),
    preview: fn(async (): Promise<Preview> => ({
      objects: [],
      errors: [conflict],
      ownership: [
        {
          ref,
          changed: [
            {
              path: "spec.suspend",
              steps: [{ field: "spec" }, { field: "suspend" }],
              managers: [
                {
                  name: "kubectl",
                  operation: "Apply",
                  kind: "other" as const,
                  known: true,
                },
              ],
            },
          ],
          cleared: [],
        },
      ],
    })),
  },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.click(canvas.getByRole("button", { name: "Suspend" }));
    await userEvent.click(
      canvas.getByRole("button", { name: "Suspend the management plane" }),
    );
    await expect(
      await canvas.findByRole("group", {
        name: "Fields that another tool set",
      }),
    ).toBeVisible();
    await expect(
      canvas.getByRole("button", { name: "Suspend the management plane" }),
    ).toBeDisabled();
  },
}`,...Z.parameters?.docs?.source}}}})))()}$();export{J as ChangesOff,q as ClaimDeleting,K as KeycloakSuspendOpen,G as NotRead,H as Running,Z as SuspendAsksToTakeOver,U as SuspendOpen,W as Suspended,Q as __namedExportsOrder,V as default};