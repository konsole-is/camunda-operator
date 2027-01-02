import{n}from"./rolldown-runtime-BFuRBzZv.js";import{t}from"./jsx-runtime-CGaD2xCj.js";import{i,r,t as e}from"./not-read-D38qe2O2.js";import{a,c,i as u,n as l,o,s,t as d}from"./table-B6YtywWJ.js";import{r as f,t as p}from"./status-chip-CcP78763.js";function m({rows:n,callbacks:t,oidc:r,unread:c=[]}){return(0,g.jsxs)(`section`,{"aria-label":`Optimize`,className:`flex flex-col gap-3 rounded-lg border border-border bg-panel p-4`,children:[(0,g.jsx)(`h2`,{className:`font-heading text-base font-semibold`,children:`Optimize`}),(0,g.jsxs)(`div`,{className:`flex flex-col gap-1 text-sm`,children:[(0,g.jsxs)(`div`,{className:`flex flex-wrap items-center gap-2`,children:[(0,g.jsx)(`span`,{className:`text-muted`,children:`Callbacks`}),(0,g.jsx)(p,{condition:t,readyReason:!0})]}),t?.message&&(0,g.jsx)(`p`,{className:`text-text-2`,children:t.message})]}),r&&(0,g.jsx)(`p`,{className:`text-sm text-text`,children:`Add the callbacks to your identity provider.`}),n.length===0?(0,g.jsx)(`p`,{className:`text-sm text-muted`,children:c.length>0?i(c,!0):`No Optimize with an external URL reads the contract of this plane.`}):(0,g.jsxs)(g.Fragment,{children:[(0,g.jsx)(e,{kinds:c,tab:!0}),(0,g.jsxs)(d,{label:`Optimize table`,"aria-label":`Optimize`,children:[(0,g.jsx)(o,{children:(0,g.jsxs)(s,{children:[(0,g.jsx)(a,{children:`Namespace`}),(0,g.jsx)(a,{children:`Name`}),(0,g.jsx)(a,{children:`External URL`}),(0,g.jsx)(a,{children:`Callback URL`})]})}),(0,g.jsx)(l,{children:n.map(n=>(0,g.jsxs)(s,{children:[(0,g.jsx)(u,{className:`text-text-2`,children:n.namespace}),(0,g.jsx)(`th`,{scope:`row`,className:`px-2 py-2 text-left font-medium whitespace-nowrap text-text`,children:n.name}),(0,g.jsx)(u,{className:`min-w-48 break-all whitespace-normal`,children:(0,g.jsx)(h,{url:n.externalUrl})}),(0,g.jsx)(u,{className:`min-w-48 break-all whitespace-normal`,children:n.callbackUrl===void 0?(0,g.jsx)(`span`,{className:`text-bad`,children:`Not a valid URL`}):(0,g.jsx)(`code`,{className:`text-xs text-text`,children:n.callbackUrl})})]},`${n.namespace}/${n.name}`))})]})]})]})}function h({url:n}){return n===void 0?(0,g.jsx)(`span`,{className:`text-bad`,children:`Not a valid URL`}):/^https?:\/\//.test(n)?(0,g.jsx)(`a`,{href:n,target:`_blank`,rel:`noreferrer`,className:`relative inline-block text-info underline-offset-4 hit-area hover:underline`,children:n}):(0,g.jsx)(`code`,{className:`text-xs text-text`,children:n})}var g;function _(){return(_=n((()=>{g=t(),r(),f(),c()})))()}var v,y,b,x,S,C,w,T;function E(){return(E=n((()=>{_(),v=(n,t,i)=>({namespace:n,name:t,externalUrl:`https://${i}/optimize`,callbackUrl:`https://${i}/optimize/api/authentication/callback`}),y=(n,t,i=``)=>({type:`OptimizeCallbacksReady`,status:n,reason:t,message:i}),b={title:`planes/OptimizeTab`,component:m},x={name:`Keycloak mode, registered`,args:{rows:[v(`team-orders`,`orders-optimize`,`orders.example.com`),v(`team-billing`,`billing-optimize`,`billing.example.com`)],callbacks:y(`True`,`Healthy`),oidc:!1}},S={name:`Keycloak mode, failed`,args:{rows:[v(`team-orders`,`orders-optimize`,`orders.example.com`)],callbacks:y(`False`,`ConnectionFailed`,`The operator could not reach Keycloak at http://production-keycloak.platform:80/auth to register the login callbacks of Optimize`),oidc:!1}},C={name:`OIDC mode`,args:{rows:[v(`team-orders`,`orders-optimize`,`orders.example.com`)],callbacks:y(`True`,`Disabled`,`The identity provider of the platform config holds the callback URLs of Optimize`),oidc:!0}},w={name:`No Optimize`,args:{rows:[],callbacks:y(`True`,`NoCallbacks`),oidc:!1}},T=[`KeycloakModeRegistered`,`KeycloakModeFailed`,`OidcMode`,`NoOptimize`],x.parameters={...x.parameters,docs:{...x.parameters?.docs,source:{originalSource:`{
  name: "Keycloak mode, registered",
  args: {
    rows: [
      row("team-orders", "orders-optimize", "orders.example.com"),
      row("team-billing", "billing-optimize", "billing.example.com"),
    ],
    callbacks: callbacks("True", "Healthy"),
    oidc: false,
  },
}`,...x.parameters?.docs?.source}}},S.parameters={...S.parameters,docs:{...S.parameters?.docs,source:{originalSource:`{
  name: "Keycloak mode, failed",
  args: {
    rows: [row("team-orders", "orders-optimize", "orders.example.com")],
    callbacks: callbacks(
      "False",
      "ConnectionFailed",
      "The operator could not reach Keycloak at http://production-keycloak.platform:80/auth to register the login callbacks of Optimize",
    ),
    oidc: false,
  },
}`,...S.parameters?.docs?.source}}},C.parameters={...C.parameters,docs:{...C.parameters?.docs,source:{originalSource:`{
  name: "OIDC mode",
  args: {
    rows: [row("team-orders", "orders-optimize", "orders.example.com")],
    callbacks: callbacks(
      "True",
      "Disabled",
      "The identity provider of the platform config holds the callback URLs of Optimize",
    ),
    oidc: true,
  },
}`,...C.parameters?.docs?.source}}},w.parameters={...w.parameters,docs:{...w.parameters?.docs,source:{originalSource:`{
  name: "No Optimize",
  args: {
    rows: [],
    callbacks: callbacks("True", "NoCallbacks"),
    oidc: false,
  },
}`,...w.parameters?.docs?.source}}}})))()}E();export{S as KeycloakModeFailed,x as KeycloakModeRegistered,w as NoOptimize,C as OidcMode,T as __namedExportsOrder,b as default};