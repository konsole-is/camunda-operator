import{n}from"./rolldown-runtime-BFuRBzZv.js";import{c,i,o,t}from"./fixtures-DhLR75Ep.js";import{n as a,t as r}from"./health-tab-BSEQYre6.js";var s,e,l,u,d;function f(){return(f=n((()=>{i(),a(),s={title:`setup/plugins/HealthTab`,component:r,args:{registration:o(`aws-kms`,{},[t(`Accepted`,`True`,`Healthy`,`All checks passed`),t(`Ready`,`True`,`Healthy`,`The controller can assume its role`)]),events:[c(`aws-kms`,`Normal`,`Accepted`,`The registration is accepted`)],unread:[],now:`2026-11-13T09:00:00Z`}},e={name:`Healthy`},l={name:`Not ready with a warning event`,args:{registration:o(`aws-kms`,{},[t(`Accepted`,`True`,`Healthy`,`All checks passed`),t(`Ready`,`False`,`CredentialsInvalid`,`The controller cannot assume the role arn:aws:iam::123456789012:role/cpo-aws-kms`)]),events:[c(`aws-kms`,`Warning`,`CredentialsInvalid`,`The controller cannot assume its role`)]}},u={name:`No events`,args:{events:[]}},d=[`Healthy`,`NotReady`,`NoEvents`],e.parameters={...e.parameters,docs:{...e.parameters?.docs,source:{originalSource:`{ name: "Healthy" }`,...e.parameters?.docs?.source}}},l.parameters={...l.parameters,docs:{...l.parameters?.docs,source:{originalSource:`{
  name: "Not ready with a warning event",
  args: {
    registration: pluginRegistration("aws-kms", {}, [
      condition("Accepted", "True", "Healthy", "All checks passed"),
      condition(
        "Ready",
        "False",
        "CredentialsInvalid",
        "The controller cannot assume the role arn:aws:iam::123456789012:role/cpo-aws-kms",
      ),
    ]),
    events: [
      registrationEvent(
        "aws-kms",
        "Warning",
        "CredentialsInvalid",
        "The controller cannot assume its role",
      ),
    ],
  },
}`,...l.parameters?.docs?.source}}},u.parameters={...u.parameters,docs:{...u.parameters?.docs,source:{originalSource:`{ name: "No events", args: { events: [] } }`,...u.parameters?.docs?.source}}}})))()}f();export{e as Healthy,u as NoEvents,l as NotReady,d as __namedExportsOrder,s as default};