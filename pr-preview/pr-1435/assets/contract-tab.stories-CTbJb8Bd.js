import{n}from"./rolldown-runtime-BFuRBzZv.js";import{i,l,o}from"./fixtures-DhLR75Ep.js";import{i as s,n as a,r,t}from"./contract-tab-Cg9AXDy0.js";var c,e,u,d,f,p,m;function h(){return(h=n((()=>{s(),a(),i(),c=l(),e=c.registrations.find(n=>n.metadata.name===`search-server`),u={title:`setup/plugins/ContractTab`,component:t,args:{contract:r(e,c.sections,[])}},d={name:`Built-in search server`},f={name:`Required input with formats`,args:{contract:r(o(`aws-s3`,{sections:[`backup-storage`],inputs:[{name:`kmsKeyArn`,from:`encryption-key/keyArn`,formats:[`aws-kms-arn`],required:!0},{name:`principal`,from:`cloud-identity/roleArn`}],outputs:[{key:`objectStorageConfig`,description:`The name of the ObjectStorageConfig of the bucket.`},{key:`bucketArn`,format:`aws-s3-arn`}]}),c.sections,[])}},p={name:`Delete only`,args:{contract:r(o(`rustfs`,{sections:[`backup-storage`,`removed-section`],deletionPolicies:[`Delete`]}),c.sections,[])}},m=[`BuiltInSearchServer`,`RequiredInput`,`DeleteOnly`],d.parameters={...d.parameters,docs:{...d.parameters?.docs,source:{originalSource:`{ name: "Built-in search server" }`,...d.parameters?.docs?.source}}},f.parameters={...f.parameters,docs:{...f.parameters?.docs,source:{originalSource:`{
  name: "Required input with formats",
  args: {
    contract: contractOf(
      pluginRegistration("aws-s3", {
        sections: ["backup-storage"],
        inputs: [
          {
            name: "kmsKeyArn",
            from: "encryption-key/keyArn",
            formats: ["aws-kms-arn"],
            required: true,
          },
          { name: "principal", from: "cloud-identity/roleArn" },
        ],
        outputs: [
          {
            key: "objectStorageConfig",
            description: "The name of the ObjectStorageConfig of the bucket.",
          },
          { key: "bucketArn", format: "aws-s3-arn" },
        ],
      }),
      sources.sections,
      [],
    ),
  },
}`,...f.parameters?.docs?.source}}},p.parameters={...p.parameters,docs:{...p.parameters?.docs,source:{originalSource:`{
  name: "Delete only",
  args: {
    contract: contractOf(
      pluginRegistration("rustfs", {
        sections: ["backup-storage", "removed-section"],
        deletionPolicies: ["Delete"],
      }),
      sources.sections,
      [],
    ),
  },
}`,...p.parameters?.docs?.source}}}})))()}h();export{d as BuiltInSearchServer,p as DeleteOnly,f as RequiredInput,m as __namedExportsOrder,u as default};