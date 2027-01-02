import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./permissions-table-i-HSXNq_.js";var r,i,a,o,s,c;function l(){return(l=n((()=>{e(),r=[{apiGroups:[``],resources:[`configmaps`],resourceNames:[`fleet-manager-settings`],verbs:[`get`,`update`,`patch`]},{apiGroups:[``],resources:[`secrets`],resourceNames:[],verbs:[`get`,`list`,`watch`]},{apiGroups:[`fleet.camunda.io`],resources:[`camundaclusterclaims`,`environments`],resourceNames:[],verbs:[`create`,`delete`,`get`,`list`,`patch`,`update`,`watch`]}],i={title:`setup/PermissionsTable`,component:t,args:{permissions:{rules:r,incomplete:!1}}},a={name:`Rules`},o={name:`Incomplete`,args:{permissions:{rules:r,incomplete:!0}}},s={name:`Read failed`,args:{permissions:{error:`selfsubjectrulesreviews.authorization.k8s.io is forbidden: User "system:serviceaccount:fleet:fleet-manager" cannot create resource`}}},c=[`Rules`,`Incomplete`,`ReadFailed`],a.parameters={...a.parameters,docs:{...a.parameters?.docs,source:{originalSource:`{ name: "Rules" }`,...a.parameters?.docs?.source}}},o.parameters={...o.parameters,docs:{...o.parameters?.docs,source:{originalSource:`{
  name: "Incomplete",
  args: { permissions: { rules, incomplete: true } },
}`,...o.parameters?.docs?.source}}},s.parameters={...s.parameters,docs:{...s.parameters?.docs,source:{originalSource:`{
  name: "Read failed",
  args: {
    permissions: {
      error:
        'selfsubjectrulesreviews.authorization.k8s.io is forbidden: User "system:serviceaccount:fleet:fleet-manager" cannot create resource',
    },
  },
}`,...s.parameters?.docs?.source}}}})))()}l();export{o as Incomplete,s as ReadFailed,a as Rules,c as __namedExportsOrder,i as default};