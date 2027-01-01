import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-OXVNg_XM.js";import{h as r,o as i,x as a}from"./labels-CDoxw-wk.js";import{r as o,t as s}from"./component-card-Cwc9OF29.js";import{d as c,s as l,t as u}from"./identity-5GpAw6r-.js";import{n as d,t as f}from"./camundamanagementcluster-DPwmo4QR.js";import{t as p}from"./placement-BPmEgwCN.js";import{i as m,n as h,o as g}from"./cards-BcRtyxXM.js";function _(e){let{plane:t,unread:n=[]}=e,r=v(t),a=[...r===`keycloak`?[`keycloak`]:[],...r===`externalKeycloak`||r===`oidc`?[`identityProvider`]:[],`identity`,...t.spec.console?[`console`]:[],...t.spec.hub?[`hubRestapi`,`hubWebsockets`]:[],...t.spec.webModeler?[`webModelerRestapi`,`webModelerWebsockets`]:[]],o=[...e.pods].sort((e,t)=>(e.metadata?.name??``).localeCompare(t.metadata?.name??``)),s=n.includes(`Pod`),c=n.includes(`CamundaManagementCluster`);return a.map(a=>{if(a===`identityProvider`)return{id:a,label:S[a],used:!0,embedded:[],pods:[],numbers:[{label:`Mode`,value:r?u[r]:`-`},y(t,r,e.config,n)]};let l=o.filter(e=>e.metadata?.labels?.[i]===C[a]).map(e=>e.metadata?.name??``),d=o.filter(e=>l.includes(e.metadata?.name??``)),m=p(f,t.status?.conditions,x[a])[0];return{id:a,label:S[a],used:!0,...m&&{condition:m},...c&&{unknown:!0},embedded:[],pods:l,numbers:s?[{label:`Pods ready`,value:`Could not read Pod`,severity:`Warning`},{label:`Highest use`,value:`Not known`}]:[g(d),h(e.usage,l)]}})}function v(e){let t=e.spec.identityProvider??{};if(t.keycloak)return`keycloak`;if(t.externalKeycloak)return`externalKeycloak`;if(t.oidc)return`oidc`}function y(e,t,n,r){if(t===`oidc`&&r.includes(`CamundaPlatformConfig`))return{label:`Issuer`,value:`Could not read CamundaPlatformConfig`,severity:`Warning`};let i=e.spec.identityProvider?.externalKeycloak,a=c(t,{url:i?.url??``,realm:i?.realm??``,adminSecret:``},n);return{label:`Issuer`,value:a.kind===`known`?a.url:`Unknown`}}function b(e){if(e!==`identityProvider`)return e===null?`?tab=overview`:`?${new URLSearchParams({tab:`overview`,component:e})}`}var x,S,C;function w(){return(w=e((()=>{m(),d(),a(),l(),x={keycloak:`keycloak`,identityProvider:void 0,identity:`identity`,console:`console`,webModelerRestapi:`webModeler`,webModelerWebsockets:`webModeler`,hubRestapi:`hub`,hubWebsockets:`hub`},S={keycloak:`Keycloak`,identityProvider:`Identity provider`,identity:`Management Identity`,console:`Console`,webModelerRestapi:`Web Modeler REST API`,webModelerWebsockets:`Web Modeler websockets`,hubRestapi:`Hub REST API`,hubWebsockets:`Hub websockets`},C=r})))()}function T(e,t,n=!0){return{apiVersion:`core.camunda.io/v1`,kind:`CamundaManagementCluster`,metadata:{namespace:`platform`,name:`plane-a`},spec:{platformConfigRef:`oidc-platform`,identityProvider:e,identity:{},...n&&{console:{},webModeler:{}}},status:{conditions:t}}}function E(e,t,n=!0){return{kind:`Pod`,metadata:{name:e,labels:{[i]:t}},status:{phase:`Running`,conditions:[{type:`Ready`,status:n?`True`:`False`}],containerStatuses:[{name:`app`,ready:n,restartCount:0}]}}}var D,O,k,A,j,M,N,P,F,I,L;function R(){return(R=e((()=>{n(),o(),a(),w(),t(),{fn:D}=__STORYBOOK_MODULE_TEST__,O=(e,t=`True`,n=`Healthy`)=>({type:e,status:t,reason:n,message:t===`True`?``:`${e} reports ${n}`,lastTransitionTime:`2026-11-15T12:00:00Z`}),k=(e,t)=>({pod:e,cpu:{usedCores:t*.5,limitCores:1},memory:{usedBytes:t*1024**3,limitBytes:1024**3}}),A={metadata:{name:`oidc-platform`},spec:{auth:{method:`oidc`,oidc:{issuerUrl:`https://login.example.com/realms/camunda`}}}},j=[E(`plane-a-management-identity-0`,`management-identity`),E(`plane-a-console-0`,`console`),E(`plane-a-web-modeler-restapi-0`,`web-modeler-restapi`),E(`plane-a-web-modeler-websockets-0`,`web-modeler-websockets`)],M={title:`planes/PlaneCards`,component:s,args:{hrefOf:b,onOpen:D(),cards:[]}},N={name:`OIDC ready`,args:{cards:_({plane:T({oidc:{}},[O(`IdentityReady`),O(`ConsoleReady`),O(`WebModelerReady`)]),pods:j,config:A,usage:j.map((e,t)=>k(e.metadata?.name??``,.2+t*.1))})}},P={name:`Keycloak creating`,args:{cards:_({plane:T({keycloak:{}},[O(`KeycloakReady`,`False`,`Creating`),O(`IdentityReady`,`False`,`PrerequisiteNotMet`)],!1),pods:[E(`plane-a-keycloak-0`,`keycloak`,!1),E(`plane-a-management-identity-0`,`management-identity`,!1)],usage:[]})}},F={name:`Identity down`,args:{cards:_({plane:T({oidc:{}},[O(`IdentityReady`,`False`,`Down`),O(`ConsoleReady`),O(`WebModelerReady`)]),pods:[E(`plane-a-management-identity-0`,`management-identity`,!1),...j.slice(1)],config:A,usage:[]})}},I={name:`Plane and pods not read`,args:{cards:_({plane:T({oidc:{}},[O(`IdentityReady`)]),pods:j,config:A,usage:[],unread:[`CamundaManagementCluster`,`Pod`,`CamundaPlatformConfig`]})}},L=[`OidcReady`,`KeycloakCreating`,`IdentityDown`,`NotRead`],N.parameters={...N.parameters,docs:{...N.parameters?.docs,source:{originalSource:`{
  name: "OIDC ready",
  args: {
    cards: planeCards({
      plane: plane({ oidc: {} }, [
        condition("IdentityReady"),
        condition("ConsoleReady"),
        condition("WebModelerReady"),
      ]),
      pods,
      config,
      usage: pods.map((p, i) => usage(p.metadata?.name ?? "", 0.2 + i * 0.1)),
    }),
  },
}`,...N.parameters?.docs?.source}}},P.parameters={...P.parameters,docs:{...P.parameters?.docs,source:{originalSource:`{
  name: "Keycloak creating",
  args: {
    cards: planeCards({
      plane: plane(
        { keycloak: {} },
        [
          condition("KeycloakReady", "False", "Creating"),
          condition("IdentityReady", "False", "PrerequisiteNotMet"),
        ],
        false,
      ),
      pods: [
        pod("plane-a-keycloak-0", "keycloak", false),
        pod("plane-a-management-identity-0", "management-identity", false),
      ],
      usage: [],
    }),
  },
}`,...P.parameters?.docs?.source}}},F.parameters={...F.parameters,docs:{...F.parameters?.docs,source:{originalSource:`{
  name: "Identity down",
  args: {
    cards: planeCards({
      plane: plane({ oidc: {} }, [
        condition("IdentityReady", "False", "Down"),
        condition("ConsoleReady"),
        condition("WebModelerReady"),
      ]),
      pods: [
        pod("plane-a-management-identity-0", "management-identity", false),
        ...pods.slice(1),
      ],
      config,
      usage: [],
    }),
  },
}`,...F.parameters?.docs?.source}}},I.parameters={...I.parameters,docs:{...I.parameters?.docs,source:{originalSource:`{
  name: "Plane and pods not read",
  args: {
    cards: planeCards({
      plane: plane({ oidc: {} }, [condition("IdentityReady")]),
      pods,
      config,
      usage: [],
      unread: ["CamundaManagementCluster", "Pod", "CamundaPlatformConfig"],
    }),
  },
}`,...I.parameters?.docs?.source}}}})))()}R();export{F as IdentityDown,P as KeycloakCreating,I as NotRead,N as OidcReady,L as __namedExportsOrder,M as default};