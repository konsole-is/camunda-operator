import{n as e}from"./rolldown-runtime-BFuRBzZv.js";import{t}from"./jsx-runtime-CGaD2xCj.js";import{n,t as r}from"./lock-DHJlA3J5.js";import{t as i}from"./fields-CFU8YGGr.js";import{n as c}from"./labels-D2xR2NuU.js";import{s,t as l}from"./identity-CCTDaUbP.js";import{a,o,s as u}from"./claim-tab-Cn_2PH8p.js";function d({fields:e}){return e.length===0?(0,f.jsx)(`p`,{className:`text-sm text-muted`,children:`No settings.`}):(0,f.jsx)(o,{children:e.map(e=>(0,f.jsxs)(a,{label:e.label,note:e.lock?void 0:e.note,children:[function(e){if(p.includes(e.key))return e.value===!0?`On`:`Off`;if(e.key===`identityProvider`&&typeof e.value==`string`)return l[e.value]??e.value;let{value:t}=e;return t==null||t===``?`-`:Array.isArray(t)?t.join(`, `):typeof t==`object`?(0,f.jsx)(`span`,{className:`block`,children:Object.entries(t).map(([e,t])=>(0,f.jsxs)(`span`,{className:`block break-all`,children:[e,`: `,typeof t==`object`?JSON.stringify(t):String(t)]},e))}):String(t)}(e),e.lock&&(0,f.jsxs)(`span`,{className:`flex items-start gap-1.5 text-xs text-muted`,children:[(0,f.jsx)(r,{"aria-hidden":!0,className:`mt-px size-3.5 shrink-0`}),c(e.lock)]})]},e.key))})}var f,p;function m(){return(m=e((()=>{f=t(),n(),u(),i(),s(),p=[`console`,`webModeler`,`hub`]})))()}var h,g,_,v,y,b;function x(){return(x=e((()=>{m(),h=(e,t,n,r={})=>({key:e,group:`identity`,label:t,value:n,claimPath:e,claimSteps:[],...r}),g={title:`planes/PlaneSettings`,component:d,args:{fields:[]}},_={name:`Identity in OIDC mode`,args:{fields:[h(`identityProvider`,`Identity provider`,`oidc`),h(`admin.claimName`,`Administrator claim name`,`email`,{lock:{reason:`immutableAfterStart`}}),h(`admin.claimValue`,`Administrator claim value`,`admin@example.com`,{lock:{reason:`immutableAfterStart`}}),h(`releaseRef`,`Management release`,`plane-8-9`),h(`url.identity`,`Management Identity URL`,`https://management.example.com/identity`)]}},v={name:`Identity in Keycloak mode`,args:{fields:[h(`identityProvider`,`Identity provider`,`keycloak`),h(`admin.username`,`Administrator username`,`admin`,{note:`A new username creates a second user.`}),h(`admin.email`,`Administrator email`,`admin@example.com`),h(`releaseRef`,`Management release`,`plane-8-9`)]}},y={name:`Web Modeler with mail`,args:{fields:[h(`webModeler`,`Web Modeler`,!0),h(`webModeler.mail`,`Web Modeler mail`,{fromAddress:`modeler@example.com`,smtpHost:`smtp.example.com`}),h(`releaseRef`,`Management release`,`plane-8-9`),h(`url.webModeler`,`Web Modeler URL`,`https://management.example.com/modeler`),h(`url.webModelerWebsockets`,`Web Modeler websockets URL`,`https://management.example.com/modeler-ws`,{lock:{reason:`section`}})]}},b=[`IdentityOidc`,`IdentityKeycloak`,`WebModeler`],_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
  name: "Identity in OIDC mode",
  args: {
    fields: [
      field("identityProvider", "Identity provider", "oidc"),
      field("admin.claimName", "Administrator claim name", "email", {
        lock: { reason: "immutableAfterStart" },
      }),
      field(
        "admin.claimValue",
        "Administrator claim value",
        "admin@example.com",
        {
          lock: { reason: "immutableAfterStart" },
        },
      ),
      field("releaseRef", "Management release", "plane-8-9"),
      field(
        "url.identity",
        "Management Identity URL",
        "https://management.example.com/identity",
      ),
    ],
  },
}`,..._.parameters?.docs?.source}}},v.parameters={...v.parameters,docs:{...v.parameters?.docs,source:{originalSource:`{
  name: "Identity in Keycloak mode",
  args: {
    fields: [
      field("identityProvider", "Identity provider", "keycloak"),
      field("admin.username", "Administrator username", "admin", {
        note: "A new username creates a second user.",
      }),
      field("admin.email", "Administrator email", "admin@example.com"),
      field("releaseRef", "Management release", "plane-8-9"),
    ],
  },
}`,...v.parameters?.docs?.source}}},y.parameters={...y.parameters,docs:{...y.parameters?.docs,source:{originalSource:`{
  name: "Web Modeler with mail",
  args: {
    fields: [
      field("webModeler", "Web Modeler", true),
      field("webModeler.mail", "Web Modeler mail", {
        fromAddress: "modeler@example.com",
        smtpHost: "smtp.example.com",
      }),
      field("releaseRef", "Management release", "plane-8-9"),
      field(
        "url.webModeler",
        "Web Modeler URL",
        "https://management.example.com/modeler",
      ),
      field(
        "url.webModelerWebsockets",
        "Web Modeler websockets URL",
        "https://management.example.com/modeler-ws",
        { lock: { reason: "section" } },
      ),
    ],
  },
}`,...y.parameters?.docs?.source}}}})))()}x();export{v as IdentityKeycloak,_ as IdentityOidc,y as WebModeler,b as __namedExportsOrder,g as default};