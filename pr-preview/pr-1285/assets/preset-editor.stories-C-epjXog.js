import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./fixtures-B8lgrJ2n.js";import{o as r,r as i}from"./draft-BQTHptfE.js";import{n as a,t as o}from"./preset-editor-DCQtXxg1.js";var s,c,l,u,d,f,p,m,h,g,_,v;function y(){return(y=e((()=>{i(),n(),a(),{expect:s,fn:c,within:l}=__STORYBOOK_MODULE_TEST__,u=t(),d=u.clusterPresets[0],f=u.elasticsearchPresets[0],p={title:`setup/presets/PresetEditor`,component:o,args:{kind:`CamundaClusterPreset`,draft:r(d),live:d.spec.cluster,secrets:{},secretsUnread:[],onDraft:c(),onErrors:c()}},m={name:`Cluster preset`},h={name:`Elasticsearch preset`,args:{kind:`ElasticsearchClusterPreset`,draft:r(f),live:f.spec.cluster},play:async({canvas:e})=>{let t=e.getByRole(`region`,{name:`Elasticsearch settings`});await s(l(t).getByRole(`group`,{name:`replicas`})).toBeVisible(),await s(e.getByRole(`list`,{name:`Merge rules of Elasticsearch`})).toBeVisible()}},g={name:`A missing Secret key`,args:{kind:`ElasticsearchClusterPreset`,draft:{description:``,body:{...f.spec.cluster,extraEnv:[{name:`S3_SECRET`,valueFrom:{secretKeyRef:{name:`snapshot-credentials`,key:`secret`}}}]}},secrets:{"team-a":[{name:`snapshot-credentials`,keys:[`secret`]}],"team-b":[{name:`snapshot-credentials`,keys:[`access`]}]}}},_={name:`Secrets not known`,args:{kind:`ElasticsearchClusterPreset`,draft:r(f),live:f.spec.cluster,secretsUnread:[`ElasticsearchCluster`]}},v=[`ClusterPreset`,`ElasticsearchPreset`,`AMissingSecretKey`,`SecretsNotKnown`],m.parameters={...m.parameters,docs:{...m.parameters?.docs,source:{originalSource:`{
  name: "Cluster preset"
}`,...m.parameters?.docs?.source}}},h.parameters={...h.parameters,docs:{...h.parameters?.docs,source:{originalSource:`{
  name: "Elasticsearch preset",
  args: {
    kind: "ElasticsearchClusterPreset",
    draft: presetDraftOf(es),
    live: es.spec.cluster
  },
  play: async ({
    canvas
  }) => {
    const settings = canvas.getByRole("region", {
      name: "Elasticsearch settings"
    });
    await expect(within(settings).getByRole("group", {
      name: "replicas"
    })).toBeVisible();
    await expect(canvas.getByRole("list", {
      name: "Merge rules of Elasticsearch"
    })).toBeVisible();
  }
}`,...h.parameters?.docs?.source}}},g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{
  name: "A missing Secret key",
  args: {
    kind: "ElasticsearchClusterPreset",
    draft: {
      description: "",
      body: {
        ...es.spec.cluster,
        extraEnv: [{
          name: "S3_SECRET",
          valueFrom: {
            secretKeyRef: {
              name: "snapshot-credentials",
              key: "secret"
            }
          }
        }]
      }
    },
    secrets: {
      "team-a": [{
        name: "snapshot-credentials",
        keys: ["secret"]
      }],
      "team-b": [{
        name: "snapshot-credentials",
        keys: ["access"]
      }]
    }
  }
}`,...g.parameters?.docs?.source}}},_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
  name: "Secrets not known",
  args: {
    kind: "ElasticsearchClusterPreset",
    draft: presetDraftOf(es),
    live: es.spec.cluster,
    secretsUnread: ["ElasticsearchCluster"]
  }
}`,..._.parameters?.docs?.source}}}})))()}y();export{g as AMissingSecretKey,m as ClusterPreset,h as ElasticsearchPreset,_ as SecretsNotKnown,v as __namedExportsOrder,p as default};