import{n as e}from"./rolldown-runtime-BFuRBzZv.js";import{c as t,s}from"./iframe-4K3DccfM.js";import{n,t as S}from"./runtime-C8xLgfVL.js";import{t as c}from"./react-CZ2p1054.js";import{t as y}from"./jsx-runtime-CGaD2xCj.js";import{x,y as ee}from"./labels-BCdMnIH1.js";import{a,n as te,t as ne}from"./browser-session-Bldch27n.js";import{n as re,r,t as u}from"./button-B0zFgUC8.js";import{n as ie,t as d}from"./link-G6QJnJL-.js";import{b,t as p,y as ae}from"./merge-CVgTrgwv.js";import{n as m}from"./refs-C0jmFQLA.js";import{ct as h,t as g,tt as _}from"./session-xilh9wN3.js";import{n as v,o}from"./ownership-EPt5umyp.js";import{n as f,t as l}from"./inline-confirm-CZzXyKZB.js";import{i,n as C,r as w,t as oe}from"./take-over-choice-DB0lh_PR.js";import{n as T,r as se,t as ce}from"./toast-VjzTxJNE.js";import{r as E}from"./claim-edit-CAul5ut9.js";import{n as D,t as O}from"./git-waiting-line-DsKlgQ9x.js";function k(e,t){let{session:s}=h({claim:e,pending:new Map,locks:()=>void 0},[{field:`spec`},{field:`suspend`}],t),n=e.metadata.name??``;return _(s,`${t?`Suspend`:`Resume`} the management plane ${n}`)}function A(){return(A=e((()=>{g()})))()}function j({claim:e,served:s,ownKeycloak:n=!1,apply:S,preview:c,deleteHref:y,writeMode:x,unread:a=[],now:r}){let{toast:d,show:p,dismiss:h}=se(),{pushes:g}=t(),{namespace:_,name:v=``,resourceVersion:f}=e.metadata??{},C=m({kind:`CamundaManagementClusterClaim`,namespace:_,name:v}),T=g.find(e=>e.key===C),E=e.metadata?.annotations?.[ee],D=T!==void 0&&(`deleted`in T||T.revision!==E),[A,j]=(0,N.useState)(!1),[F,I]=(0,N.useState)(),L=a.length>0||A||D||F!==void 0&&F===f,R=e.metadata?.deletionTimestamp!=null,z=L||R||x===void 0,{uid:B,generation:V}=e.metadata??{},H=function(e){let t=e;return(b(t,e=>!e.subresource).children.get(`f:spec`)?.children.get(`f:suspend`)?.owners??[]).map(e=>JSON.stringify([e.manager,e.operation,ae(e.manager,t)])).sort().join(`
`)}(e),[U,W]=(0,N.useState)(),[G,K]=(0,N.useState)();U!==void 0&&z?W(void 0):U!==void 0&&(U.uid!==B||U.generation!==V||U.owners!==H)&&(W(void 0),K(U.suspend));let q=(0,N.useRef)(null),J=(0,N.useRef)(!1);(0,N.useEffect)(()=>{J.current&&(J.current=!1,q.current?.querySelector(`button`)?.focus())});let Y=async(t,s=k(e,t))=>{if(z)return;j(!0),W(void 0),K(void 0);let n=await S(s).catch(te),y;if(!n.ok&&x===`direct`&&s.takeOver===void 0&&n.errors.some(e=>e.code===`Conflict`)){let e=await c(s).catch(ne),n=e.ownership??[];n.length>0&&(y={suspend:t,ownership:n,errors:i(e.errors,n),chosen:!1,uid:B,generation:V,owners:H})}j(!1),y?W(y):(n.ok&&I(f),p(n,`${t?`Suspended`:`Resumed`} the management plane ${v}.`))},X=e.spec.suspend===!0,Z=[`Every workload of the plane stops. Sign-in to ${e.spec.management?.hub?`Hub and Optimize`:`Console, Web Modeler, and Optimize`} stops for every cluster that this plane serves (${s}).`,...n?[P]:[]],Q=[`The served clusters keep running, and the databases keep the data of the plane.`];return(0,M.jsxs)(`div`,{className:`flex max-w-xl flex-col items-end gap-2`,children:[(0,M.jsxs)(`div`,{ref:q,className:`flex flex-wrap items-start justify-end gap-2`,children:[U?(0,M.jsxs)(l,{defaultOpen:!0,danger:U.suspend,triggerLabel:U.suspend?`Suspend`:`Resume`,confirmLabel:`${U.suspend?`Suspend`:`Resume`} the management plane`,goes:U.suspend?Z:[],stays:U.suspend?Q:[],confirmDisabled:U.errors.length>0||w(U.ownership,U.chosen),onCancel:()=>{J.current=!0,W(void 0)},onConfirm:()=>void Y(U.suspend,o(k(e,U.suspend),U.ownership)),children:[(0,M.jsx)(oe,{ownership:U.ownership,chosen:U.chosen,onChoose:e=>W({...U,chosen:e})}),U.errors.length>0&&(0,M.jsx)(`ul`,{role:`alert`,className:`flex flex-col gap-1 text-bad`,children:U.errors.map((e,t)=>(0,M.jsx)(`li`,{children:e.message},t))})]},`take-over-${U.suspend}`):X||z?(0,M.jsx)(u,{variant:`outline`,disabled:z,onClick:()=>void Y(!1),children:X?`Resume`:`Suspend`}):(0,M.jsx)(l,{triggerLabel:`Suspend`,confirmLabel:`Suspend the management plane`,goes:Z,stays:Q,onOpen:()=>K(void 0),onConfirm:()=>void Y(!0)}),L?(0,M.jsx)(u,{variant:`outline`,disabled:!0,children:`Delete`}):(0,M.jsx)(ie,{href:y,className:re({variant:`outline`}),children:`Delete`})]}),G!==void 0&&(0,M.jsxs)(`p`,{className:`text-right text-sm text-muted`,children:[`The plane changed.`,G!==X&&` Select ${G?`Suspend`:`Resume`} again.`]}),x===void 0&&(0,M.jsx)(`p`,{className:`text-right text-sm text-muted`,children:`Changes are off: the fleet manager could not read its settings.`}),R&&(0,M.jsx)(`p`,{className:`text-right text-sm text-muted`,children:`Suspend and Resume are off while the claim is being deleted.`}),a.length>0&&(0,M.jsxs)(`p`,{className:`text-right text-sm text-muted`,children:[`Suspend and Delete are possible when the fleet manager can read`,` `,a.join(`, `),`.`]}),(0,M.jsx)(O,{pushed:T,liveRevision:E,now:r}),d&&(0,M.jsx)(ce,{result:d,onDismiss:h})]})}var M,N,P;function F(){return(F=e((()=>{M=y(),d(),N=c(),E(),s(),D(),f(),C(),T(),r(),a(),x(),p(),A(),v(),P=`Each cluster that uses the Keycloak of this plane as its OIDC issuer loses sign-in: its users and API clients cannot sign in or get tokens until the plane resumes.`})))()}var I,L,R,z,B,V,H,U,W,G,K,q,J,Y,X,Z,Q;function $(){return($=e((()=>{S(),F(),n(),{expect:I,fn:L,userEvent:R,within:z}=__STORYBOOK_MODULE_TEST__,B=e=>({apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaManagementClusterClaim`,metadata:{namespace:`platform`,name:`plane-a`,resourceVersion:`7`},spec:{environments:[`platform`],...e&&{suspend:e}}}),V={title:`planes/PlaneActions`,component:j,args:{claim:B(),served:3,apply:L(async()=>({ok:!0,mode:`direct`})),preview:L(async()=>({objects:[],errors:[]})),deleteHref:`/fleet/planes/platform/plane-a/delete`,writeMode:`direct`,now:`2026-11-15T12:00:00Z`}},H={name:`Running plane`},U={name:`Suspend open`,play:async({canvasElement:e})=>{let t=z(e);await R.click(t.getByRole(`button`,{name:`Suspend`})),await I(t.getByRole(`button`,{name:`Suspend the management plane`})).toBeVisible()}},W={name:`Suspended, with Resume`,args:{claim:B(!0)}},G={name:`Plane not read`,args:{unread:[`CamundaManagementCluster`]}},K={name:`Suspend open, own Keycloak`,args:{ownKeycloak:!0},play:async({canvasElement:e})=>{let t=z(e);await R.click(t.getByRole(`button`,{name:`Suspend`})),await I(t.getByText(/uses the Keycloak of this plane as its OIDC issuer/)).toBeVisible()}},q={name:`Claim being deleted`,args:{claim:{...B(),metadata:{...B().metadata,deletionTimestamp:`2026-11-15T11:00:00Z`}}}},J={name:`Write mode not known`,args:{writeMode:void 0}},Y={apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaManagementClusterClaim`,namespace:`platform`,name:`plane-a`},X={code:`Conflict`,message:`conflict with "kubectl"`,path:`spec.suspend`,manager:`kubectl`,ref:Y},Z={name:`Suspend asks to take over`,args:{apply:L(async e=>e.takeOver?{ok:!0,mode:`direct`}:{ok:!1,errors:[X]}),preview:L(async()=>({objects:[],errors:[X],ownership:[{ref:Y,changed:[{path:`spec.suspend`,steps:[{field:`spec`},{field:`suspend`}],managers:[{name:`kubectl`,operation:`Apply`,kind:`other`,known:!0}]}],cleared:[]}]}))},play:async({canvasElement:e})=>{let t=z(e);await R.click(t.getByRole(`button`,{name:`Suspend`})),await R.click(t.getByRole(`button`,{name:`Suspend the management plane`})),await I(await t.findByRole(`group`,{name:`Fields that another tool set`})).toBeVisible(),await I(t.getByRole(`button`,{name:`Suspend the management plane`})).toBeDisabled()}},Q=[`Running`,`SuspendOpen`,`Suspended`,`NotRead`,`KeycloakSuspendOpen`,`ClaimDeleting`,`ChangesOff`,`SuspendAsksToTakeOver`],H.parameters={...H.parameters,docs:{...H.parameters?.docs,source:{originalSource:`{ name: "Running plane" }`,...H.parameters?.docs?.source}}},U.parameters={...U.parameters,docs:{...U.parameters?.docs,source:{originalSource:`{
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