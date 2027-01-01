import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-OXVNg_XM.js";import{t as r}from"./react-DZrhAQ_7.js";import{t as i}from"./jsx-runtime-CndCZlyt.js";import{x as a,y as o}from"./labels-CDoxw-wk.js";import{a as s,n as ee,t as te}from"./browser-session-CXRNO6Ff.js";import{c as ne,s as c}from"./iframe-B1dC6tQ6.js";import{n as re,r as l,t as u}from"./button-DTQ_140g.js";import{n as d,t as f}from"./link-GXMz9UN4.js";import{b as p,t as m,y as h}from"./merge-CsLsZmZS.js";import{n as ie}from"./refs-CNug01Rr.js";import{$ as g,ot as _,t as v}from"./session-BFeMeVH1.js";import{n as y,o as b}from"./ownership-mdKz0f3J.js";import{n as x,t as S}from"./inline-confirm-BOjg7GAQ.js";import{i as ae,n as C,r as oe,t as se}from"./take-over-choice-CL_NvzBj.js";import{n as w,r as ce,t as T}from"./toast-ByjWNIvE.js";import{r as E}from"./claim-edit-kePlMj3v.js";import{n as D,t as le}from"./git-waiting-line-DfpSaLsN.js";function O(e,t){let{session:n}=_({claim:e,pending:new Map,locks:()=>void 0},[{field:`spec`},{field:`suspend`}],t),r=e.metadata.name??``;return g(n,`${t?`Suspend`:`Resume`} the management plane ${r}`)}function k(){return(k=e((()=>{v()})))()}function A({claim:e,served:t,ownKeycloak:n=!1,apply:r,preview:i,deleteHref:a,writeMode:s,unread:c=[],now:l}){let{toast:f,show:p,dismiss:m}=ce(),{pushes:h}=ne(),{namespace:g,name:_=``,resourceVersion:v}=e.metadata??{},y=ie({kind:`CamundaManagementClusterClaim`,namespace:g,name:_}),x=h.find(e=>e.key===y),C=e.metadata?.annotations?.[o],w=x!==void 0&&(`deleted`in x||x.revision!==C),[E,D]=(0,N.useState)(!1),[k,A]=(0,N.useState)(),F=c.length>0||E||w||k!==void 0&&k===v,I=e.metadata?.deletionTimestamp!=null,L=F||I||s===void 0,{uid:R,generation:z}=e.metadata??{},B=j(e),[V,H]=(0,N.useState)(),[U,W]=(0,N.useState)();V!==void 0&&L?H(void 0):V!==void 0&&(V.uid!==R||V.generation!==z||V.owners!==B)&&(H(void 0),W(V.suspend));let G=(0,N.useRef)(null),K=(0,N.useRef)(!1);(0,N.useEffect)(()=>{K.current&&(K.current=!1,G.current?.querySelector(`button`)?.focus())});let q=async(t,n=O(e,t))=>{if(L)return;D(!0),H(void 0),W(void 0);let a=await r(n).catch(ee),o;if(!a.ok&&s===`direct`&&n.takeOver===void 0&&a.errors.some(e=>e.code===`Conflict`)){let e=await i(n).catch(te),r=e.ownership??[];r.length>0&&(o={suspend:t,ownership:r,errors:ae(e.errors,r),chosen:!1,uid:R,generation:z,owners:B})}D(!1),o?H(o):(a.ok&&A(v),p(a,`${t?`Suspended`:`Resumed`} the management plane ${_}.`))},J=e.spec.suspend===!0,Y=[`Every workload of the plane stops. Sign-in to ${e.spec.management?.hub?`Hub and Optimize`:`Console, Web Modeler, and Optimize`} stops for every cluster that this plane serves (${t}).`,...n?[P]:[]],X=[`The served clusters keep running, and the databases keep the data of the plane.`];return(0,M.jsxs)(`div`,{className:`flex max-w-xl flex-col items-end gap-2`,children:[(0,M.jsxs)(`div`,{ref:G,className:`flex flex-wrap items-start justify-end gap-2`,children:[V?(0,M.jsxs)(S,{defaultOpen:!0,danger:V.suspend,triggerLabel:V.suspend?`Suspend`:`Resume`,confirmLabel:`${V.suspend?`Suspend`:`Resume`} the management plane`,goes:V.suspend?Y:[],stays:V.suspend?X:[],confirmDisabled:V.errors.length>0||oe(V.ownership,V.chosen),onCancel:()=>{K.current=!0,H(void 0)},onConfirm:()=>void q(V.suspend,b(O(e,V.suspend),V.ownership)),children:[(0,M.jsx)(se,{ownership:V.ownership,chosen:V.chosen,onChoose:e=>H({...V,chosen:e})}),V.errors.length>0&&(0,M.jsx)(`ul`,{role:`alert`,className:`flex flex-col gap-1 text-bad`,children:V.errors.map((e,t)=>(0,M.jsx)(`li`,{children:e.message},t))})]},`take-over-${V.suspend}`):J||L?(0,M.jsx)(u,{variant:`outline`,disabled:L,onClick:()=>void q(!1),children:J?`Resume`:`Suspend`}):(0,M.jsx)(S,{triggerLabel:`Suspend`,confirmLabel:`Suspend the management plane`,goes:Y,stays:X,onOpen:()=>W(void 0),onConfirm:()=>void q(!0)}),F?(0,M.jsx)(u,{variant:`outline`,disabled:!0,children:`Delete`}):(0,M.jsx)(d,{href:a,className:re({variant:`outline`}),children:`Delete`})]}),U!==void 0&&(0,M.jsxs)(`p`,{className:`text-right text-sm text-muted`,children:[`The plane changed.`,U!==J&&` Select ${U?`Suspend`:`Resume`} again.`]}),s===void 0&&(0,M.jsx)(`p`,{className:`text-right text-sm text-muted`,children:`Changes are off: the fleet manager could not read its settings.`}),I&&(0,M.jsx)(`p`,{className:`text-right text-sm text-muted`,children:`Suspend and Resume are off while the claim is being deleted.`}),c.length>0&&(0,M.jsxs)(`p`,{className:`text-right text-sm text-muted`,children:[`Suspend and Delete are possible when the fleet manager can read`,` `,c.join(`, `),`.`]}),(0,M.jsx)(le,{pushed:x,liveRevision:C,now:l}),f&&(0,M.jsx)(T,{result:f,onDismiss:m})]})}function j(e){let t=e;return(p(t,e=>!e.subresource).children.get(`f:spec`)?.children.get(`f:suspend`)?.owners??[]).map(e=>JSON.stringify([e.manager,e.operation,h(e.manager,t)])).sort().join(`
`)}var M,N,P;function F(){return(F=e((()=>{M=i(),f(),N=r(),E(),c(),D(),x(),C(),w(),l(),s(),a(),m(),k(),y(),P=`Each cluster that uses the Keycloak of this plane as its OIDC issuer loses sign-in: its users and API clients cannot sign in or get tokens until the plane resumes.`})))()}var I,L,R,z,B,V,H,U,W,G,K,q,J,Y,X,Z,Q;function $(){return($=e((()=>{n(),F(),t(),{expect:I,fn:L,userEvent:R,within:z}=__STORYBOOK_MODULE_TEST__,B=e=>({apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaManagementClusterClaim`,metadata:{namespace:`platform`,name:`plane-a`,resourceVersion:`7`},spec:{environments:[`platform`],...e&&{suspend:e}}}),V={title:`planes/PlaneActions`,component:A,args:{claim:B(),served:3,apply:L(async()=>({ok:!0,mode:`direct`})),preview:L(async()=>({objects:[],errors:[]})),deleteHref:`/fleet/planes/platform/plane-a/delete`,writeMode:`direct`,now:`2026-11-15T12:00:00Z`}},H={name:`Running plane`},U={name:`Suspend open`,play:async({canvasElement:e})=>{let t=z(e);await R.click(t.getByRole(`button`,{name:`Suspend`})),await I(t.getByRole(`button`,{name:`Suspend the management plane`})).toBeVisible()}},W={name:`Suspended, with Resume`,args:{claim:B(!0)}},G={name:`Plane not read`,args:{unread:[`CamundaManagementCluster`]}},K={name:`Suspend open, own Keycloak`,args:{ownKeycloak:!0},play:async({canvasElement:e})=>{let t=z(e);await R.click(t.getByRole(`button`,{name:`Suspend`})),await I(t.getByText(/uses the Keycloak of this plane as its OIDC issuer/)).toBeVisible()}},q={name:`Claim being deleted`,args:{claim:{...B(),metadata:{...B().metadata,deletionTimestamp:`2026-11-15T11:00:00Z`}}}},J={name:`Write mode not known`,args:{writeMode:void 0}},Y={apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaManagementClusterClaim`,namespace:`platform`,name:`plane-a`},X={code:`Conflict`,message:`conflict with "kubectl"`,path:`spec.suspend`,manager:`kubectl`,ref:Y},Z={name:`Suspend asks to take over`,args:{apply:L(async e=>e.takeOver?{ok:!0,mode:`direct`}:{ok:!1,errors:[X]}),preview:L(async()=>({objects:[],errors:[X],ownership:[{ref:Y,changed:[{path:`spec.suspend`,steps:[{field:`spec`},{field:`suspend`}],managers:[{name:`kubectl`,operation:`Apply`,kind:`other`,known:!0}]}],cleared:[]}]}))},play:async({canvasElement:e})=>{let t=z(e);await R.click(t.getByRole(`button`,{name:`Suspend`})),await R.click(t.getByRole(`button`,{name:`Suspend the management plane`})),await I(await t.findByRole(`group`,{name:`Fields that another tool set`})).toBeVisible(),await I(t.getByRole(`button`,{name:`Suspend the management plane`})).toBeDisabled()}},Q=[`Running`,`SuspendOpen`,`Suspended`,`NotRead`,`KeycloakSuspendOpen`,`ClaimDeleting`,`ChangesOff`,`SuspendAsksToTakeOver`],H.parameters={...H.parameters,docs:{...H.parameters?.docs,source:{originalSource:`{ name: "Running plane" }`,...H.parameters?.docs?.source}}},U.parameters={...U.parameters,docs:{...U.parameters?.docs,source:{originalSource:`{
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