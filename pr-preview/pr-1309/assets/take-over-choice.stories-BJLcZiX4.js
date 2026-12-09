import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./react-DZrhAQ_7.js";import{t as i}from"./jsx-runtime-CndCZlyt.js";import{n as a,t as o}from"./take-over-choice-CEfsULGx.js";function s(e){let[t,n]=(0,l.useState)(e.chosen);return(0,c.jsx)(`div`,{className:`max-w-2xl`,children:(0,c.jsx)(o,{...e,chosen:t,onChoose:t=>{e.onChoose(t),n(t)}})})}var c,l,u,d,f,p,m,h,g,_,v,y,b,x,S,C,w,T,E,D,O,k;function A(){return(A=e((()=>{n(),c=i(),l=r(),a(),t(),{fn:u}=__STORYBOOK_MODULE_TEST__,d={apiVersion:`fleet.camunda.io/v1alpha1`,kind:`Environment`,name:`staging`},f=e=>({apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaClusterClaim`,namespace:`team-a`,name:e}),p={name:`kubectl-client-side-apply`,operation:`Update`,kind:`other`,known:!0},m={name:`argocd-controller`,operation:`Apply`,kind:`gitops`,known:!0},h={name:`CamundaClusterClaim/cluster/0b5c7a2e-1f0e-4f43-9d0a-6a0c2f1e9b11`,operation:`Apply`,kind:`operator`,known:!0},g={...h,name:`camunda-operator/cloudnativepgserver-recovery`},_={...h,name:`camunda-operator/pointintimerestore-recovery`},v=(e,...t)=>({path:e,steps:e.split(`.`).map(e=>({field:e})),managers:t}),y={title:`fleet/TakeOverChoice`,component:o,args:{ownership:[{ref:d,changed:[v(`spec.displayName`,p)],cleared:[]}],chosen:!1,onChoose:u()},render:e=>(0,c.jsx)(s,{...e},JSON.stringify(e))},b={name:`Changed field`},x={name:`Cleared fields`,args:{ownership:[{ref:d,changed:[],cleared:[v(`spec.color`,p),v(`spec.sections.backup-storage.required`,p)]}]}},S={name:`GitOps tool`,args:{ownership:[{ref:d,changed:[v(`spec.displayName`,m)],cleared:[v(`spec.color`,m)]}]}},C={name:`Operator field`,args:{ownership:[{ref:f(`orders`),changed:[v(`spec.releaseRef`,h)],cleared:[]}]}},w={name:`Cleared fields of the operator`,args:{ownership:[{ref:{apiVersion:`fleet.camunda.io/v1alpha1`,kind:`DatabaseServerConfig`,name:`main`},changed:[],cleared:[v(`spec.pitr.lastRecovery`,g),v(`spec.recovery`,_)]}]}},T={name:`A batch of two claims`,args:{ownership:[{ref:f(`orders`),changed:[v(`spec.releaseRef`,p)],cleared:[]},{ref:f(`billing`),changed:[v(`spec.releaseRef`,{name:`my-script`,operation:`Apply`,kind:`other`,known:!1})],cleared:[]}]}},E={name:`Several managers on one field`,args:{ownership:[{ref:d,changed:[v(`spec.displayName`,p,{name:`kubectl-edit`,operation:`Update`,kind:`other`,known:!0})],cleared:[]}]}},D={name:`A path that names two fields`,args:{ownership:[{ref:d,changed:[v(`spec.a.b`,p)],cleared:[{...v(`spec.a.b`,p),steps:[{field:`spec`},{field:`a.b`}]}]}]}},O={name:`Cleared fields after the choice`,args:{ownership:[{ref:f(`orders`),changed:[],cleared:[v(`spec.attachments.backupSchedule.retained.completed`,p),v(`spec.platformConfigRef`,p)]}],chosen:!0,taken:{objects:[{ref:f(`orders`),after:{apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaClusterClaim`,metadata:{name:`orders`,namespace:`team-a`},spec:{attachments:{backupSchedule:{retained:{completed:7}}}}},diff:[]}],errors:[]}}},k=[`Changed`,`Cleared`,`GitOps`,`Operator`,`OperatorCleared`,`Batch`,`SeveralManagers`,`AmbiguousPath`,`ClearedTaken`],b.parameters={...b.parameters,docs:{...b.parameters?.docs,source:{originalSource:`{ name: "Changed field" }`,...b.parameters?.docs?.source}}},x.parameters={...x.parameters,docs:{...x.parameters?.docs,source:{originalSource:`{
  name: "Cleared fields",
  args: {
    ownership: [
      {
        ref: environment,
        changed: [],
        cleared: [
          field("spec.color", kubectl),
          field("spec.sections.backup-storage.required", kubectl),
        ],
      },
    ],
  },
}`,...x.parameters?.docs?.source}}},S.parameters={...S.parameters,docs:{...S.parameters?.docs,source:{originalSource:`{
  name: "GitOps tool",
  args: {
    ownership: [
      {
        ref: environment,
        changed: [field("spec.displayName", argo)],
        cleared: [field("spec.color", argo)],
      },
    ],
  },
}`,...S.parameters?.docs?.source}}},C.parameters={...C.parameters,docs:{...C.parameters?.docs,source:{originalSource:`{
  name: "Operator field",
  args: {
    ownership: [
      {
        ref: claim("orders"),
        changed: [field("spec.releaseRef", controller)],
        cleared: [],
      },
    ],
  },
}`,...C.parameters?.docs?.source}}},w.parameters={...w.parameters,docs:{...w.parameters?.docs,source:{originalSource:`{
  name: "Cleared fields of the operator",
  args: {
    ownership: [
      {
        ref: {
          apiVersion: "fleet.camunda.io/v1alpha1",
          kind: "DatabaseServerConfig",
          name: "main",
        },
        changed: [],
        cleared: [
          field("spec.pitr.lastRecovery", server),
          field("spec.recovery", restore),
        ],
      },
    ],
  },
}`,...w.parameters?.docs?.source}}},T.parameters={...T.parameters,docs:{...T.parameters?.docs,source:{originalSource:`{
  name: "A batch of two claims",
  args: {
    ownership: [
      {
        ref: claim("orders"),
        changed: [field("spec.releaseRef", kubectl)],
        cleared: [],
      },
      {
        ref: claim("billing"),
        changed: [
          field("spec.releaseRef", {
            name: "my-script",
            operation: "Apply",
            kind: "other",
            known: false,
          }),
        ],
        cleared: [],
      },
    ],
  },
}`,...T.parameters?.docs?.source}}},E.parameters={...E.parameters,docs:{...E.parameters?.docs,source:{originalSource:`{
  name: "Several managers on one field",
  args: {
    ownership: [
      {
        ref: environment,
        changed: [
          field("spec.displayName", kubectl, {
            name: "kubectl-edit",
            operation: "Update",
            kind: "other",
            known: true,
          }),
        ],
        cleared: [],
      },
    ],
  },
}`,...E.parameters?.docs?.source}}},D.parameters={...D.parameters,docs:{...D.parameters?.docs,source:{originalSource:`{
  name: "A path that names two fields",
  args: {
    ownership: [
      {
        ref: environment,
        changed: [field("spec.a.b", kubectl)],
        cleared: [
          {
            ...field("spec.a.b", kubectl),
            steps: [{ field: "spec" }, { field: "a.b" }],
          },
        ],
      },
    ],
  },
}`,...D.parameters?.docs?.source}}},O.parameters={...O.parameters,docs:{...O.parameters?.docs,source:{originalSource:`{
  name: "Cleared fields after the choice",
  args: {
    ownership: [
      {
        ref: claim("orders"),
        changed: [],
        cleared: [
          field("spec.attachments.backupSchedule.retained.completed", kubectl),
          field("spec.platformConfigRef", kubectl),
        ],
      },
    ],
    chosen: true,
    taken: {
      objects: [
        {
          ref: claim("orders"),
          after: {
            apiVersion: "fleet.camunda.io/v1alpha1",
            kind: "CamundaClusterClaim",
            metadata: { name: "orders", namespace: "team-a" },
            spec: {
              attachments: { backupSchedule: { retained: { completed: 7 } } },
            },
          },
          diff: [],
        },
      ],
      errors: [],
    },
  },
}`,...O.parameters?.docs?.source}}}})))()}A();export{D as AmbiguousPath,T as Batch,b as Changed,x as Cleared,O as ClearedTaken,S as GitOps,C as Operator,w as OperatorCleared,E as SeveralManagers,k as __namedExportsOrder,y as default};