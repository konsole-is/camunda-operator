import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./react-DZrhAQ_7.js";import{t as i}from"./jsx-runtime-CndCZlyt.js";import{n as a,t as o}from"./detail-metrics-CVykb-t2.js";import{a as s,r as c,s as l,t as u}from"./fixtures-Dr1JTW37.js";function d(e,t){return u.map((n,r)=>({name:n.metadata.name,points:Array.from({length:30},(n,i)=>[g+i*12e4,e*(1+r*.15)+t*Math.sin((i+r*3)/4)])}))}function f(e){let[t,n]=(0,m.useState)(e.range);return(0,p.jsx)(o,{...e,range:t,onRange:t=>{e.onRange?.(t),n(t)}})}var p,m,h,g,_,v,y,b,x,S,C,w,T,E;function D(){return(D=e((()=>{n(),p=i(),m=r(),a(),c(),t(),{fn:h}=__STORYBOOK_MODULE_TEST__,g=Date.parse(`2026-10-30T11:00:00Z`),_=1024**3,v=[l(`orders-zeebe-0`,.8,2.6),l(`orders-zeebe-1`,1.1,3.1),l(`orders-zeebe-2`,.4,1.4)].map(e=>({...e,cpu:{...e.cpu,requestCores:1},memory:{...e.memory,requestBytes:2*_}})),y=[{label:`CPU`,unit:`cores`,source:``,series:d(.8,.2)},{label:`Disk used`,unit:`bytes`,source:``,series:d(12*_,.4*_).map(e=>({...e,name:`data-${e.name}`}))},{label:`Process instances activated`,unit:`instances/s`,source:``,series:d(40,12)}],b={title:`cluster/DetailMetrics`,component:o,args:{pods:u,usage:v,range:`1h`,onRange:h()},render:e=>(0,p.jsx)(f,{...e},e.range)},x={name:`Charts of the brokers`,args:{charts:{prometheus:`answered`,charts:y,errors:[]}}},S={name:`Prometheus not configured`,args:{charts:{prometheus:`notConfigured`}}},C={name:`No Camunda charts for the version`,args:{charts:{prometheus:`answered`,charts:y.slice(0,2),errors:[],hiddenForVersion:{version:`8.10.0`}}}},w={name:`No metrics server`,args:{usage:`unavailable`,charts:{prometheus:`answered`,charts:y.slice(0,1),errors:[]},range:`6h`}},T={name:`A request query that does not render`,args:{pods:[s(`rustfs-0`,`pool-a-1`)],usage:[l(`rustfs-0`,.2,.6)],charts:{prometheus:`answered`,charts:[{label:`Requests`,unit:`req/s`,source:`rustfs-bucket`,declaredBy:`Bucket on RustFS`,series:d(120,30).slice(0,1).map(e=>({...e,name:`rustfs-0`}))}],errors:[{label:`Latency`,declaredBy:`Bucket on RustFS`,error:`output "bucket" has no value`}]}}},E=[`ChartsOfTheBrokers`,`PrometheusNotConfigured`,`NoCamundaChartsForTheVersion`,`NoMetricsServer`,`ARequestQueryThatDoesNotRender`],x.parameters={...x.parameters,docs:{...x.parameters?.docs,source:{originalSource:`{
  name: "Charts of the brokers",
  args: {
    charts: { prometheus: "answered", charts: brokerCharts, errors: [] },
  },
}`,...x.parameters?.docs?.source}}},S.parameters={...S.parameters,docs:{...S.parameters?.docs,source:{originalSource:`{
  name: "Prometheus not configured",
  args: { charts: { prometheus: "notConfigured" } },
}`,...S.parameters?.docs?.source}}},C.parameters={...C.parameters,docs:{...C.parameters?.docs,source:{originalSource:`{
  name: "No Camunda charts for the version",
  args: {
    charts: {
      prometheus: "answered",
      charts: brokerCharts.slice(0, 2),
      errors: [],
      hiddenForVersion: { version: "8.10.0" },
    },
  },
}`,...C.parameters?.docs?.source}}},w.parameters={...w.parameters,docs:{...w.parameters?.docs,source:{originalSource:`{
  name: "No metrics server",
  args: {
    usage: "unavailable",
    charts: {
      prometheus: "answered",
      charts: brokerCharts.slice(0, 1),
      errors: [],
    },
    range: "6h",
  },
}`,...w.parameters?.docs?.source}}},T.parameters={...T.parameters,docs:{...T.parameters?.docs,source:{originalSource:`{
  name: "A request query that does not render",
  args: {
    pods: [pod("rustfs-0", "pool-a-1")],
    usage: [usage("rustfs-0", 0.2, 0.6)],
    charts: {
      prometheus: "answered",
      charts: [
        {
          label: "Requests",
          unit: "req/s",
          source: "rustfs-bucket",
          declaredBy: "Bucket on RustFS",
          series: sine(120, 30)
            .slice(0, 1)
            .map((s) => ({ ...s, name: "rustfs-0" })),
        },
      ],
      errors: [
        {
          label: "Latency",
          declaredBy: "Bucket on RustFS",
          error: 'output "bucket" has no value',
        },
      ],
    },
  },
}`,...T.parameters?.docs?.source}}}})))()}D();export{T as ARequestQueryThatDoesNotRender,x as ChartsOfTheBrokers,C as NoCamundaChartsForTheVersion,w as NoMetricsServer,S as PrometheusNotConfigured,E as __namedExportsOrder,b as default};