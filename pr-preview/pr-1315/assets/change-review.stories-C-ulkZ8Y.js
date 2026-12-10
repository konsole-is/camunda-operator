import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./jsx-runtime-CndCZlyt.js";import{n as i,t as a}from"./diff-BLIgMNCc.js";import{n as o,r as s,t as c}from"./toast-xSGaD2cb.js";import{n as l,t as u}from"./change-review-h84BxF5Q.js";function d(e){let{toast:t,show:n,dismiss:r}=s();return(0,f.jsxs)(`div`,{className:`flex flex-col gap-4`,children:[(0,f.jsx)(u,{...e,show:(t,r)=>{e.show(t,r),n(t,r)}}),t&&(0,f.jsx)(c,{result:t,onDismiss:r})]})}var f,p,m,h,g,_,v,y,b,x,S,C,w,T,E,D,O;function k(){return(k=e((()=>{n(),f=r(),a(),l(),o(),t(),{fn:p}=__STORYBOOK_MODULE_TEST__,m={"backup-storage":{allowed:[`rustfs`]}},h={apiVersion:`fleet.camunda.io/v1alpha1`,kind:`Environment`,metadata:{name:`staging`},spec:{displayName:`Staging`,deletionPolicy:`Delete`,sections:m}},g={...h,spec:{displayName:`Stage`,deletionPolicy:`Orphan`}},_={...g,spec:{...g.spec,sections:m}},v={objects:[{ref:{apiVersion:`fleet.camunda.io/v1alpha1`,kind:`Environment`,name:`staging`},before:h,after:_,diff:i(h,_)}],errors:[]},y={title:`fleet/ChangeReview`,component:u,args:{change:{intent:`Change the environment staging`,apply:[g],preconditions:{"Environment//staging":`12`}},mode:`direct`,diffLabel:`Changes to the environment`,effects:[`Changes apply to new claims only.`],confirm:{label:`Save`},savedMessage:`The environment staging is saved.`,preview:p(async()=>v),apply:p(async()=>({ok:!0,mode:`direct`})),show:p()},render:e=>(0,f.jsx)(d,{...e},JSON.stringify([e.change,e.mode]))},b={apiVersion:`fleet.camunda.io/v1alpha1`,kind:`Environment`,name:`staging`},x={name:`Kept field`,args:{preview:p(async()=>({...v,ownership:[{ref:b,changed:[],cleared:[{path:`spec.sections`,steps:[{field:`spec`},{field:`sections`}],managers:[{name:`kubectl-client-side-apply`,operation:`Update`,kind:`other`,known:!0}]}]}]}))}},S={name:`Git`,args:{mode:`git`}},C=[{ref:b,changed:[{path:`spec.displayName`,steps:[{field:`spec`},{field:`displayName`}],managers:[{name:`kubectl-client-side-apply`,operation:`Update`,kind:`other`,known:!0}]}],cleared:[]}],w={...h,spec:{...h.spec,displayName:`Stage`}},T={ref:b,before:h,after:w,diff:i(h,w)},E={name:`A field that kubectl set`,args:{change:{intent:`Change the environment staging`,apply:[w],preconditions:{"Environment//staging":`12`}},preview:p(async e=>e.takeOver?{objects:[T],errors:[],ownership:C}:{objects:[],errors:[{code:`Conflict`,message:`conflict with "kubectl-client-side-apply"`,path:`spec.displayName`,manager:`kubectl-client-side-apply`,ref:b}],ownership:C,blocked:[T]})}},D={name:`A field that kubectl set, in Git mode`,args:{mode:`git`,change:{intent:`Change the environment staging`,apply:[g],preconditions:{"Environment//staging":`12`}}}},O=[`KeptField`,`Git`,`KubectlField`,`KubectlFieldGit`],x.parameters={...x.parameters,docs:{...x.parameters?.docs,source:{originalSource:`{
  name: "Kept field",
  args: {
    preview: fn(async (): Promise<Preview> => ({
      ...keptPreview,
      ownership: [
        {
          ref,
          changed: [],
          cleared: [
            {
              path: "spec.sections",
              steps: [{ field: "spec" }, { field: "sections" }],
              managers: [
                {
                  name: "kubectl-client-side-apply",
                  operation: "Update",
                  kind: "other",
                  known: true,
                },
              ],
            },
          ],
        },
      ],
    })),
  },
}`,...x.parameters?.docs?.source}}},S.parameters={...S.parameters,docs:{...S.parameters?.docs,source:{originalSource:`{ name: "Git", args: { mode: "git" } }`,...S.parameters?.docs?.source}}},E.parameters={...E.parameters,docs:{...E.parameters?.docs,source:{originalSource:`{
  name: "A field that kubectl set",
  args: {
    change: {
      intent: "Change the environment staging",
      apply: [takenOver],
      preconditions: { "Environment//staging": "12" },
    },
    preview: fn(async (change: Change): Promise<Preview> =>
      change.takeOver
        ? { objects: [takenOverObject], errors: [], ownership }
        : {
            objects: [],
            errors: [
              {
                code: "Conflict" as const,
                message: 'conflict with "kubectl-client-side-apply"',
                path: "spec.displayName",
                manager: "kubectl-client-side-apply",
                ref,
              },
            ],
            ownership,
            blocked: [takenOverObject],
          },
    ),
  },
}`,...E.parameters?.docs?.source}}},D.parameters={...D.parameters,docs:{...D.parameters?.docs,source:{originalSource:`{
  name: "A field that kubectl set, in Git mode",
  args: {
    mode: "git",
    change: {
      intent: "Change the environment staging",
      apply: [after],
      preconditions: { "Environment//staging": "12" },
    },
  },
}`,...D.parameters?.docs?.source}}}})))()}k();export{S as Git,x as KeptField,E as KubectlField,D as KubectlFieldGit,O as __namedExportsOrder,y as default};