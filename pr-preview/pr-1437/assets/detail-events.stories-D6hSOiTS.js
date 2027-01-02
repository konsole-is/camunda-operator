import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./event-list-DvSJZpxc.js";import{i,r}from"./fixtures-BSZSuEV5.js";var a,o,s,c;function l(){return(l=n((()=>{e(),r(),a=(n,e,t,r,a=`Normal`)=>({metadata:{name:`${t.name}.${n}`,uid:`${t.name}/${n}`},type:a,reason:n,note:e,eventTime:new Date(Date.parse(i)-r*6e4).toISOString(),regarding:{...t,namespace:`team-a`}}),o={title:`cluster/DetailEvents`,component:t,args:{now:i,showObject:!0}},s={name:`Events of the brokers`,args:{events:[a(`BackOff`,`Back-off restarting failed container zeebe`,{kind:`Pod`,name:`orders-zeebe-2`},3,`Warning`),a(`SuccessfulCreate`,`create Pod orders-zeebe-2 in StatefulSet orders-zeebe successful`,{kind:`StatefulSet`,name:`orders-zeebe`},14),a(`CreatedStatefulSet`,`Created StatefulSet 'orders-zeebe'`,{kind:`CamundaCluster`,name:`orders`},62)]}},c=[`EventsOfTheBrokers`],s.parameters={...s.parameters,docs:{...s.parameters?.docs,source:{originalSource:`{
  name: "Events of the brokers",
  args: {
    events: [
      event(
        "BackOff",
        "Back-off restarting failed container zeebe",
        { kind: "Pod", name: "orders-zeebe-2" },
        3,
        "Warning",
      ),
      event(
        "SuccessfulCreate",
        "create Pod orders-zeebe-2 in StatefulSet orders-zeebe successful",
        { kind: "StatefulSet", name: "orders-zeebe" },
        14,
      ),
      event(
        "CreatedStatefulSet",
        "Created StatefulSet 'orders-zeebe'",
        { kind: "CamundaCluster", name: "orders" },
        62,
      ),
    ],
  },
}`,...s.parameters?.docs?.source}}}})))()}l();export{s as EventsOfTheBrokers,c as __namedExportsOrder,o as default};