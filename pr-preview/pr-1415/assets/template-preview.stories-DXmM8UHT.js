import{n}from"./rolldown-runtime-BFuRBzZv.js";import{f,n as e,p,r,t}from"./preview-CLaiv4bz.js";import{i,n as s,r as c,t as l}from"./template-preview-_Rt-gf4G.js";import{n as u,r as d}from"./fixtures-Byzo8hdv.js";var a,o,m,h,g,_,v;function y(){return(y=n((()=>{c(),f(),u(),e(),s(),a=d(),o=a.environments[0],m=a.registrations.find(n=>n.metadata.name===`aws-connectors-role`),h=a.sections.find(n=>n.metadata.name===`connectors-permissions`),g={title:`setup/environments/TemplatePreview`,component:l},_={name:`Inline policy`,args:{claims:r(a,`production`,`aws-connectors-role`),empty:t(a,`production`),render:n=>p(o.spec.parameters?.[`aws-connectors-role`]?.inlinePolicy?.value,i({claim:n,section:h,registration:m,environment:o,registrations:a.registrations,requests:a.requests}),`parameter`)}},v=[`InlinePolicy`],_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
  name: "Inline policy",
  args: {
    claims: previewClaims(sources, "production", "aws-connectors-role"),
    empty: emptyPreviewText(sources, "production"),
    render: (claim) =>
      renderJSON(
        production.spec.parameters?.["aws-connectors-role"]?.inlinePolicy
          ?.value,
        templateData({
          claim,
          section: permissions,
          registration: role,
          environment: production,
          registrations: sources.registrations,
          requests: sources.requests,
        }),
        "parameter",
      ),
  },
}`,..._.parameters?.docs?.source}}}})))()}y();export{_ as InlinePolicy,v as __namedExportsOrder,g as default};