import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./react-DZrhAQ_7.js";import{t as n}from"./jsx-runtime-CndCZlyt.js";import{t as r}from"./hooks-MrQBl7oF.js";import{x as i}from"./labels-B2zybmgY.js";import{a,i as o,n as s,r as c,t as l}from"./tabs-CrYMlcgo.js";import{n as u,r as d,t as f}from"./not-read-C3y41HUw.js";import"./events-C2nhwmNt.js";import{i as p,l as m}from"./unread-K7aHi6-q.js";import{n as h}from"./tabs-CxIoKCAa.js";import{n as g,r as _}from"./grants-tab-RJ1jbj-_.js";import{t as v}from"./use-clock-DsKrgeKH.js";import{t as y}from"./answered-BjwW-1-T.js";import{n as b,t as x}from"./about-tab-BfC8A9h7.js";import{i as S,n as C}from"./fixtures-DRdan-wN.js";import{i as w,n as T,r as E,t as D}from"./contract-tab-aYjz1maj.js";import{n as O,t as k}from"./health-tab-DpX7LQbI.js";import{i as A,n as j,r as M,t as N}from"./parameters-tab-DH75f7ke.js";import{t as P}from"./sources-BHh05vzN.js";import{i as F,n as I,r as L,t as R}from"./used-by-tab-BE5pE3HW.js";function z(){return(z=e((()=>{y(),r(),p(),i(),P()})))()}function B(e){return h(V,e,`about`)}var V;function H(){return(H=e((()=>{V=[{value:`about`,label:`About`},{value:`contract`,label:`Contract`},{value:`parameters`,label:`Parameters`},{value:`grants`,label:`Grants`},{value:`health`,label:`Health`},{value:`used-by`,label:`Used by`}]})))()}function U({data:e,errors:t,stale:n,tab:r,now:i}){let[a,d]=(0,G.useState)(r),p=e=>{let t=B(e);d(t),window.history.replaceState(null,``,`?tab=${t}`)},h=m({errors:t,stale:n}),{sources:_}=e,v=h.includes(`PluginRegistration`),y=_.registrations.find(t=>t.metadata.name===e.name),[b,S]=(0,G.useState)(!1);!v&&b!==!y&&S(!y);let C=y??(v&&!b?e.registration:void 0),w=!C&&v&&!b,T=v&&(0,W.jsx)(`div`,{className:`mb-4`,children:(0,W.jsx)(u,{noun:`registration`})});return(0,W.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[(0,W.jsxs)(`header`,{className:`flex min-w-0 flex-col gap-1`,children:[(0,W.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em] break-words`,children:C?.spec.label??e.name}),(0,W.jsx)(`p`,{className:`font-mono text-sm break-all text-muted`,children:e.name})]}),t.map(e=>(0,W.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`Could not read `,e.kind,`: `,e.message]},e.kind)),h.length>0&&!w&&(0,W.jsx)(`p`,{className:`text-sm text-muted`,children:`Not read: ${h.join(`, `)}. What needs them shows as not known${v&&C?`, and the registration as the page last read it`:``}.`}),C?(0,W.jsxs)(l,{value:a,onValueChange:p,children:[(0,W.jsx)(c,{className:`h-auto max-w-full flex-wrap`,children:V.map(e=>(0,W.jsx)(o,{value:e.value,children:e.label},e.value))}),(0,W.jsxs)(s,{value:`about`,children:[T,(0,W.jsx)(x,{registration:C,registrations:_.registrations,unread:h})]}),(0,W.jsxs)(s,{value:`contract`,children:[T,(0,W.jsx)(D,{contract:E(C,_.sections,h)})]}),(0,W.jsxs)(s,{value:`parameters`,children:[T,(0,W.jsx)(N,{rows:A(C,_.environments,h),unread:h})]}),(0,W.jsxs)(s,{value:`grants`,children:[T,(0,W.jsx)(g,{registration:C,grants:e.grants,unread:h,now:i})]}),(0,W.jsx)(s,{value:`health`,children:(0,W.jsx)(k,{registration:C,events:e.events,unread:h,now:i})}),(0,W.jsx)(s,{value:`used-by`,children:(0,W.jsx)(R,{rows:F(e.name,{..._,errors:t,stale:n},e.grants),unread:h})})]}):w?(0,W.jsx)(f,{kinds:[`PluginRegistration`]}):(0,W.jsx)(`p`,{className:`text-sm`,children:`This registration no longer exists.${v?` It was gone when the page last read it.`:``}`})]})}var W,G;function K(){return(K=e((()=>{W=n(),G=t(),d(),v(),a(),p(),b(),w(),T(),z(),_(),O(),M(),j(),H(),L(),I(),U.__docgenInfo={description:`RegistrationDetail is the page of the registration data.name, opened on
tab. A tab change sets the tab query parameter without a navigation.
errors holds the error of each failed watch, and stale the kind of each
list that is not current (staleKinds). Once a read of PluginRegistration
has no registration of the name, the page says that it no longer exists.
Before that, while the kind is not read, it shows the registration of its
list, else data.registration, as possibly old. With neither, it says that
the registration is not known. now is the time that the ages count to.`,methods:[],displayName:`RegistrationDetail`,props:{data:{required:!0,tsType:{name:`signature`,type:`object`,raw:`{
  name: string;
  /**
   * registration is the registration as the server read it for the page.
   * It is unset when the server could not read the registrations.
   */
  registration?: PluginRegistration;
  sources: RegistrationSnapshot;
  /** grants are the Grants with REGISTRATION_LABEL=name, in every namespace. */
  grants: Grant[];
  /** events are the events that regard the registration. */
  events: Resource<"Event">[];
}`,signature:{properties:[{key:`name`,value:{name:`string`,required:!0}},{key:`registration`,value:{name:`PluginRegistration`,required:!1},description:`registration is the registration as the server read it for the page.
It is unset when the server could not read the registrations.`},{key:`sources`,value:{name:`intersection`,raw:`RegistrationSources & {
  readErrors?: ReadError[];
}`,elements:[{name:`signature`,type:`object`,raw:`{
  sections: PluginSection[];
  registrations: PluginRegistration[];
  requests: PluginRequest[];
  namespaces: V1Namespace[];
  environments: Environment[];
}`,signature:{properties:[{key:`sections`,value:{name:`Array`,elements:[{name:`PluginSection`}],raw:`PluginSection[]`,required:!0}},{key:`registrations`,value:{name:`Array`,elements:[{name:`PluginRegistration`}],raw:`PluginRegistration[]`,required:!0}},{key:`requests`,value:{name:`Array`,elements:[{name:`PluginRequest`}],raw:`PluginRequest[]`,required:!0}},{key:`namespaces`,value:{name:`Array`,elements:[{name:`V1Namespace`}],raw:`V1Namespace[]`,required:!0}},{key:`environments`,value:{name:`Array`,elements:[{name:`Environment`}],raw:`Environment[]`,required:!0}}]}},{name:`signature`,type:`object`,raw:`{
  readErrors?: ReadError[];
}`,signature:{properties:[{key:`readErrors`,value:{name:`Array`,elements:[{name:`ReadError`}],raw:`ReadError[]`,required:!1}}]}}],required:!0}},{key:`grants`,value:{name:`Array`,elements:[{name:`Grant`}],raw:`Grant[]`,required:!0},description:`grants are the Grants with REGISTRATION_LABEL=name, in every namespace.`},{key:`events`,value:{name:`Array`,elements:[{name:`Resource`,elements:[{name:`literal`,value:`"Event"`}],raw:`Resource<"Event">`}],raw:`Resource<"Event">[]`,required:!0},description:`events are the events that regard the registration.`}]}},description:``},errors:{required:!0,tsType:{name:`Array`,elements:[{name:`ReadError`}],raw:`ReadError[]`},description:``},stale:{required:!0,tsType:{name:`unknown`},description:``},tab:{required:!0,tsType:{name:`union`,raw:`"about" | "contract" | "parameters" | "grants" | "health" | "used-by"`,elements:[{name:`literal`,value:`"about"`},{name:`literal`,value:`"contract"`},{name:`literal`,value:`"parameters"`},{name:`literal`,value:`"grants"`},{name:`literal`,value:`"health"`},{name:`literal`,value:`"used-by"`}]},description:``},now:{required:!0,tsType:{name:`string`},description:``}}}})))()}var q,J,Y,X,Z,Q;function $(){return($=e((()=>{S(),K(),q=C(`elasticsearch`),J={title:`setup/plugins/RegistrationDetail`,component:U,args:{data:q,errors:[],stale:[],tab:`about`,now:`2026-11-13T09:00:00Z`}},Y={name:`About tab of a built-in registration`},X={name:`Registration that no longer exists`,args:{data:{...q,sources:{...q.sources,registrations:[]}}}},Z={name:`Registrations that could not be read`,args:{data:{...q,registration:void 0,sources:{...q.sources,registrations:[]}},errors:[{kind:`PluginRegistration`,message:`forbidden`}],stale:[`PluginRegistration`]}},Q=[`AboutBuiltIn`,`Gone`,`NotRead`],Y.parameters={...Y.parameters,docs:{...Y.parameters?.docs,source:{originalSource:`{
  name: "About tab of a built-in registration"
}`,...Y.parameters?.docs?.source}}},X.parameters={...X.parameters,docs:{...X.parameters?.docs,source:{originalSource:`{
  name: "Registration that no longer exists",
  args: {
    data: {
      ...data,
      sources: {
        ...data.sources,
        registrations: []
      }
    }
  }
}`,...X.parameters?.docs?.source}}},Z.parameters={...Z.parameters,docs:{...Z.parameters?.docs,source:{originalSource:`{
  name: "Registrations that could not be read",
  args: {
    data: {
      ...data,
      registration: undefined,
      sources: {
        ...data.sources,
        registrations: []
      }
    },
    errors: [{
      kind: "PluginRegistration",
      message: "forbidden"
    }],
    stale: ["PluginRegistration"]
  }
}`,...Z.parameters?.docs?.source}}}})))()}$();export{Y as AboutBuiltIn,X as Gone,Z as NotRead,Q as __namedExportsOrder,J as default};