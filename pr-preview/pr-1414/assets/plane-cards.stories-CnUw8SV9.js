import{n as e}from"./rolldown-runtime-BFuRBzZv.js";import{n as t,t as c}from"./runtime-C8xLgfVL.js";import{h,o,x}from"./labels-BCdMnIH1.js";import{r,t as l}from"./component-card-Dh_Xennh.js";import{d,s,t as u}from"./identity-CCTDaUbP.js";import{n,t as f}from"./camundamanagementcluster-BE_ES1ft.js";import{t as p}from"./placement-AiYh6puv.js";import{i,n as m,o as g}from"./cards-D_7UZoXc.js";function _(e){let{plane:t,unread:c=[]}=e,h=function(e){let t=e.spec.identityProvider??{};if(t.keycloak)return`keycloak`;if(t.externalKeycloak)return`externalKeycloak`;if(t.oidc)return`oidc`}(t),x=[...h===`keycloak`?[`keycloak`]:[],...h===`externalKeycloak`||h===`oidc`?[`identityProvider`]:[],`identity`,...t.spec.console?[`console`]:[],...t.spec.hub?[`hubRestapi`,`hubWebsockets`]:[],...t.spec.webModeler?[`webModelerRestapi`,`webModelerWebsockets`]:[]],r=[...e.pods].sort((e,t)=>(e.metadata?.name??``).localeCompare(t.metadata?.name??``)),l=c.includes(`Pod`),s=c.includes(`CamundaManagementCluster`);return x.map(x=>{if(x===`identityProvider`)return{id:x,label:b[x],used:!0,embedded:[],pods:[],numbers:[{label:`Mode`,value:h?u[h]:`-`},function(e,t,c,h){if(t===`oidc`&&h.includes(`CamundaPlatformConfig`))return{label:`Issuer`,value:`Could not read CamundaPlatformConfig`,severity:`Warning`};let o=e.spec.identityProvider?.externalKeycloak,x=d(t,{url:o?.url??``,realm:o?.realm??``,adminSecret:``},c);return{label:`Issuer`,value:x.kind===`known`?x.url:`Unknown`}}(t,h,e.config,c)]};let n=r.filter(e=>e.metadata?.labels?.[o]===a[x]).map(e=>e.metadata?.name??``),i=r.filter(e=>n.includes(e.metadata?.name??``)),_=p(f,t.status?.conditions,y[x])[0];return{id:x,label:b[x],used:!0,..._&&{condition:_},...s&&{unknown:!0},embedded:[],pods:n,numbers:l?[{label:`Pods ready`,value:`Could not read Pod`,severity:`Warning`},{label:`Highest use`,value:`Not known`}]:[g(i),m(e.usage,n)]}})}function v(e){if(e!==`identityProvider`)return e===null?`?tab=overview`:`?${new URLSearchParams({tab:`overview`,component:e})}`}var y,b,a;function S(){return(S=e((()=>{i(),n(),x(),s(),y={keycloak:`keycloak`,identityProvider:void 0,identity:`identity`,console:`console`,webModelerRestapi:`webModeler`,webModelerWebsockets:`webModeler`,hubRestapi:`hub`,hubWebsockets:`hub`},b={keycloak:`Keycloak`,identityProvider:`Identity provider`,identity:`Management Identity`,console:`Console`,webModelerRestapi:`Web Modeler REST API`,webModelerWebsockets:`Web Modeler websockets`,hubRestapi:`Hub REST API`,hubWebsockets:`Hub websockets`},a=h})))()}function C(e,t,c=!0){return{apiVersion:`core.camunda.io/v1`,kind:`CamundaManagementCluster`,metadata:{namespace:`platform`,name:`plane-a`},spec:{platformConfigRef:`oidc-platform`,identityProvider:e,identity:{},...c&&{console:{},webModeler:{}}},status:{conditions:t}}}function w(e,t,c=!0){return{kind:`Pod`,metadata:{name:e,labels:{[o]:t}},status:{phase:`Running`,conditions:[{type:`Ready`,status:c?`True`:`False`}],containerStatuses:[{name:`app`,ready:c,restartCount:0}]}}}var T,E,D,O,k,A,j,M,N,P,F;function I(){return(I=e((()=>{c(),r(),x(),S(),t(),{fn:T}=__STORYBOOK_MODULE_TEST__,E=(e,t=`True`,c=`Healthy`)=>({type:e,status:t,reason:c,message:t===`True`?``:`${e} reports ${c}`,lastTransitionTime:`2026-11-15T12:00:00Z`}),D=(e,t)=>({pod:e,cpu:{usedCores:t*.5,limitCores:1},memory:{usedBytes:t*1024**3,limitBytes:1024**3}}),O={metadata:{name:`oidc-platform`},spec:{auth:{method:`oidc`,oidc:{issuerUrl:`https://login.example.com/realms/camunda`}}}},k=[w(`plane-a-management-identity-0`,`management-identity`),w(`plane-a-console-0`,`console`),w(`plane-a-web-modeler-restapi-0`,`web-modeler-restapi`),w(`plane-a-web-modeler-websockets-0`,`web-modeler-websockets`)],A={title:`planes/PlaneCards`,component:l,args:{hrefOf:v,onOpen:T(),cards:[]}},j={name:`OIDC ready`,args:{cards:_({plane:C({oidc:{}},[E(`IdentityReady`),E(`ConsoleReady`),E(`WebModelerReady`)]),pods:k,config:O,usage:k.map((e,t)=>D(e.metadata?.name??``,.2+t*.1))})}},M={name:`Keycloak creating`,args:{cards:_({plane:C({keycloak:{}},[E(`KeycloakReady`,`False`,`Creating`),E(`IdentityReady`,`False`,`PrerequisiteNotMet`)],!1),pods:[w(`plane-a-keycloak-0`,`keycloak`,!1),w(`plane-a-management-identity-0`,`management-identity`,!1)],usage:[]})}},N={name:`Identity down`,args:{cards:_({plane:C({oidc:{}},[E(`IdentityReady`,`False`,`Down`),E(`ConsoleReady`),E(`WebModelerReady`)]),pods:[w(`plane-a-management-identity-0`,`management-identity`,!1),...k.slice(1)],config:O,usage:[]})}},P={name:`Plane and pods not read`,args:{cards:_({plane:C({oidc:{}},[E(`IdentityReady`)]),pods:k,config:O,usage:[],unread:[`CamundaManagementCluster`,`Pod`,`CamundaPlatformConfig`]})}},F=[`OidcReady`,`KeycloakCreating`,`IdentityDown`,`NotRead`],j.parameters={...j.parameters,docs:{...j.parameters?.docs,source:{originalSource:`{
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
}`,...j.parameters?.docs?.source}}},M.parameters={...M.parameters,docs:{...M.parameters?.docs,source:{originalSource:`{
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
}`,...M.parameters?.docs?.source}}},N.parameters={...N.parameters,docs:{...N.parameters?.docs,source:{originalSource:`{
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
}`,...N.parameters?.docs?.source}}},P.parameters={...P.parameters,docs:{...P.parameters?.docs,source:{originalSource:`{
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
}`,...P.parameters?.docs?.source}}}})))()}I();export{N as IdentityDown,M as KeycloakCreating,P as NotRead,j as OidcReady,F as __namedExportsOrder,A as default};