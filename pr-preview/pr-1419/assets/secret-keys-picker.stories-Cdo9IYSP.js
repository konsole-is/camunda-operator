import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{t as o}from"./jsx-runtime-CGaD2xCj.js";import{i,n as s,r}from"./namespaced-secret-ref-picker-CYjrX3QO.js";import{a,i as c,r as l,t as u}from"./secret-keys-picker-_EBENiav.js";var d,f,p,m,h,g,_,v,y;function b(){return(b=n((()=>{t(),d=o(),r(),a(),e(),{fn:f}=__STORYBOOK_MODULE_TEST__,p=i({"team-a":[{name:`shared-es-user`,keys:[`user`,`pass`]},{name:`s3-keys`,keys:[`access-key-id`,`secret-access-key`]}],empty:[]}),m={title:`fleet/SecretKeysPicker`,component:c,args:{label:`Credentials`,namespace:`team-a`,slots:u,onChange:f()},decorators:[n=>(0,d.jsx)(s.Provider,{value:p,children:(0,d.jsx)(`div`,{className:`max-w-2xl`,children:(0,d.jsx)(n,{})})})],render:n=>(0,d.jsx)(c,{...n},JSON.stringify(n.value))},h={name:`Credentials with default keys`,args:{value:{name:`shared-es-user`,passwordKey:`pass`}}},g={name:`S3 key pair`,args:{label:`Access key`,slots:l,value:{name:`s3-keys`,accessKeyIdKey:`access-key-id`,secretAccessKeyKey:`secret-access-key`}}},_={name:`A Secret that is gone`,args:{value:{name:`old-es-user`,usernameKey:`user`}}},v={name:`No Secret`,args:{namespace:`empty`}},y=[`CredentialsWithDefaultKeys`,`S3KeyPair`,`ASecretThatIsGone`,`NoSecret`],h.parameters={...h.parameters,docs:{...h.parameters?.docs,source:{originalSource:`{
  name: "Credentials with default keys",
  args: { value: { name: "shared-es-user", passwordKey: "pass" } },
}`,...h.parameters?.docs?.source}}},g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{
  name: "S3 key pair",
  args: {
    label: "Access key",
    slots: S3_CREDENTIALS_SLOTS,
    value: {
      name: "s3-keys",
      accessKeyIdKey: "access-key-id",
      secretAccessKeyKey: "secret-access-key",
    },
  },
}`,...g.parameters?.docs?.source}}},_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
  name: "A Secret that is gone",
  args: { value: { name: "old-es-user", usernameKey: "user" } },
}`,..._.parameters?.docs?.source}}},v.parameters={...v.parameters,docs:{...v.parameters?.docs,source:{originalSource:`{
  name: "No Secret",
  args: { namespace: "empty" },
}`,...v.parameters?.docs?.source}}}})))()}b();export{_ as ASecretThatIsGone,h as CredentialsWithDefaultKeys,v as NoSecret,g as S3KeyPair,y as __namedExportsOrder,m as default};