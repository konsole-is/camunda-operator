import{n as e}from"./rolldown-runtime-BFuRBzZv.js";import{n as t,t as n}from"./runtime-JFDTvmPg.js";import{t as d}from"./jsx-runtime-CGaD2xCj.js";import{c,x}from"./labels-BCdMnIH1.js";import{n as o}from"./json-B5v_4obY.js";import{m,o as ee,t as l,u}from"./policy-DUBUUyf0.js";import{i,r}from"./not-read-D38qe2O2.js";import{a,i as te,r as p}from"./deletion-CNmxg25z.js";import{a as y,c as h,i as g,n as _,r as v,s}from"./delete-cluster-view-CUn17Hsq.js";function b(){return(b=e((()=>{l()})))()}function f(e){return typeof e==`string`&&e!==``?e:void 0}function S(){return(S=e((()=>{l()})))()}function C(e,t,n=[],d=!1){let{claim:x}=e,l=x.metadata?.name??``,i=x.metadata?.namespace??``,r=function(e,t,n){let{claim:d}=e,x=e.namespace?.metadata?.labels?.[c],o=x===void 0?void 0:e.environments.find(e=>e.metadata?.name===x);return u({claim:{...d,spec:{...d.spec,plugins:d.spec?.plugins}},environment:o,sections:e.sections,registrations:e.registrations,registrationsRead:!t.includes(`PluginRegistration`),livePass:m(d,e.requests,n),kind:`CamundaManagementClusterClaim`})}(e,n,d),a=x.metadata?.uid,p=e=>a!==void 0&&(e.metadata?.ownerReferences??[]).some(e=>e.controller===!0&&e.uid===a),y=e.requests.filter(p),h=te({claim:x,sections:e.sections,registrations:e.registrations,requests:y,policy:t}),g=n.includes(`CamundaManagementCluster`),_=e.plane?p(e.plane):x.status?.managementCluster?.name===l,v=_?e.plane:void 0,s=g?void 0:v?.status?.managementAuthConfig||void 0,b=(e,t)=>({kind:e,name:t,label:`${e} ${t}`}),S=[..._?[b(`CamundaManagementCluster`,l)]:[],...y.map(e=>{let t=e.metadata?.name??``,n=x.status?.requests?.find(e=>e.name===t)?.section??e.spec?.section,d=h.find(e=>e.section===n)?.label;return{...b(`PluginRequest`,t),...d&&{label:`${d} request ${t}`}}}),b(`CamundaManagementClusterClaim`,l)],C=!n.includes(`CamundaOptimize`);return{name:l,namespace:i,choice:{...r,policy:t},keepRefused:r.policy===`Orphan`&&r.alwaysDeleted.length>0,targets:S,kept:e.plane&&!_?[{...b(`CamundaManagementCluster`,l),note:T}]:[],groups:h,...!g&&{served:v?function(e){let{plane:t,namespaces:n,environments:d,environmentsUnread:c}=e,x=t?.status?.clusters;return Array.isArray(x)?x.flatMap(e=>{if(typeof e!=`object`||!e)return[];let t=f(e.namespace),x=f(e.name);if(t===void 0||x===void 0)return[];let o=f(e.reason),m=f(e.message),l=n.find(e=>e.metadata?.name===t),u=c||!l?void 0:ee(l,d);return[{namespace:t,name:x,...u!==void 0&&{environment:u},...c&&{environmentUnknown:!0},attached:e.attached===!0,...o!==void 0&&{reason:o},...m!==void 0&&{message:m},href:`/fleet/clusters/${encodeURIComponent(t)}/${encodeURIComponent(x)}`}]}):[]}({plane:v,namespaces:[],environments:[]}).filter(e=>e.attached).map(({namespace:e,name:t})=>({namespace:e,name:t})):[]},...s&&{contract:s},...s&&C&&{readers:function(e,t){return t===void 0?[]:e.filter(e=>e.spec?.managementAuthRef===t).sort((e,t)=>o(e.metadata?.namespace??``,t.metadata?.namespace??``)||o(e.metadata?.name??``,t.metadata?.name??``))}(e.optimizes,s).map(e=>({namespace:e.metadata?.namespace??``,name:e.metadata?.name??``}))},ownKeycloak:v?.spec?.identityProvider?.keycloak!=null,unread:[...n],fatesKnown:!n.some(e=>w.includes(e))}}var w,T;function E(){return(E=e((()=>{a(),x(),l(),b(),S(),w=[`PluginRequest`,`PluginRegistration`,`PluginSection`],T=`Kept: the claim did not make it`})))()}function ne({model:e,mode:t,policyStep:n,...d}){let{name:c,namespace:x}=e;return(0,O.jsx)(g,{subject:`management plane`,name:c,back:{href:`/fleet/planes/${encodeURIComponent(x)}/${encodeURIComponent(c)}`,label:`Back to the management plane`},done:{href:`/fleet/planes`,label:`All management planes`},deletedText:e.kept.length>0?`The claim ${c} is deleted. The management plane ${c} stays: the claim did not make it.`:`The management plane ${c} is deleted.`,choice:e.choice,keepRefusedOnDelete:e.keepRefused,unread:e.unread,effects:function(e,t){let n=e=>e.map(e=>(0,O.jsxs)(`li`,{children:[e.label,e.note&&(0,O.jsxs)(`span`,{className:`text-muted`,children:[`: `,e.note]})]},`${e.kind}/${e.name}`)),d=e.unread.includes(`CamundaManagementCluster`),c=e=>!d||e.kind!==`CamundaManagementCluster`,x=e.targets.filter(e=>e.kind!==`PluginRequest`&&c(e)),o=e.kept.filter(c),m=e.served;return[(0,O.jsxs)(`div`,{className:`flex flex-col gap-1`,children:[(0,O.jsx)(`span`,{className:`font-medium text-text`,children:`Always deleted`}),(0,O.jsxs)(`ul`,{className:`flex flex-col gap-0.5`,children:[n(x),x.some(e=>e.kind===`CamundaManagementCluster`)&&(0,O.jsx)(`li`,{className:`text-muted`,children:`The plane takes its workloads, Services, and generated Secrets with it.`})]})]},`always`),...o.length>0?[(0,O.jsxs)(`div`,{className:`flex flex-col gap-1`,children:[(0,O.jsx)(`span`,{className:`font-medium text-text`,children:`Kept`}),(0,O.jsx)(`ul`,{className:`flex flex-col gap-0.5`,children:n(o)})]},`kept`)]:[],...d?[(0,O.jsxs)(`div`,{className:`flex flex-col gap-1`,children:[(0,O.jsx)(`span`,{className:`font-medium text-text`,children:`Not known`}),(0,O.jsx)(`ul`,{className:`flex flex-col gap-0.5`,children:(0,O.jsxs)(`li`,{children:[`CamundaManagementCluster `,e.name,(0,O.jsx)(`span`,{className:`text-muted`,children:`: not known`})]})})]},`unknown`)]:[],(0,O.jsxs)(`div`,{className:`flex flex-col gap-1`,children:[(0,O.jsx)(`span`,{className:`font-medium text-text`,children:`Clusters served`}),d||m===void 0?(0,O.jsx)(`span`,{children:i([`CamundaManagementCluster`])}):e.kept.length>0?(0,O.jsx)(`span`,{children:`This delete does not touch the plane or the clusters that it serves.`}):m.length===0?(0,O.jsx)(`span`,{children:e.ownKeycloak?`No cluster is attached now. ${A}`:`The plane serves no cluster now.`}):(0,O.jsxs)(O.Fragment,{children:[(0,O.jsxs)(`span`,{className:`text-warn`,children:[`These clusters stay and keep running. The plane removes its Console settings and its claim from each, and each rolls its pods once. A cluster with basic authentication also loses its web-modeler user.`,e.ownKeycloak&&` ${A}`]}),(0,O.jsx)(`ul`,{className:`flex flex-col gap-0.5`,children:m.map(e=>(0,O.jsx)(`li`,{className:`break-all`,children:D(e)},D(e)))})]})]},`served`),...d||e.contract===void 0?[]:[(0,O.jsxs)(`div`,{className:`flex flex-col gap-1`,children:[(0,O.jsx)(`span`,{className:`font-medium text-text`,children:`Contract`}),(0,O.jsxs)(`span`,{children:[`The ManagementAuthConfig `,e.contract,` goes.`,` `,e.readers===void 0?`Which CamundaOptimize reads it is not known: the page could not read CamundaOptimize.`:e.readers.length===0?`No CamundaOptimize reads it.`:`Each CamundaOptimize that reads it then reports InvalidReference: ${e.readers.map(D).join(`, `)}.`]})]},`contract`)],...e.groups.map(t=>(0,O.jsx)(_,{group:t,known:e.fatesKnown},t.id)),...e.choice.policy===`Delete`?[k]:[],`The Secrets that you referenced stay.`,...t?[`Pushes two commits: the deletion policy first, then the delete once GitOps applied it.`]:[]]}(e,t===`git`&&n),caution:function(e){let t=e.served??[],n=[...t.length>0?[`This plane still serves ${t.length===1?`1 cluster`:`${t.length} clusters`}. Sign-in to Console, Web Modeler, and Optimize stops for them.`]:[],...e.ownKeycloak?[A,...e.choice.policy===`Delete`?[j]:[]]:[]];return n.length>0?n.join(` `):void 0}(e),mode:t,policyStep:n,...d})}function D({namespace:e,name:t}){return`${e}/${t}`}var O,k,A,j;function M(){return(M=e((()=>{O=d(),v(),y(),r(),k=`Deleting a Database keeps its data on its server. Deleting a DatabaseServer erases the server and its data.`,A=`Each cluster that uses the Keycloak of this plane as its OIDC issuer loses sign-in: its users and API clients can no longer sign in or get tokens.`,j=`When a DatabaseServer of an option holds the Keycloak database, the delete erases the users and clients of the realm.`})))()}var N,P,F,I,L,R,z,B,V,H,U,W,G,K,q,J,Y,X,Z,Q,$;function re(){return(re=e((()=>{n(),h(),a(),E(),M(),t(),{expect:N,fn:P,userEvent:F,within:I}=__STORYBOOK_MODULE_TEST__,L=e=>e,R=`3b2d7f0e-5c4a-4e0b-9f61-2a7d8c9e1f20`,z={ownerReferences:[{controller:!0,uid:R}]},B=[{section:`management-database`,registration:`cloudnative-pg`},{section:`access`,registration:`gateway`}],V=e=>L({apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaManagementClusterClaim`,metadata:{namespace:`platform`,name:`plane-a`,resourceVersion:`7`,uid:R},spec:{environments:[`platform`],plugins:B,deletionPolicy:e},status:{resolvedPolicy:{deletionPolicy:`Delete`},managementCluster:{name:`plane-a`},requests:B.map(e=>({...e,name:`plane-a-${e.section}`}))}}),H=(e,t,n,d)=>L({metadata:{name:e},spec:{label:t,sections:n,deletionPolicies:d}}),U=(e={})=>({claim:V(),plane:L({metadata:{namespace:`platform`,name:`plane-a`,...z},spec:{},status:{managementAuthConfig:`plane-a`,clusters:[{namespace:`team-orders`,name:`orders`,attached:!0},{namespace:`team-payments`,name:`payments`,attached:!0}]}}),environments:[],sections:[L({metadata:{name:`management-database`},spec:{label:`Management database`,order:10,selection:`One`,appliesTo:[`CamundaManagementClusterClaim`]}}),L({metadata:{name:`access`},spec:{label:`Access`,order:20,selection:`One`,appliesTo:[`CamundaManagementClusterClaim`]}})],registrations:[H(`cloudnative-pg`,`CloudNativePG`,[`management-database`],[`Delete`,`Orphan`]),H(`gateway`,`Gateway`,[`access`],[`Delete`,`Orphan`])],requests:[L({metadata:{namespace:`platform`,name:`plane-a-management-database`,...z},status:{resources:[{kind:`DatabaseServer`,name:`plane-a-pg`,onOrphan:`Kept`},{kind:`Database`,name:`plane-a-identity`,onOrphan:`Kept`}]}}),L({metadata:{namespace:`platform`,name:`plane-a-access`,...z},status:{resources:[{kind:`HTTPRoute`,name:`plane-a`,onOrphan:`Deleted`}]}})],optimizes:[L({metadata:{namespace:`team-orders`,name:`orders`},spec:{managementAuthRef:`plane-a`}})],errors:[],...e}),W=p(U().claim,`Delete`,`Delete the management plane plane-a`).remove,G={title:`planes/DeletePlaneView`,component:ne,args:{model:C(U(),`Delete`),mode:`direct`,stage:{kind:`choose`},errors:[],remove:W,policyStep:!1,onPick:P(),preview:P(async()=>({objects:[],errors:[]})),apply:P(async()=>({ok:!0,mode:`direct`})),show:P(),onWritten:P(),onStopWaiting:P()}},K={name:`Delete preselected, name typed`,play:async({canvasElement:e})=>{let t=I(e);await F.type(await t.findByLabelText(`Type plane-a to confirm`),`plane-a`),await N(t.getByLabelText(`Type plane-a to confirm`)).toHaveValue(`plane-a`)}},q={name:`Keep off for an option that always deletes`,args:{model:C(U({registrations:[H(`cloudnative-pg`,`CloudNativePG`,[`management-database`],[`Delete`]),H(`gateway`,`Gateway`,[`access`],[`Delete`,`Orphan`])]}),`Delete`)}},J={name:`Keep chosen, two commits in Git mode`,args:{model:C(U({claim:V(`Orphan`)}),`Orphan`),mode:`git`,policyStep:!0}},Y={name:`Plane not read`,args:{model:C(U(),`Delete`,[`CamundaManagementCluster`]),errors:[{kind:`CamundaManagementCluster`,message:`connection lost`}]}},X={name:`Deleting`,args:{stage:{kind:`deleting`,gitWaiting:!1,progress:s(C(U(),`Delete`).targets,{CamundaManagementCluster:[{metadata:{name:`plane-a`,deletionTimestamp:`2026-11-16T10:00:00Z`}}],PluginRequest:[],CamundaManagementClusterClaim:[{metadata:{name:`plane-a`}}]})}}},Z={name:`Plane with its own Keycloak`,args:{model:C(U({plane:L({metadata:{namespace:`platform`,name:`plane-a`,...z},spec:{identityProvider:{keycloak:{}}},status:{managementAuthConfig:`plane-a`,clusters:[{namespace:`team-orders`,name:`orders`,attached:!0}]}})}),`Delete`)},play:async({canvasElement:e})=>{let t=I(e);await N(await t.findByText(/This plane still serves 1 cluster\./)).toBeVisible()}},Q={name:`Keep picked, and kubectl set the deletion policy`,args:{model:C(U({claim:V(`Delete`)}),`Orphan`),policyStep:!0,policyOwned:`Another tool set the deletion policy of the claim, so the delete cannot change it without the take-over. Take over the field below, or choose Delete the resources to delete with the policy that the claim has.`,preview:P(async(e,t)=>t?.length?{objects:[],errors:[]}:{objects:[],errors:[],ownership:[{ref:{apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaManagementClusterClaim`,namespace:`platform`,name:`plane-a`},changed:[{path:`spec.deletionPolicy`,steps:[{field:`spec`},{field:`deletionPolicy`}],managers:[{name:`kubectl-client-side-apply`,operation:`Update`,kind:`other`,known:!0}]}],cleared:[]}]})},play:async({canvasElement:e})=>{let t=I(e);await N(await t.findByRole(`group`,{name:`Fields that another tool set`})).toHaveTextContent(`spec.deletionPolicy: kubectl-client-side-apply set it.`),await F.type(t.getByLabelText(`Type plane-a to confirm`),`plane-a`);let n=t.getByRole(`button`,{name:`Delete the management plane`});await N(n).toBeDisabled(),await F.click(t.getByRole(`checkbox`,{name:`Take over these fields`})),await N(n).toBeEnabled()}},$=[`DeletePreselected`,`KeepOff`,`OrphanChosen`,`PlaneNotRead`,`Deleting`,`OwnKeycloak`,`PolicyOfAnotherTool`],K.parameters={...K.parameters,docs:{...K.parameters?.docs,source:{originalSource:`{
  name: "Delete preselected, name typed",
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.type(
      await canvas.findByLabelText("Type plane-a to confirm"),
      "plane-a",
    );
    await expect(canvas.getByLabelText("Type plane-a to confirm")).toHaveValue(
      "plane-a",
    );
  },
}`,...K.parameters?.docs?.source}}},q.parameters={...q.parameters,docs:{...q.parameters?.docs,source:{originalSource:`{
  name: "Keep off for an option that always deletes",
  args: {
    model: deletePlaneModel(
      data({
        registrations: [
          registration(
            "cloudnative-pg",
            "CloudNativePG",
            ["management-database"],
            ["Delete"],
          ),
          registration("gateway", "Gateway", ["access"], ["Delete", "Orphan"]),
        ],
      }),
      "Delete",
    ),
  },
}`,...q.parameters?.docs?.source}}},J.parameters={...J.parameters,docs:{...J.parameters?.docs,source:{originalSource:`{
  name: "Keep chosen, two commits in Git mode",
  args: {
    model: deletePlaneModel(data({ claim: claim("Orphan") }), "Orphan"),
    mode: "git",
    policyStep: true,
  },
}`,...J.parameters?.docs?.source}}},Y.parameters={...Y.parameters,docs:{...Y.parameters?.docs,source:{originalSource:`{
  name: "Plane not read",
  args: {
    model: deletePlaneModel(data(), "Delete", ["CamundaManagementCluster"]),
    errors: [{ kind: "CamundaManagementCluster", message: "connection lost" }],
  },
}`,...Y.parameters?.docs?.source}}},X.parameters={...X.parameters,docs:{...X.parameters?.docs,source:{originalSource:`{
  name: "Deleting",
  args: {
    stage: {
      kind: "deleting",
      gitWaiting: false,
      progress: deleteProgress(deletePlaneModel(data(), "Delete").targets, {
        CamundaManagementCluster: [
          {
            metadata: {
              name: "plane-a",
              deletionTimestamp: "2026-11-16T10:00:00Z",
            },
          },
        ],
        PluginRequest: [],
        CamundaManagementClusterClaim: [{ metadata: { name: "plane-a" } }],
      }),
    },
  },
}`,...X.parameters?.docs?.source}}},Z.parameters={...Z.parameters,docs:{...Z.parameters?.docs,source:{originalSource:`{
  name: "Plane with its own Keycloak",
  args: {
    model: deletePlaneModel(
      data({
        plane: object({
          metadata: { namespace: "platform", name: "plane-a", ...controlled },
          spec: { identityProvider: { keycloak: {} } },
          status: {
            managementAuthConfig: "plane-a",
            clusters: [
              { namespace: "team-orders", name: "orders", attached: true },
            ],
          },
        }),
      }),
      "Delete",
    ),
  },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(
      await canvas.findByText(/This plane still serves 1 cluster\\./),
    ).toBeVisible();
  },
}`,...Z.parameters?.docs?.source}}},Q.parameters={...Q.parameters,docs:{...Q.parameters?.docs,source:{originalSource:`{
  name: "Keep picked, and kubectl set the deletion policy",
  args: {
    model: deletePlaneModel(data({ claim: claim("Delete") }), "Orphan"),
    policyStep: true,
    policyOwned:
      "Another tool set the deletion policy of the claim, so the delete cannot change it without the take-over. Take over the field below, or choose Delete the resources to delete with the policy that the claim has.",
    // With the take-over, the dry run of the policy write has no conflict.
    preview: fn(async (_change: Change, taken?: readonly ObjectOwnership[]) => {
      if (taken?.length) return { objects: [], errors: [] };
      const ref = {
        apiVersion: "fleet.camunda.io/v1alpha1",
        kind: "CamundaManagementClusterClaim",
        namespace: "platform",
        name: "plane-a",
      };
      return {
        objects: [],
        errors: [],
        ownership: [
          {
            ref,
            changed: [
              {
                path: "spec.deletionPolicy",
                steps: [{ field: "spec" }, { field: "deletionPolicy" }],
                managers: [
                  {
                    name: "kubectl-client-side-apply",
                    operation: "Update",
                    kind: "other" as const,
                    known: true,
                  },
                ],
              },
            ],
            cleared: [],
          },
        ],
      };
    }),
  },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await expect(
      await canvas.findByRole("group", {
        name: "Fields that another tool set",
      }),
    ).toHaveTextContent(
      "spec.deletionPolicy: kubectl-client-side-apply set it.",
    );
    await userEvent.type(
      canvas.getByLabelText("Type plane-a to confirm"),
      "plane-a",
    );
    const confirm = canvas.getByRole("button", {
      name: "Delete the management plane",
    });
    await expect(confirm).toBeDisabled();
    await userEvent.click(
      canvas.getByRole("checkbox", { name: "Take over these fields" }),
    );
    await expect(confirm).toBeEnabled();
  },
}`,...Q.parameters?.docs?.source}}}})))()}re();export{K as DeletePreselected,X as Deleting,q as KeepOff,J as OrphanChosen,Z as OwnKeycloak,Y as PlaneNotRead,Q as PolicyOfAnotherTool,$ as __namedExportsOrder,G as default};