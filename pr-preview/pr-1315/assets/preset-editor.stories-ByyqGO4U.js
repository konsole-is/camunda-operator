import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{n as r,t as i}from"./fixtures-Buwfy0_U.js";import{o as a,r as o}from"./draft-CYOgURvS.js";import{n as s,t as c}from"./preset-editor-DxSztjAo.js";var l,u,d,f,p,m,h,g,_,v,y,b;function x(){return(x=e((()=>{n(),o(),i(),s(),t(),{expect:l,fn:u,within:d}=__STORYBOOK_MODULE_TEST__,f=r(),p=f.clusterPresets[0],m=f.elasticsearchPresets[0],h={title:`setup/presets/PresetEditor`,component:c,args:{kind:`CamundaClusterPreset`,draft:a(p),live:p.spec.cluster,secrets:{},secretsUnread:[],onDraft:u(),onErrors:u()}},g={name:`Cluster preset`},_={name:`Elasticsearch preset`,args:{kind:`ElasticsearchClusterPreset`,draft:a(m),live:m.spec.cluster},play:async({canvas:e})=>{let t=e.getByRole(`region`,{name:`Elasticsearch settings`});await l(d(t).getByRole(`group`,{name:`replicas`})).toBeVisible(),await l(e.getByRole(`list`,{name:`Merge rules of Elasticsearch`})).toBeVisible()}},v={name:`A missing Secret key`,args:{kind:`ElasticsearchClusterPreset`,draft:{description:``,body:{...m.spec.cluster,extraEnv:[{name:`S3_SECRET`,valueFrom:{secretKeyRef:{name:`snapshot-credentials`,key:`secret`}}}]}},secrets:{"team-a":[{name:`snapshot-credentials`,keys:[`secret`]}],"team-b":[{name:`snapshot-credentials`,keys:[`access`]}]}}},y={name:`Secrets not known`,args:{kind:`ElasticsearchClusterPreset`,draft:a(m),live:m.spec.cluster,secretsUnread:[`ElasticsearchCluster`]}},b=[`ClusterPreset`,`ElasticsearchPreset`,`AMissingSecretKey`,`SecretsNotKnown`],g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{ name: "Cluster preset" }`,...g.parameters?.docs?.source}}},_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
  name: "Elasticsearch preset",
  args: {
    kind: "ElasticsearchClusterPreset",
    draft: presetDraftOf(es),
    live: es.spec.cluster,
  },
  play: async ({ canvas }) => {
    const settings = canvas.getByRole("region", {
      name: "Elasticsearch settings",
    });
    await expect(
      within(settings).getByRole("group", { name: "replicas" }),
    ).toBeVisible();
    await expect(
      canvas.getByRole("list", { name: "Merge rules of Elasticsearch" }),
    ).toBeVisible();
  },
}`,..._.parameters?.docs?.source}}},v.parameters={...v.parameters,docs:{...v.parameters?.docs,source:{originalSource:`{
  name: "A missing Secret key",
  args: {
    kind: "ElasticsearchClusterPreset",
    draft: {
      description: "",
      body: {
        ...es.spec.cluster,
        extraEnv: [
          {
            name: "S3_SECRET",
            valueFrom: {
              secretKeyRef: { name: "snapshot-credentials", key: "secret" },
            },
          },
        ],
      },
    },
    secrets: {
      "team-a": [{ name: "snapshot-credentials", keys: ["secret"] }],
      "team-b": [{ name: "snapshot-credentials", keys: ["access"] }],
    },
  },
}`,...v.parameters?.docs?.source}}},y.parameters={...y.parameters,docs:{...y.parameters?.docs,source:{originalSource:`{
  name: "Secrets not known",
  args: {
    kind: "ElasticsearchClusterPreset",
    draft: presetDraftOf(es),
    live: es.spec.cluster,
    secretsUnread: ["ElasticsearchCluster"],
  },
}`,...y.parameters?.docs?.source}}}})))()}x();export{v as AMissingSecretKey,g as ClusterPreset,_ as ElasticsearchPreset,y as SecretsNotKnown,b as __namedExportsOrder,h as default};