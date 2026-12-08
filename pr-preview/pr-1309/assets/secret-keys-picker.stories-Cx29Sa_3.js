import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./jsx-runtime-CndCZlyt.js";import{i,n as a,r as o}from"./namespaced-secret-ref-picker-CY8CiUu6.js";import{a as s,i as c,r as l,t as u}from"./secret-keys-picker-Db48SfeV.js";var d,f,p,m,h,g,_,v,y;function b(){return(b=e((()=>{n(),d=r(),o(),s(),t(),{fn:f}=__STORYBOOK_MODULE_TEST__,p=i({"team-a":[{name:`shared-es-user`,keys:[`user`,`pass`]},{name:`s3-keys`,keys:[`access-key-id`,`secret-access-key`]}],empty:[]}),m={title:`fleet/SecretKeysPicker`,component:c,args:{label:`Credentials`,namespace:`team-a`,slots:u,onChange:f()},decorators:[e=>(0,d.jsx)(a.Provider,{value:p,children:(0,d.jsx)(`div`,{className:`max-w-2xl`,children:(0,d.jsx)(e,{})})})],render:e=>(0,d.jsx)(c,{...e},JSON.stringify(e.value))},h={name:`Credentials with default keys`,args:{value:{name:`shared-es-user`,passwordKey:`pass`}}},g={name:`S3 key pair`,args:{label:`Access key`,slots:l,value:{name:`s3-keys`,accessKeyIdKey:`access-key-id`,secretAccessKeyKey:`secret-access-key`}}},_={name:`A Secret that is gone`,args:{value:{name:`old-es-user`,usernameKey:`user`}}},v={name:`No Secret`,args:{namespace:`empty`}},y=[`CredentialsWithDefaultKeys`,`S3KeyPair`,`ASecretThatIsGone`,`NoSecret`],h.parameters={...h.parameters,docs:{...h.parameters?.docs,source:{originalSource:`{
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