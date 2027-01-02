import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{o,x}from"./labels-BCdMnIH1.js";import{r,t as a}from"./component-card-BxrSpBGI.js";import{n as s,r as c,t as l}from"./plane-cards-BrLqebdM.js";function u(n,e,t=!0){return{apiVersion:`core.camunda.io/v1`,kind:`CamundaManagementCluster`,metadata:{namespace:`platform`,name:`plane-a`},spec:{platformConfigRef:`oidc-platform`,identityProvider:n,identity:{},...t&&{console:{},webModeler:{}}},status:{conditions:e}}}function d(n,e,t=!0){return{kind:`Pod`,metadata:{name:n,labels:{[o]:e}},status:{phase:`Running`,conditions:[{type:`Ready`,status:t?`True`:`False`}],containerStatuses:[{name:`app`,ready:t,restartCount:0}]}}}var f,p,m,h,g,_,v,y,b,i,S;function C(){return(C=n((()=>{t(),r(),x(),l(),e(),{fn:f}=__STORYBOOK_MODULE_TEST__,p=(n,e=`True`,t=`Healthy`)=>({type:n,status:e,reason:t,message:e===`True`?``:`${n} reports ${t}`,lastTransitionTime:`2026-11-15T12:00:00Z`}),m=(n,e)=>({pod:n,cpu:{usedCores:e*.5,limitCores:1},memory:{usedBytes:e*1024**3,limitBytes:1024**3}}),h={metadata:{name:`oidc-platform`},spec:{auth:{method:`oidc`,oidc:{issuerUrl:`https://login.example.com/realms/camunda`}}}},g=[d(`plane-a-management-identity-0`,`management-identity`),d(`plane-a-console-0`,`console`),d(`plane-a-web-modeler-restapi-0`,`web-modeler-restapi`),d(`plane-a-web-modeler-websockets-0`,`web-modeler-websockets`)],_={title:`planes/PlaneCards`,component:a,args:{hrefOf:s,onOpen:f(),cards:[]}},v={name:`OIDC ready`,args:{cards:c({plane:u({oidc:{}},[p(`IdentityReady`),p(`ConsoleReady`),p(`WebModelerReady`)]),pods:g,config:h,usage:g.map((n,e)=>m(n.metadata?.name??``,.2+e*.1))})}},y={name:`Keycloak creating`,args:{cards:c({plane:u({keycloak:{}},[p(`KeycloakReady`,`False`,`Creating`),p(`IdentityReady`,`False`,`PrerequisiteNotMet`)],!1),pods:[d(`plane-a-keycloak-0`,`keycloak`,!1),d(`plane-a-management-identity-0`,`management-identity`,!1)],usage:[]})}},b={name:`Identity down`,args:{cards:c({plane:u({oidc:{}},[p(`IdentityReady`,`False`,`Down`),p(`ConsoleReady`),p(`WebModelerReady`)]),pods:[d(`plane-a-management-identity-0`,`management-identity`,!1),...g.slice(1)],config:h,usage:[]})}},i={name:`Plane and pods not read`,args:{cards:c({plane:u({oidc:{}},[p(`IdentityReady`)]),pods:g,config:h,usage:[],unread:[`CamundaManagementCluster`,`Pod`,`CamundaPlatformConfig`]})}},S=[`OidcReady`,`KeycloakCreating`,`IdentityDown`,`NotRead`],v.parameters={...v.parameters,docs:{...v.parameters?.docs,source:{originalSource:`{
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
}`,...v.parameters?.docs?.source}}},y.parameters={...y.parameters,docs:{...y.parameters?.docs,source:{originalSource:`{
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
}`,...y.parameters?.docs?.source}}},b.parameters={...b.parameters,docs:{...b.parameters?.docs,source:{originalSource:`{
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
}`,...b.parameters?.docs?.source}}},i.parameters={...i.parameters,docs:{...i.parameters?.docs,source:{originalSource:`{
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
}`,...i.parameters?.docs?.source}}}})))()}C();export{b as IdentityDown,y as KeycloakCreating,i as NotRead,v as OidcReady,S as __namedExportsOrder,_ as default};