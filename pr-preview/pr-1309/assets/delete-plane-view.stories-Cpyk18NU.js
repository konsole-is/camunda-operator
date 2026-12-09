import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./jsx-runtime-CndCZlyt.js";import{c as i,x as a}from"./labels-B2zybmgY.js";import{n as o}from"./json-Ch039IR8.js";import{m as s,o as c,t as l,u}from"./policy-BE1eVqb-.js";import{i as d,r as f}from"./not-read-S-1StbkR.js";import{a as p,i as ee,r as m}from"./deletion-CXbmxOXP.js";import{a as h,c as g,i as _,n as v,r as te,s as ne}from"./delete-cluster-view-9veNooH7.js";function re(e,t){return t===void 0?[]:e.filter(e=>e.spec?.managementAuthRef===t).sort((e,t)=>o(e.metadata?.namespace??``,t.metadata?.namespace??``)||o(e.metadata?.name??``,t.metadata?.name??``))}function y(){return(y=e((()=>{l()})))()}function ie(e){let{plane:t,namespaces:n,environments:r,environmentsUnread:i}=e,a=t?.status?.clusters;return Array.isArray(a)?a.flatMap(e=>{if(typeof e!=`object`||!e)return[];let t=e,a=b(t.namespace),o=b(t.name);if(a===void 0||o===void 0)return[];let s=b(t.reason),l=b(t.message),u=n.find(e=>e.metadata?.name===a),d=i||!u?void 0:c(u,r);return[{namespace:a,name:o,...d!==void 0&&{environment:d},...i&&{environmentUnknown:!0},attached:t.attached===!0,...s!==void 0&&{reason:s},...l!==void 0&&{message:l},href:`/fleet/clusters/${encodeURIComponent(a)}/${encodeURIComponent(o)}`}]}):[]}function b(e){return typeof e==`string`&&e!==``?e:void 0}function x(){return(x=e((()=>{l()})))()}function ae(e,t,n){let{claim:r}=e,a=e.namespace?.metadata?.labels?.[i],o=a===void 0?void 0:e.environments.find(e=>e.metadata?.name===a);return u({claim:{...r,spec:{...r.spec,plugins:r.spec?.plugins}},environment:o,sections:e.sections,registrations:e.registrations,registrationsRead:!t.includes(`PluginRegistration`),livePass:s(r,e.requests,n),kind:`CamundaManagementClusterClaim`})}function S(e,t,n=[],r=!1){let{claim:i}=e,a=i.metadata?.name??``,o=i.metadata?.namespace??``,s=ae(e,n,r),c=i.metadata?.uid,l=e=>c!==void 0&&(e.metadata?.ownerReferences??[]).some(e=>e.controller===!0&&e.uid===c),u=e.requests.filter(l),d=ee({claim:i,sections:e.sections,registrations:e.registrations,requests:u,policy:t}),f=n.includes(`CamundaManagementCluster`),p=e.plane?l(e.plane):i.status?.managementCluster?.name===a,m=p?e.plane:void 0,h=f?void 0:m?.status?.managementAuthConfig||void 0,g=(e,t)=>({kind:e,name:t,label:`${e} ${t}`}),_=[...p?[g(`CamundaManagementCluster`,a)]:[],...u.map(e=>{let t=e.metadata?.name??``,n=i.status?.requests?.find(e=>e.name===t)?.section??e.spec?.section,r=d.find(e=>e.section===n)?.label;return{...g(`PluginRequest`,t),...r&&{label:`${r} request ${t}`}}}),g(`CamundaManagementClusterClaim`,a)],v=!n.includes(`CamundaOptimize`);return{name:a,namespace:o,choice:{...s,policy:t},keepRefused:s.policy===`Orphan`&&s.alwaysDeleted.length>0,targets:_,kept:e.plane&&!p?[{...g(`CamundaManagementCluster`,a),note:w}]:[],groups:d,...!f&&{served:m?ie({plane:m,namespaces:[],environments:[]}).filter(e=>e.attached).map(({namespace:e,name:t})=>({namespace:e,name:t})):[]},...h&&{contract:h},...h&&v&&{readers:re(e.optimizes,h).map(e=>({namespace:e.metadata?.namespace??``,name:e.metadata?.name??``}))},ownKeycloak:m?.spec?.identityProvider?.keycloak!=null,unread:[...n],fatesKnown:!n.some(e=>C.includes(e))}}var C,w;function T(){return(T=e((()=>{p(),a(),l(),y(),x(),C=[`PluginRequest`,`PluginRegistration`,`PluginSection`],w=`Kept: the claim did not make it`})))()}function oe({model:e,mode:t,policyStep:n,...r}){let{name:i,namespace:a}=e;return(0,D.jsx)(_,{subject:`management plane`,name:i,back:{href:`/fleet/planes/${encodeURIComponent(a)}/${encodeURIComponent(i)}`,label:`Back to the management plane`},done:{href:`/fleet/planes`,label:`All management planes`},deletedText:e.kept.length>0?`The claim ${i} is deleted. The management plane ${i} stays: the claim did not make it.`:`The management plane ${i} is deleted.`,choice:e.choice,keepRefusedOnDelete:e.keepRefused,unread:e.unread,effects:ce(e,t===`git`&&n),caution:se(e),mode:t,policyStep:n,...r})}function se(e){let t=e.served??[],n=[...t.length>0?[`This plane still serves ${t.length===1?`1 cluster`:`${t.length} clusters`}. Sign-in to Console, Web Modeler, and Optimize stops for them.`]:[],...e.ownKeycloak?[k,...e.choice.policy===`Delete`?[A]:[]]:[]];return n.length>0?n.join(` `):void 0}function E({namespace:e,name:t}){return`${e}/${t}`}function ce(e,t){let n=e=>e.map(e=>(0,D.jsxs)(`li`,{children:[e.label,e.note&&(0,D.jsxs)(`span`,{className:`text-muted`,children:[`: `,e.note]})]},`${e.kind}/${e.name}`)),r=e.unread.includes(`CamundaManagementCluster`),i=e=>!r||e.kind!==`CamundaManagementCluster`,a=e.targets.filter(e=>e.kind!==`PluginRequest`&&i(e)),o=e.kept.filter(i),s=e.served;return[(0,D.jsxs)(`div`,{className:`flex flex-col gap-1`,children:[(0,D.jsx)(`span`,{className:`font-medium text-text`,children:`Always deleted`}),(0,D.jsxs)(`ul`,{className:`flex flex-col gap-0.5`,children:[n(a),a.some(e=>e.kind===`CamundaManagementCluster`)&&(0,D.jsx)(`li`,{className:`text-muted`,children:`The plane takes its workloads, Services, and generated Secrets with it.`})]})]},`always`),...o.length>0?[(0,D.jsxs)(`div`,{className:`flex flex-col gap-1`,children:[(0,D.jsx)(`span`,{className:`font-medium text-text`,children:`Kept`}),(0,D.jsx)(`ul`,{className:`flex flex-col gap-0.5`,children:n(o)})]},`kept`)]:[],...r?[(0,D.jsxs)(`div`,{className:`flex flex-col gap-1`,children:[(0,D.jsx)(`span`,{className:`font-medium text-text`,children:`Not known`}),(0,D.jsx)(`ul`,{className:`flex flex-col gap-0.5`,children:(0,D.jsxs)(`li`,{children:[`CamundaManagementCluster `,e.name,(0,D.jsx)(`span`,{className:`text-muted`,children:`: not known`})]})})]},`unknown`)]:[],(0,D.jsxs)(`div`,{className:`flex flex-col gap-1`,children:[(0,D.jsx)(`span`,{className:`font-medium text-text`,children:`Clusters served`}),r||s===void 0?(0,D.jsx)(`span`,{children:d([`CamundaManagementCluster`])}):e.kept.length>0?(0,D.jsx)(`span`,{children:`This delete does not touch the plane or the clusters that it serves.`}):s.length===0?(0,D.jsx)(`span`,{children:e.ownKeycloak?`No cluster is attached now. ${k}`:`The plane serves no cluster now.`}):(0,D.jsxs)(D.Fragment,{children:[(0,D.jsxs)(`span`,{className:`text-warn`,children:[`These clusters stay and keep running. The plane removes its Console settings and its claim from each, and each rolls its pods once. A cluster with basic authentication also loses its web-modeler user.`,e.ownKeycloak&&` ${k}`]}),(0,D.jsx)(`ul`,{className:`flex flex-col gap-0.5`,children:s.map(e=>(0,D.jsx)(`li`,{className:`break-all`,children:E(e)},E(e)))})]})]},`served`),...r||e.contract===void 0?[]:[(0,D.jsxs)(`div`,{className:`flex flex-col gap-1`,children:[(0,D.jsx)(`span`,{className:`font-medium text-text`,children:`Contract`}),(0,D.jsxs)(`span`,{children:[`The ManagementAuthConfig `,e.contract,` goes.`,` `,e.readers===void 0?`Which CamundaOptimize reads it is not known: the page could not read CamundaOptimize.`:e.readers.length===0?`No CamundaOptimize reads it.`:`Each CamundaOptimize that reads it then reports InvalidReference: ${e.readers.map(E).join(`, `)}.`]})]},`contract`)],...e.groups.map(t=>(0,D.jsx)(v,{group:t,known:e.fatesKnown},t.id)),...e.choice.policy===`Delete`?[O]:[],`The Secrets that you referenced stay.`,...t?[`Pushes two commits: the deletion policy first, then the delete once GitOps applied it.`]:[]]}var D,O,k,A;function j(){return(j=e((()=>{D=r(),te(),h(),f(),O=`Deleting a Database keeps its data on its server. Deleting a DatabaseServer erases the server and its data.`,k=`Each cluster that uses the Keycloak of this plane as its OIDC issuer loses sign-in: its users and API clients can no longer sign in or get tokens.`,A=`When a DatabaseServer of an option holds the Keycloak database, the delete erases the users and clients of the realm.`})))()}var M,N,P,F,I,L,R,z,B,V,H,U,W,G,K,q,J,Y,X,Z,Q;function $(){return($=e((()=>{n(),g(),p(),T(),j(),t(),{expect:M,fn:N,userEvent:P,within:F}=__STORYBOOK_MODULE_TEST__,I=e=>e,L=`3b2d7f0e-5c4a-4e0b-9f61-2a7d8c9e1f20`,R={ownerReferences:[{controller:!0,uid:L}]},z=[{section:`management-database`,registration:`cloudnative-pg`},{section:`access`,registration:`gateway`}],B=e=>I({apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaManagementClusterClaim`,metadata:{namespace:`platform`,name:`plane-a`,resourceVersion:`7`,uid:L},spec:{environments:[`platform`],plugins:z,deletionPolicy:e},status:{resolvedPolicy:{deletionPolicy:`Delete`},managementCluster:{name:`plane-a`},requests:z.map(e=>({...e,name:`plane-a-${e.section}`}))}}),V=(e,t,n,r)=>I({metadata:{name:e},spec:{label:t,sections:n,deletionPolicies:r}}),H=(e={})=>({claim:B(),plane:I({metadata:{namespace:`platform`,name:`plane-a`,...R},spec:{},status:{managementAuthConfig:`plane-a`,clusters:[{namespace:`team-orders`,name:`orders`,attached:!0},{namespace:`team-payments`,name:`payments`,attached:!0}]}}),environments:[],sections:[I({metadata:{name:`management-database`},spec:{label:`Management database`,order:10,selection:`One`,appliesTo:[`CamundaManagementClusterClaim`]}}),I({metadata:{name:`access`},spec:{label:`Access`,order:20,selection:`One`,appliesTo:[`CamundaManagementClusterClaim`]}})],registrations:[V(`cloudnative-pg`,`CloudNativePG`,[`management-database`],[`Delete`,`Orphan`]),V(`gateway`,`Gateway`,[`access`],[`Delete`,`Orphan`])],requests:[I({metadata:{namespace:`platform`,name:`plane-a-management-database`,...R},status:{resources:[{kind:`DatabaseServer`,name:`plane-a-pg`,onOrphan:`Kept`},{kind:`Database`,name:`plane-a-identity`,onOrphan:`Kept`}]}}),I({metadata:{namespace:`platform`,name:`plane-a-access`,...R},status:{resources:[{kind:`HTTPRoute`,name:`plane-a`,onOrphan:`Deleted`}]}})],optimizes:[I({metadata:{namespace:`team-orders`,name:`orders`},spec:{managementAuthRef:`plane-a`}})],errors:[],...e}),U=m(H().claim,`Delete`,`Delete the management plane plane-a`).remove,W={title:`planes/DeletePlaneView`,component:oe,args:{model:S(H(),`Delete`),mode:`direct`,stage:{kind:`choose`},errors:[],remove:U,policyStep:!1,onPick:N(),preview:N(async()=>({objects:[],errors:[]})),apply:N(async()=>({ok:!0,mode:`direct`})),show:N(),onWritten:N(),onStopWaiting:N()}},G={name:`Delete preselected, name typed`,play:async({canvasElement:e})=>{let t=F(e);await P.type(await t.findByLabelText(`Type plane-a to confirm`),`plane-a`),await M(t.getByLabelText(`Type plane-a to confirm`)).toHaveValue(`plane-a`)}},K={name:`Keep off for an option that always deletes`,args:{model:S(H({registrations:[V(`cloudnative-pg`,`CloudNativePG`,[`management-database`],[`Delete`]),V(`gateway`,`Gateway`,[`access`],[`Delete`,`Orphan`])]}),`Delete`)}},q={name:`Keep chosen, two commits in Git mode`,args:{model:S(H({claim:B(`Orphan`)}),`Orphan`),mode:`git`,policyStep:!0}},J={name:`Plane not read`,args:{model:S(H(),`Delete`,[`CamundaManagementCluster`]),errors:[{kind:`CamundaManagementCluster`,message:`connection lost`}]}},Y={name:`Deleting`,args:{stage:{kind:`deleting`,gitWaiting:!1,progress:ne(S(H(),`Delete`).targets,{CamundaManagementCluster:[{metadata:{name:`plane-a`,deletionTimestamp:`2026-11-16T10:00:00Z`}}],PluginRequest:[],CamundaManagementClusterClaim:[{metadata:{name:`plane-a`}}]})}}},X={name:`Plane with its own Keycloak`,args:{model:S(H({plane:I({metadata:{namespace:`platform`,name:`plane-a`,...R},spec:{identityProvider:{keycloak:{}}},status:{managementAuthConfig:`plane-a`,clusters:[{namespace:`team-orders`,name:`orders`,attached:!0}]}})}),`Delete`)},play:async({canvasElement:e})=>{let t=F(e);await M(await t.findByText(/This plane still serves 1 cluster\./)).toBeVisible()}},Z={name:`Keep picked, and kubectl set the deletion policy`,args:{model:S(H({claim:B(`Delete`)}),`Orphan`),policyStep:!0,policyOwned:`Another tool set the deletion policy of the claim, so the delete cannot change it without the take-over. Take over the field below, or choose Delete the resources to delete with the policy that the claim has.`,preview:N(async(e,t)=>t?.length?{objects:[],errors:[]}:{objects:[],errors:[],ownership:[{ref:{apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaManagementClusterClaim`,namespace:`platform`,name:`plane-a`},changed:[{path:`spec.deletionPolicy`,steps:[{field:`spec`},{field:`deletionPolicy`}],managers:[{name:`kubectl-client-side-apply`,operation:`Update`,kind:`other`,known:!0}]}],cleared:[]}]})},play:async({canvasElement:e})=>{let t=F(e);await M(await t.findByRole(`group`,{name:`Fields that another tool set`})).toHaveTextContent(`spec.deletionPolicy: kubectl-client-side-apply set it.`),await P.type(t.getByLabelText(`Type plane-a to confirm`),`plane-a`);let n=t.getByRole(`button`,{name:`Delete the management plane`});await M(n).toBeDisabled(),await P.click(t.getByRole(`checkbox`,{name:`Take over these fields`})),await M(n).toBeEnabled()}},Q=[`DeletePreselected`,`KeepOff`,`OrphanChosen`,`PlaneNotRead`,`Deleting`,`OwnKeycloak`,`PolicyOfAnotherTool`],G.parameters={...G.parameters,docs:{...G.parameters?.docs,source:{originalSource:`{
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
}`,...G.parameters?.docs?.source}}},K.parameters={...K.parameters,docs:{...K.parameters?.docs,source:{originalSource:`{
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
}`,...K.parameters?.docs?.source}}},q.parameters={...q.parameters,docs:{...q.parameters?.docs,source:{originalSource:`{
  name: "Keep chosen, two commits in Git mode",
  args: {
    model: deletePlaneModel(data({ claim: claim("Orphan") }), "Orphan"),
    mode: "git",
    policyStep: true,
  },
}`,...q.parameters?.docs?.source}}},J.parameters={...J.parameters,docs:{...J.parameters?.docs,source:{originalSource:`{
  name: "Plane not read",
  args: {
    model: deletePlaneModel(data(), "Delete", ["CamundaManagementCluster"]),
    errors: [{ kind: "CamundaManagementCluster", message: "connection lost" }],
  },
}`,...J.parameters?.docs?.source}}},Y.parameters={...Y.parameters,docs:{...Y.parameters?.docs,source:{originalSource:`{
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
}`,...Y.parameters?.docs?.source}}},X.parameters={...X.parameters,docs:{...X.parameters?.docs,source:{originalSource:`{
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
}`,...X.parameters?.docs?.source}}},Z.parameters={...Z.parameters,docs:{...Z.parameters?.docs,source:{originalSource:`{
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
}`,...Z.parameters?.docs?.source}}}})))()}$();export{G as DeletePreselected,Y as Deleting,K as KeepOff,q as OrphanChosen,X as OwnKeycloak,J as PlaneNotRead,Z as PolicyOfAnotherTool,Q as __namedExportsOrder,W as default};