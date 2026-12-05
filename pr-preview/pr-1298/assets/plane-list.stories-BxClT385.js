import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";import{t as n}from"./hooks-MrQBl7oF.js";import{n as r,t as i}from"./data-table-DsGMFm22.js";import{n as a,t as o}from"./link-DOLMGIR2.js";import{r as s,t as c}from"./button-DqK94mOZ.js";import{i as l,r as u,t as d}from"./not-read-C3y41HUw.js";import{o as f,s as p}from"./status-B-qMFQRy.js";import{n as m,t as h}from"./status-chip-DJksXK3U.js";import{i as g,l as _}from"./unread-K7aHi6-q.js";import{n as v,t as y}from"./plane-BLe_2a-T.js";import{a as b,i as x,n as S,o as C,s as w}from"./planes-table-Hg53hiF2.js";import{n as T,t as E}from"./not-attached-chip-BJlIWu1N.js";import{t as D}from"./answered-BjwW-1-T.js";import{r as O,t as k}from"./fixtures-gH9Tu0N4.js";function A({planes:e,errors:t=[],stale:n=[]}){let r=_({errors:t,stale:n}).filter(e=>N.includes(e));return(0,j.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[(0,j.jsxs)(`div`,{className:`flex flex-wrap items-center justify-between gap-3`,children:[(0,j.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em]`,children:`Management planes`}),(0,j.jsx)(c,{asChild:!0,children:(0,j.jsx)(a,{href:`/fleet/planes/new`,children:`New management plane`})})]}),t.map(e=>(0,j.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`Could not read `,e.kind,`: `,e.message]},e.kind)),e.length>0&&(0,j.jsx)(d,{kinds:n.filter(e=>!t.some(t=>t.kind===e))}),(0,j.jsx)(i,{label:`Management planes`,emptyText:r.length>0?l(r):e.length>0?void 0:`No management plane yet.`,columns:[{key:`plane`,label:`Management plane`,sortable:!0},{key:`identity`,label:`Identity`},{key:`components`,label:`Components`},{key:`serves`,label:`Serves`},{key:`clusters`,label:`Clusters`,sortable:!0},{key:`optimize`,label:`Optimize`},{key:`contract`,label:`Contract`},{key:`status`,label:`Status`,sortable:!0},{key:`warnings`,label:`Warnings`}],filters:[{key:`mode`,label:`Identity`,options:M.map(e=>({value:e,label:e}))},{key:`status`,label:`Status`,options:P.map(e=>({value:e,label:e}))}],rows:e.map(e=>{let t=`${e.namespace}/${e.name}`,n=f(e.ready).label;return{id:e.id,label:e.name,href:`/fleet/planes/${t}`,search:[e.name,e.namespace,`environments`in e.serves?e.serves.environments.join(` `):e.serves.selector].join(` `),sort:{plane:t,clusters:e.attached,status:n},filters:{mode:e.mode??``,status:n},cells:{plane:(0,j.jsx)(b,{plane:e}),identity:e.mode??`—`,components:e.components.join(`, `),serves:(0,j.jsx)(C,{plane:e}),clusters:(0,j.jsx)(x,{plane:e}),optimize:v(e),contract:e.contract??`—`,status:(0,j.jsx)(h,{condition:e.ready,readyReason:!0}),warnings:(0,j.jsx)(E,{clusters:e.notAttached})}}})})]})}var j,M,N,P;function F(){return(F=e((()=>{j=t(),o(),r(),u(),p(),m(),s(),D(),n(),g(),w(),T(),y(),S(),M=[`Keycloak`,`External Keycloak`,`OIDC`],N=[`CamundaManagementCluster`,`CamundaManagementClusterClaim`],P=[`Ready`,`Not ready`,`Unknown`,`No status`],A.__docgenInfo={description:`PlaneList is the page of every management plane, with search, filters,
sort, and pages. Each of errors shows above the table, and the rows stay.
stale holds the kinds whose list is not current.`,methods:[],displayName:`PlaneList`,props:{planes:{required:!0,tsType:{name:`Array`,elements:[{name:`signature`,type:`object`,raw:`{
  id: string;
  namespace: string;
  name: string;
  managed: boolean;
  mode?: IdentityMode;
  components: string[];
  serves:
    { environments: string[] } | { selector: string; noClusterSelector?: true };
  servedEnvironments: string[];
  servesNoEnvironment?: boolean;
  attached: number;
  notAttached: NotAttached[];
  optimize: number;
  contract?: string;
  ready?: ConditionLike;
}`,signature:{properties:[{key:`id`,value:{name:`string`,required:!0}},{key:`namespace`,value:{name:`string`,required:!0}},{key:`name`,value:{name:`string`,required:!0}},{key:`managed`,value:{name:`boolean`,required:!0}},{key:`mode`,value:{name:`union`,raw:`"Keycloak" | "External Keycloak" | "OIDC"`,elements:[{name:`literal`,value:`"Keycloak"`},{name:`literal`,value:`"External Keycloak"`},{name:`literal`,value:`"OIDC"`}],required:!1}},{key:`components`,value:{name:`Array`,elements:[{name:`string`}],raw:`string[]`,required:!0}},{key:`serves`,value:{name:`union`,raw:`{ environments: string[] } | { selector: string; noClusterSelector?: true }`,elements:[{name:`signature`,type:`object`,raw:`{ environments: string[] }`,signature:{properties:[{key:`environments`,value:{name:`Array`,elements:[{name:`string`}],raw:`string[]`,required:!0}}]}},{name:`signature`,type:`object`,raw:`{ selector: string; noClusterSelector?: true }`,signature:{properties:[{key:`selector`,value:{name:`string`,required:!0}},{key:`noClusterSelector`,value:{name:`literal`,value:`true`,required:!1}}]}}],required:!0}},{key:`servedEnvironments`,value:{name:`Array`,elements:[{name:`string`}],raw:`string[]`,required:!0}},{key:`servesNoEnvironment`,value:{name:`boolean`,required:!1}},{key:`attached`,value:{name:`number`,required:!0}},{key:`notAttached`,value:{name:`Array`,elements:[{name:`signature`,type:`object`,raw:`{
  namespace: string;
  name: string;
  reason?: string;
  message?: string;
}`,signature:{properties:[{key:`namespace`,value:{name:`string`,required:!0}},{key:`name`,value:{name:`string`,required:!0}},{key:`reason`,value:{name:`string`,required:!1}},{key:`message`,value:{name:`string`,required:!1}}]}}],raw:`NotAttached[]`,required:!0}},{key:`optimize`,value:{name:`number`,required:!0}},{key:`contract`,value:{name:`string`,required:!1}},{key:`ready`,value:{name:`ConditionLike`,required:!1}}]}}],raw:`Plane[]`},description:``},errors:{required:!1,tsType:{name:`Array`,elements:[{name:`ReadError`}],raw:`ReadError[]`},description:``,defaultValue:{value:`[]`,computed:!1}},stale:{required:!1,tsType:{name:`unknown`},description:``,defaultValue:{value:`[]`,computed:!1}}}}})))()}var I,L,R,z;function B(){return(B=e((()=>{k(),F(),I={title:`planes/PlaneList`,component:A},L={name:`Mixed planes`,args:{planes:O}},R={name:`No planes`,args:{planes:[]}},z=[`MixedPlanes`,`NoPlanes`],L.parameters={...L.parameters,docs:{...L.parameters?.docs,source:{originalSource:`{
  name: "Mixed planes",
  args: {
    planes
  }
}`,...L.parameters?.docs?.source}}},R.parameters={...R.parameters,docs:{...R.parameters?.docs,source:{originalSource:`{
  name: "No planes",
  args: {
    planes: []
  }
}`,...R.parameters?.docs?.source}}}})))()}B();export{L as MixedPlanes,R as NoPlanes,z as __namedExportsOrder,I as default};