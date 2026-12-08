import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./jsx-runtime-CndCZlyt.js";import{i,n as a,r as o}from"./namespaced-secret-ref-picker-CY8CiUu6.js";import{h as s,m as c,n as l,t as u}from"./fixtures-CCTL5cHE.js";import{n as d,t as f}from"./contract-form-DaQZN2Nx.js";function p(e){return{...y,spec:e}}function m(e){return{kind:e.kind,namespace:e.metadata.namespace,draft:c(e)}}var h,g,_,v,y,b,x,S,C,w,T,E,D,O,k,A;function j(){return(j=e((()=>{n(),h=r(),o(),d(),s(),l(),t(),{fn:g}=__STORYBOOK_MODULE_TEST__,_=i({"team-a":[{name:`shared-es-user`,keys:[`user`,`pass`]},{name:`shared-es-ca`,keys:[`ca.crt`]},{name:`s3-keys`,keys:[`access-key-id`,`secret-access-key`]},{name:`gcs-key`,keys:[`key.json`]},{name:`postgres-admin`,keys:[`username`,`password`]},{name:`orders-db`,keys:[`user`,`pass`]},{name:`orders-db-backup`,keys:[`user`,`pass`]}],platform:[{name:`plane-a-optimize-client`,keys:[`client-secret`]}]}),v=u(),y=v.objectStorageConfigs[0],b={title:`setup/connections/ContractForm`,component:f,args:{...m(y),errors:[],namespaces:[`camunda-system`,`platform`,`team-a`],databaseServerConfigs:[`postgres`],onChange:g()},decorators:[e=>(0,h.jsx)(a.Provider,{value:_,children:(0,h.jsx)(`div`,{className:`max-w-3xl`,children:(0,h.jsx)(e,{})})})]},x={name:`S3 with workload identity`},S={name:`S3 with a key pair`,args:m(p({type:`S3`,s3:{bucketName:`acme-backups`,endpoint:`https://minio.team-a:9000`,forcePathStyle:!0,auth:{type:`credentials`,credentials:{secretRef:{name:`s3-keys`,accessKeyIdKey:`access-key-id`,secretAccessKeyKey:`secret-access-key`}}}}}))},C={name:`GCS with a key`,args:m(p({type:`GCS`,gcs:{bucketName:`acme-backups`,basePath:`orders`,auth:{type:`credentials`,credentials:{secretRef:{name:`gcs-key`,key:`key.json`}}}}}))},w={name:`Azure with workload identity`,args:m(p({type:`AzureBlob`,azureBlob:{accountName:`acmebackups`,container:`orders`,auth:{type:`workloadIdentity`,workloadIdentity:{clientId:`8f1c2a90-3c41-4f4e-9d1b-1f0b3e7c2d55`}}}}))},T={name:`Elasticsearch with a CA certificate`,args:m(v.searchConfigs[1])},E={name:`Database server`,args:m(v.databaseServerConfigs[0])},D={name:`Database with backup credentials`,args:m({...v.databaseConfigs[0],spec:{...v.databaseConfigs[0].spec,backupCredentialsSecretRef:{name:`orders-db-backup`}}})},O={name:`Management Identity`,args:m(v.managementAuthConfigs[0])},k={name:`Draft errors`,args:{...m(p({type:`S3`,s3:{bucketName:``}})),errors:[{path:`spec.s3.bucketName`,message:`Enter the bucket name.`},{path:`spec.s3.region`,message:`Enter the region, or an endpoint.`}]}},A=[`S3WithWorkloadIdentity`,`S3WithAKeyPair`,`GcsWithAKey`,`AzureWithWorkloadIdentity`,`ElasticsearchWithACaCertificate`,`DatabaseServer`,`DatabaseWithBackupCredentials`,`ManagementIdentity`,`DraftErrors`],x.parameters={...x.parameters,docs:{...x.parameters?.docs,source:{originalSource:`{
  name: "S3 with workload identity",
}`,...x.parameters?.docs?.source}}},S.parameters={...S.parameters,docs:{...S.parameters?.docs,source:{originalSource:`{
  name: "S3 with a key pair",
  args: argsOf(
    objectStorage({
      type: "S3",
      s3: {
        bucketName: "acme-backups",
        endpoint: "https://minio.team-a:9000",
        forcePathStyle: true,
        auth: {
          type: "credentials",
          credentials: {
            secretRef: {
              name: "s3-keys",
              accessKeyIdKey: "access-key-id",
              secretAccessKeyKey: "secret-access-key",
            },
          },
        },
      },
    }),
  ),
}`,...S.parameters?.docs?.source}}},C.parameters={...C.parameters,docs:{...C.parameters?.docs,source:{originalSource:`{
  name: "GCS with a key",
  args: argsOf(
    objectStorage({
      type: "GCS",
      gcs: {
        bucketName: "acme-backups",
        basePath: "orders",
        auth: {
          type: "credentials",
          credentials: { secretRef: { name: "gcs-key", key: "key.json" } },
        },
      },
    }),
  ),
}`,...C.parameters?.docs?.source}}},w.parameters={...w.parameters,docs:{...w.parameters?.docs,source:{originalSource:`{
  name: "Azure with workload identity",
  args: argsOf(
    objectStorage({
      type: "AzureBlob",
      azureBlob: {
        accountName: "acmebackups",
        container: "orders",
        auth: {
          type: "workloadIdentity",
          workloadIdentity: {
            clientId: "8f1c2a90-3c41-4f4e-9d1b-1f0b3e7c2d55",
          },
        },
      },
    }),
  ),
}`,...w.parameters?.docs?.source}}},T.parameters={...T.parameters,docs:{...T.parameters?.docs,source:{originalSource:`{
  name: "Elasticsearch with a CA certificate",
  args: argsOf(sources.searchConfigs[1]),
}`,...T.parameters?.docs?.source}}},E.parameters={...E.parameters,docs:{...E.parameters?.docs,source:{originalSource:`{
  name: "Database server",
  args: argsOf(sources.databaseServerConfigs[0]),
}`,...E.parameters?.docs?.source}}},D.parameters={...D.parameters,docs:{...D.parameters?.docs,source:{originalSource:`{
  name: "Database with backup credentials",
  args: argsOf({
    ...sources.databaseConfigs[0],
    spec: {
      ...sources.databaseConfigs[0].spec,
      backupCredentialsSecretRef: { name: "orders-db-backup" },
    },
  }),
}`,...D.parameters?.docs?.source}}},O.parameters={...O.parameters,docs:{...O.parameters?.docs,source:{originalSource:`{
  name: "Management Identity",
  args: argsOf(sources.managementAuthConfigs[0]),
}`,...O.parameters?.docs?.source}}},k.parameters={...k.parameters,docs:{...k.parameters?.docs,source:{originalSource:`{
  name: "Draft errors",
  args: {
    ...argsOf(objectStorage({ type: "S3", s3: { bucketName: "" } })),
    errors: [
      { path: "spec.s3.bucketName", message: "Enter the bucket name." },
      { path: "spec.s3.region", message: "Enter the region, or an endpoint." },
    ],
  },
}`,...k.parameters?.docs?.source}}}})))()}j();export{w as AzureWithWorkloadIdentity,E as DatabaseServer,D as DatabaseWithBackupCredentials,k as DraftErrors,T as ElasticsearchWithACaCertificate,C as GcsWithAKey,O as ManagementIdentity,S as S3WithAKeyPair,x as S3WithWorkloadIdentity,A as __namedExportsOrder,b as default};