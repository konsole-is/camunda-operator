import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./jsx-runtime-CndCZlyt.js";import{n as i,t as a}from"./section-cards-DEejpTBm.js";function o(e,t){let{choices:n,serverSize:r}=e;return!n||!r?e:{...e,choices:{...n,items:[...n.items,{name:A,specs:[{label:`State`,value:`Accepted`}]}]},serverSize:{...r,offers:{...r.offers,[t]:[...r.offers[t]??[],{name:j,size:{resources:{requests:{cpu:`8`,memory:`64Gi`}}}}]}}}}async function s(e){let t=f(e),n=t.getByRole(`group`,{name:`Class`}),r=t.getByRole(`group`,{name:`Server size`}),i=f(r).getByRole(`group`,{name:`Size offers of the class`});for(let[e,t]of[[n,n],[i,r]]){let n=e.querySelectorAll(`:scope > div > label`);await l(n.length).toBeGreaterThan(0);let r=t.getBoundingClientRect().right;for(let e of n)await l(e.getBoundingClientRect().right).toBeLessThanOrEqual(r),await l(e.scrollWidth).toBeLessThanOrEqual(e.clientWidth)}}var c,l,u,d,f,p,m,h,g,_,v,y,b,x,S,C,w,T,E,D,O,k,A,j,M,N,P;function F(){return(F=e((()=>{n(),c=r(),i(),t(),{expect:l,fn:u,userEvent:d,within:f}=__STORYBOOK_MODULE_TEST__,p={name:`backup-storage`,label:`Backup storage`,description:`Where the backups of the cluster go.`,selection:`One`,emptyOptionLabel:`No backups`,required:!1,options:[{registration:`aws-s3`,label:`New S3 bucket`,description:`A bucket for this cluster, deleted with the claim.`,isDefault:!1,parameters:[{name:`bucketName`,label:`Bucket name`,claimEditable:!1,summary:`team-orders-orders-backups`,note:`Named <namespace>-<claim>-backups`},{name:`retentionDays`,label:`Retention in days`,schema:{type:`integer`,minimum:1,maximum:365},claimEditable:!0,value:30}]},{registration:`existing-object-storage`,label:`Existing bucket`,description:`An ObjectStorageConfig of the namespace.`,isDefault:!0,parameters:[]}]},m={name:`connectors-permissions`,label:`Connectors permissions`,selection:`One`,emptyOptionLabel:`No cloud permissions`,required:!1,options:[{registration:`aws-connectors-role`,label:`Role for each cluster`,isDefault:!0,parameters:[{name:`policies`,label:`Policies`,schema:{type:`array`,items:{type:`string`}},claimEditable:!0,allowed:[{name:`sqs`,label:`SQS access`},{name:`s3`,label:`S3 read`},{name:`sns`,label:`SNS publish`}],value:[`s3`]},{name:`boundaryPolicies`,label:`Admin policies`,claimEditable:!1,summary:`3 policies`}]}]},h={title:`fleet/SectionCards`,component:a,args:{section:p,onChange:u()}},g={name:`Default and empty option`},_={name:`Required section`,args:{section:{...p,required:!0}}},v={name:`Allowed checkboxes`,args:{section:m}},y={name:`Allowed select`,args:{section:{...m,options:[{registration:`gcp-pubsub`,label:`Pub/Sub topics`,isDefault:!0,parameters:[{name:`access`,label:`Topic access`,schema:{type:`string`},claimEditable:!0,allowed:[{name:`publish`,label:`Publish to the team topics`},{name:`subscribe`,label:`Subscribe to the team topics`}]}]}]}}},b={name:`Map parameter`,args:{section:{...p,options:[{registration:`aws-s3`,label:`New S3 bucket`,description:`A bucket for this cluster, deleted with the claim.`,isDefault:!0,parameters:[{name:`tags`,label:`Bucket tags`,schema:{type:`object`,additionalProperties:{type:`string`}},claimEditable:!0,value:{team:`orders`,"cost-center":`4711`}}]}]}}},x={name:`Option that needs an input`,args:{section:{name:`volume-encryption`,label:`Volume encryption`,selection:`One`,emptyOptionLabel:`Unencrypted volumes`,required:!1,options:[{registration:`aws-ebs`,label:`Encrypted volumes`,isDefault:!1,disabledReason:`Needs an encryption key`,parameters:[]}]}}},S={name:`Elasticsearch preset cards`,args:{section:{name:`secondary-storage`,label:`Secondary storage`,selection:`One`,required:!0,options:[{registration:`elasticsearch`,label:`New Elasticsearch`,isDefault:!0,parameters:[{name:`preset`,label:`Preset`,claimEditable:!0,value:`small`}],choices:{parameter:`preset`,items:[{name:`small`,specs:[{label:`Version`,value:`8.19`},{label:`Nodes`,value:`1`},{label:`Memory`,value:`2 GiB`}]},{name:`large`,specs:[{label:`Version`,value:`8.19`},{label:`Nodes`,value:`3`},{label:`Memory`,value:`8 GiB`}]}]}},{registration:`existing-search`,label:`Existing storage`,isDefault:!1,parameters:[]}]}}},C={name:`Parameter rules`,args:{section:{name:`team-storage`,label:`Team storage`,selection:`One`,required:!0,options:[{registration:`team-bucket`,label:`Team bucket`,description:`A bucket that the team shares.`,isDefault:!0,schema:{type:`object`,"x-kubernetes-validations":[{rule:`self.minSizeGi <= self.maxSizeGi`,message:`The minimum size must not be above the maximum size`}]},parameters:[{name:`name`,label:`Bucket name`,schema:{type:`string`,"x-kubernetes-validations":[{rule:`self.startsWith('team-')`,message:`The name must start with team-`}]},claimEditable:!0,value:`team-orders`},{name:`maxSizeGi`,label:`Maximum size in GiB`,schema:{type:`integer`,"x-kubernetes-validations":[{rule:`self % 10 == 0`}]},claimEditable:!0,value:50},{name:`minSizeGi`,label:`Minimum size in GiB`,schema:{type:`integer`},claimEditable:!0,value:10}]}]}}},w={name:`Required parameter over an inherited value`,args:{section:{...p,options:[{registration:`aws-s3`,label:`New S3 bucket`,description:`A bucket for this cluster, deleted with the claim.`,isDefault:!0,parameters:[{name:`owner`,label:`Owner`,schema:{type:`string`},required:!0,claimEditable:!0,value:`platform-team`}]}]}},play:async({canvasElement:e})=>{let t=f(e);await d.clear(t.getByRole(`textbox`,{name:`Owner`})),await l(t.getByText(`No value. The inherited value applies.`)).toBeVisible()}},T={registration:`database-server`,label:`New PostgreSQL server`,isDefault:!0,parameters:[{name:`class`,label:`Class`,claimEditable:!0},{name:`size`,label:`Size`,claimEditable:!1,summary:`2 fields`},{name:`storageSize`,label:`Storage size`,claimEditable:!1,summary:`20Gi`},{name:`overrides`,label:`Overrides`,schema:{type:`object`},claimEditable:!0}],choices:{parameter:`class`,items:[{name:`cloudnative-pg`,specs:[{label:`Controller`,value:`camunda.io/cloudnative-pg`},{label:`State`,value:`Accepted`}]},{name:`other`,specs:[{label:`Controller`,value:`example.com/other`}]},{name:`managed`,specs:[{label:`Controller`,value:`example.com/managed-postgres`},{label:`State`,value:`No controller accepted the class`}]},{name:`aws`,specs:[{label:`Controller`,value:`example.com/rds`}]}]},serverSize:{parameter:`overrides`,classParameter:`class`,retention:!0,environment:{size:{resources:{requests:{cpu:`2`,memory:`4Gi`}}},storageSize:`20Gi`},covers:[`size`,`storageSize`],offers:{"cloudnative-pg":[{name:`small`,description:`For development.`,size:{resources:{requests:{cpu:`1`,memory:`2Gi`}}}},{name:`large`,description:`For production.`,size:{resources:{requests:{cpu:`4`,memory:`16Gi`}}}},{name:`broken`,size:{resources:{requests:{cpu:`2`},limits:{cpu:`1`}}}}],other:[{name:`medium`,size:{resources:{requests:{cpu:`2`,memory:`8Gi`}}}}],managed:[],aws:[{name:`db`,size:{instanceClass:`db.t4g.medium`}}]}}},E={name:`Database server class and size`,args:{section:{name:`secondary-storage`,label:`Secondary storage`,selection:`One`,required:!0,options:[T]},defaultValue:[{section:`secondary-storage`,registration:`database-server`,parameters:{class:`cloudnative-pg`}}]}},D={name:`Database server class without size offers`,args:{section:{name:`secondary-storage`,label:`Secondary storage`,selection:`One`,required:!0,options:[T]},defaultValue:[{section:`secondary-storage`,registration:`database-server`,parameters:{class:`managed`}}]}},O={registration:`search-server`,label:`New search server`,isDefault:!0,parameters:[{name:`class`,label:`Class`,claimEditable:!0},{name:`engine`,label:`Engine`,claimEditable:!1,summary:`elasticsearch`},{name:`overrides`,label:`Overrides`,schema:{type:`object`},claimEditable:!0}],choices:{parameter:`class`,items:[{name:`eck`,specs:[{label:`Controller`,value:`camunda.io/eck`},{label:`State`,value:`Accepted`}]},{name:`search-small`,specs:[{label:`Controller`,value:`camunda.io/eck`},{label:`State`,value:`Accepted`}]}]},serverSize:{parameter:`overrides`,classParameter:`class`,retention:!1,environment:{},covers:[`size`,`instances`,`storageSize`],offers:{eck:[],"search-small":[{name:`small`,size:{resources:{requests:{cpu:`500m`,memory:`1Gi`}}}}]}}},k=e=>(0,c.jsx)(`div`,{style:{maxWidth:680},children:(0,c.jsx)(e,{})}),A=`production.search.europe.platform.example.com`,j=`productionmemoryoptimizedextralarge`,M={name:`Search server classes in a column`,decorators:[k],args:{section:{name:`secondary-storage`,label:`Secondary storage`,selection:`One`,required:!0,options:[o(O,`search-small`)]},defaultValue:[{section:`secondary-storage`,registration:`search-server`,parameters:{class:`search-small`}}]},play:({canvasElement:e})=>s(e)},N={name:`Database server classes in a column`,decorators:[k],args:{section:{name:`secondary-storage`,label:`Secondary storage`,selection:`One`,required:!0,options:[o(T,`cloudnative-pg`)]},defaultValue:[{section:`secondary-storage`,registration:`database-server`,parameters:{class:`cloudnative-pg`}}]},play:({canvasElement:e})=>s(e)},P=[`DefaultAndEmptyOption`,`RequiredSection`,`AllowedCheckboxes`,`AllowedSelect`,`MapParameter`,`OptionThatNeedsAnInput`,`ElasticsearchPresetCards`,`ParameterRules`,`RequiredParameterOverInherited`,`DatabaseServerClassAndSize`,`DatabaseServerClassWithoutSizeOffers`,`SearchServerClassesInAColumn`,`DatabaseServerClassesInAColumn`],g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{
  name: "Default and empty option",
}`,...g.parameters?.docs?.source}}},_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
  name: "Required section",
  args: { section: { ...backupStorage, required: true } },
}`,..._.parameters?.docs?.source}}},v.parameters={...v.parameters,docs:{...v.parameters?.docs,source:{originalSource:`{
  name: "Allowed checkboxes",
  args: { section: connectorsPermissions },
}`,...v.parameters?.docs?.source}}},y.parameters={...y.parameters,docs:{...y.parameters?.docs,source:{originalSource:`{
  name: "Allowed select",
  args: {
    section: {
      ...connectorsPermissions,
      options: [
        {
          registration: "gcp-pubsub",
          label: "Pub/Sub topics",
          isDefault: true,
          parameters: [
            {
              name: "access",
              label: "Topic access",
              schema: { type: "string" },
              claimEditable: true,
              allowed: [
                { name: "publish", label: "Publish to the team topics" },
                { name: "subscribe", label: "Subscribe to the team topics" },
              ],
            },
          ],
        },
      ],
    },
  },
}`,...y.parameters?.docs?.source}}},b.parameters={...b.parameters,docs:{...b.parameters?.docs,source:{originalSource:`{
  name: "Map parameter",
  args: {
    section: {
      ...backupStorage,
      options: [
        {
          registration: "aws-s3",
          label: "New S3 bucket",
          description: "A bucket for this cluster, deleted with the claim.",
          isDefault: true,
          parameters: [
            {
              name: "tags",
              label: "Bucket tags",
              schema: {
                type: "object",
                additionalProperties: { type: "string" },
              },
              claimEditable: true,
              value: { team: "orders", "cost-center": "4711" },
            },
          ],
        },
      ],
    },
  },
}`,...b.parameters?.docs?.source}}},x.parameters={...x.parameters,docs:{...x.parameters?.docs,source:{originalSource:`{
  name: "Option that needs an input",
  args: {
    section: {
      name: "volume-encryption",
      label: "Volume encryption",
      selection: "One",
      emptyOptionLabel: "Unencrypted volumes",
      required: false,
      options: [
        {
          registration: "aws-ebs",
          label: "Encrypted volumes",
          isDefault: false,
          disabledReason: "Needs an encryption key",
          parameters: [],
        },
      ],
    },
  },
}`,...x.parameters?.docs?.source}}},S.parameters={...S.parameters,docs:{...S.parameters?.docs,source:{originalSource:`{
  name: "Elasticsearch preset cards",
  args: {
    section: {
      name: "secondary-storage",
      label: "Secondary storage",
      selection: "One",
      required: true,
      options: [
        {
          registration: "elasticsearch",
          label: "New Elasticsearch",
          isDefault: true,
          parameters: [
            {
              name: "preset",
              label: "Preset",
              claimEditable: true,
              value: "small",
            },
          ],
          choices: {
            parameter: "preset",
            items: [
              {
                name: "small",
                specs: [
                  { label: "Version", value: "8.19" },
                  { label: "Nodes", value: "1" },
                  { label: "Memory", value: "2 GiB" },
                ],
              },
              {
                name: "large",
                specs: [
                  { label: "Version", value: "8.19" },
                  { label: "Nodes", value: "3" },
                  { label: "Memory", value: "8 GiB" },
                ],
              },
            ],
          },
        },
        {
          registration: "existing-search",
          label: "Existing storage",
          isDefault: false,
          parameters: [],
        },
      ],
    },
  },
}`,...S.parameters?.docs?.source}}},C.parameters={...C.parameters,docs:{...C.parameters?.docs,source:{originalSource:`{
  name: "Parameter rules",
  args: {
    section: {
      name: "team-storage",
      label: "Team storage",
      selection: "One",
      required: true,
      options: [
        {
          registration: "team-bucket",
          label: "Team bucket",
          description: "A bucket that the team shares.",
          isDefault: true,
          schema: {
            type: "object",
            "x-kubernetes-validations": [
              {
                rule: "self.minSizeGi <= self.maxSizeGi",
                message: "The minimum size must not be above the maximum size",
              },
            ],
          },
          parameters: [
            {
              name: "name",
              label: "Bucket name",
              schema: {
                type: "string",
                "x-kubernetes-validations": [
                  {
                    rule: "self.startsWith('team-')",
                    message: "The name must start with team-",
                  },
                ],
              },
              claimEditable: true,
              value: "team-orders",
            },
            {
              name: "maxSizeGi",
              label: "Maximum size in GiB",
              schema: {
                type: "integer",
                "x-kubernetes-validations": [{ rule: "self % 10 == 0" }],
              },
              claimEditable: true,
              value: 50,
            },
            {
              name: "minSizeGi",
              label: "Minimum size in GiB",
              schema: { type: "integer" },
              claimEditable: true,
              value: 10,
            },
          ],
        },
      ],
    },
  },
}`,...C.parameters?.docs?.source}}},w.parameters={...w.parameters,docs:{...w.parameters?.docs,source:{originalSource:`{
  name: "Required parameter over an inherited value",
  args: {
    section: {
      ...backupStorage,
      options: [
        {
          registration: "aws-s3",
          label: "New S3 bucket",
          description: "A bucket for this cluster, deleted with the claim.",
          isDefault: true,
          parameters: [
            {
              name: "owner",
              label: "Owner",
              schema: { type: "string" },
              required: true,
              claimEditable: true,
              value: "platform-team",
            },
          ],
        },
      ],
    },
  },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.clear(canvas.getByRole("textbox", { name: "Owner" }));
    await expect(
      canvas.getByText("No value. The inherited value applies."),
    ).toBeVisible();
  },
}`,...w.parameters?.docs?.source}}},E.parameters={...E.parameters,docs:{...E.parameters?.docs,source:{originalSource:`{
  name: "Database server class and size",
  args: {
    section: {
      name: "secondary-storage",
      label: "Secondary storage",
      selection: "One",
      required: true,
      options: [databaseServer],
    },
    defaultValue: [
      {
        section: "secondary-storage",
        registration: "database-server",
        parameters: { class: "cloudnative-pg" },
      },
    ],
  },
}`,...E.parameters?.docs?.source}}},D.parameters={...D.parameters,docs:{...D.parameters?.docs,source:{originalSource:`{
  name: "Database server class without size offers",
  args: {
    section: {
      name: "secondary-storage",
      label: "Secondary storage",
      selection: "One",
      required: true,
      options: [databaseServer],
    },
    defaultValue: [
      {
        section: "secondary-storage",
        registration: "database-server",
        parameters: { class: "managed" },
      },
    ],
  },
}`,...D.parameters?.docs?.source}}},M.parameters={...M.parameters,docs:{...M.parameters?.docs,source:{originalSource:`{
  name: "Search server classes in a column",
  decorators: [optionColumn],
  args: {
    section: {
      name: "secondary-storage",
      label: "Secondary storage",
      selection: "One",
      required: true,
      options: [withLongNames(searchServer, "search-small")],
    },
    defaultValue: [
      {
        section: "secondary-storage",
        registration: "search-server",
        parameters: { class: "search-small" },
      },
    ],
  },
  play: ({ canvasElement }) => expectCardsKeepTheirText(canvasElement),
}`,...M.parameters?.docs?.source}}},N.parameters={...N.parameters,docs:{...N.parameters?.docs,source:{originalSource:`{
  name: "Database server classes in a column",
  decorators: [optionColumn],
  args: {
    section: {
      name: "secondary-storage",
      label: "Secondary storage",
      selection: "One",
      required: true,
      options: [withLongNames(databaseServer, "cloudnative-pg")],
    },
    defaultValue: [
      {
        section: "secondary-storage",
        registration: "database-server",
        parameters: { class: "cloudnative-pg" },
      },
    ],
  },
  play: ({ canvasElement }) => expectCardsKeepTheirText(canvasElement),
}`,...N.parameters?.docs?.source}}}})))()}F();export{v as AllowedCheckboxes,y as AllowedSelect,E as DatabaseServerClassAndSize,D as DatabaseServerClassWithoutSizeOffers,N as DatabaseServerClassesInAColumn,g as DefaultAndEmptyOption,S as ElasticsearchPresetCards,b as MapParameter,x as OptionThatNeedsAnInput,C as ParameterRules,w as RequiredParameterOverInherited,_ as RequiredSection,M as SearchServerClassesInAColumn,P as __namedExportsOrder,h as default};