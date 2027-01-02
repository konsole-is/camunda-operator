import{n as e}from"./rolldown-runtime-BFuRBzZv.js";import{n,t}from"./runtime-C8xLgfVL.js";import{t as l}from"./react-CZ2p1054.js";import{t as i}from"./jsx-runtime-CGaD2xCj.js";import{r,t as o}from"./detail-metrics-BLjPX3ox.js";import{a,r as c,s,t as u}from"./fixtures-BSZSuEV5.js";function d(e,n){return u.map((t,l)=>({name:t.metadata.name,points:Array.from({length:30},(t,i)=>[g+i*12e4,e*(1+l*.15)+n*Math.sin((i+l*3)/4)])}))}function f(e){let[n,t]=(0,m.useState)(e.range);return(0,p.jsx)(o,{...e,range:n,onRange:n=>{e.onRange?.(n),t(n)}})}var p,m,h,g,_,v,y,b,x,S,C,w,T,E,D,O,k,A,j,M;function N(){return(N=e((()=>{t(),p=i(),m=l(),r(),c(),n(),{fn:h}=__STORYBOOK_MODULE_TEST__,g=Date.parse(`2026-10-30T11:00:00Z`),_=1024**3,v=[s(`orders-zeebe-0`,.8,2.6),s(`orders-zeebe-1`,1.1,3.1),s(`orders-zeebe-2`,.4,1.4)].map(e=>({...e,cpu:{...e.cpu,requestCores:1},memory:{...e.memory,requestBytes:2*_}})),y=[{label:`CPU`,unit:`cores`,source:``,series:d(.8,.2)},{label:`Memory`,unit:`bytes`,source:``,series:d(2*_,.4*_)},{label:`Process instances activated`,unit:`instances/s`,source:``,series:d(40,12)}],b={start:g,end:g+36e5,stepSeconds:30},x=[1,2,3].map(e=>({name:`Partition ${e}`,points:Array.from({length:121},(n,t)=>[g+t*3e4,e*2+Math.sin(t/5)+(e===2?Math.max(0,t-100)*2:0)])})),S={label:`Records processed`,unit:`records/s`,source:``,series:d(360,40)},C={title:`cluster/DetailMetrics`,component:o,args:{pods:u,usage:v,range:`1h`,onRange:h()},render:e=>(0,p.jsx)(f,{...e},e.range)},w={name:`Charts of the brokers`,args:{charts:{prometheus:`answered`,charts:[...y,S,{label:`Requests dropped by backpressure`,unit:`requests/s`,source:``,series:d(2,2)},{label:`Partition health`,source:``,series:d(1,0).slice(0,1)}],errors:[],volumeCapacity:{backend:`Brokers`,shared:!1,window:b,volumes:u.map((e,n)=>{let t=[74,95,48][n],l=e=>Array.from({length:121},(n,l)=>{let i=t-(120-l)/80;return[g+l*3e4,(e?100-i:i)*_]}).filter((e,t)=>n!==1||t<53||t>71);return{name:`data-`+e.metadata.name,capacity:100*_,used:l(!1),free:l(!0)}})},exporterLag:{window:b,series:x}}}},T={name:`Gaps in exporter lag`,args:{charts:{prometheus:`answered`,charts:[S],errors:[],exporterLag:{window:b,series:x.map(({name:e,points:n},t)=>({name:e,points:n.filter((e,n)=>n<40||n>65&&(t!==0||n<100))}))}}}},E={name:`No lag samples`,args:{charts:{prometheus:`answered`,charts:y.slice(0,2),errors:[],hiddenForVersion:{version:`8.10.0`},exporterLag:{window:b,series:[]}}}},D={name:`Exporter lag unavailable`,args:{charts:{prometheus:`answered`,charts:[S],errors:[],exporterLag:{window:b,series:`unavailable`}}}},O={name:`Prometheus not configured`,args:{charts:{prometheus:`notConfigured`}}},k={name:`No Camunda charts for the version`,args:{charts:{prometheus:`answered`,charts:y.slice(0,2),errors:[],hiddenForVersion:{version:`8.11.0`}}}},A={name:`No metrics server`,args:{usage:`unavailable`,charts:{prometheus:`answered`,charts:y.slice(0,1),errors:[]},range:`6h`}},j={name:`A request query that does not render`,args:{pods:[a(`rustfs-0`,`pool-a-1`)],usage:[s(`rustfs-0`,.2,.6)],charts:{prometheus:`answered`,charts:[{label:`Requests`,unit:`req/s`,source:`rustfs-bucket`,declaredBy:`Bucket on RustFS`,series:d(120,30).slice(0,1).map(e=>({...e,name:`rustfs-0`}))}],errors:[{label:`Latency`,declaredBy:`Bucket on RustFS`,error:`output "bucket" has no value`}]}}},M=[`ChartsOfTheBrokers`,`GapsInExporterLag`,`NoLagSamples`,`ExporterLagUnavailable`,`PrometheusNotConfigured`,`NoCamundaChartsForTheVersion`,`NoMetricsServer`,`ARequestQueryThatDoesNotRender`],w.parameters={...w.parameters,docs:{...w.parameters?.docs,source:{originalSource:`{
  name: "Charts of the brokers",
  args: {
    charts: {
      prometheus: "answered",
      charts: [
        ...brokerCharts,
        throughput,
        {
          label: "Requests dropped by backpressure",
          unit: "requests/s",
          source: "",
          series: sine(2, 2),
        },
        {
          label: "Partition health",
          source: "",
          series: sine(1, 0).slice(0, 1),
        },
      ],
      errors: [],
      volumeCapacity: {
        backend: "Brokers",
        shared: false,
        window: lagWindow,
        volumes: brokers.map((broker, index) => {
          const used = [74, 95, 48][index];
          const points = (free: boolean): Series["points"] =>
            Array.from({ length: 121 }, (_, i): [number, number] => {
              const amount = used - (120 - i) / 80;
              return [start + i * 30_000, (free ? 100 - amount : amount) * GiB];
            }).filter((_, i) => index !== 1 || i < 53 || i > 71);
          return {
            name: "data-" + broker.metadata.name,
            capacity: 100 * GiB,
            used: points(false),
            free: points(true),
          };
        }),
      },
      exporterLag: { window: lagWindow, series: lagSeries },
    },
  },
}`,...w.parameters?.docs?.source}}},T.parameters={...T.parameters,docs:{...T.parameters?.docs,source:{originalSource:`{
  name: "Gaps in exporter lag",
  args: {
    charts: {
      prometheus: "answered",
      charts: [throughput],
      errors: [],
      exporterLag: {
        window: lagWindow,
        series: lagSeries.map(({ name, points }, n) => ({
          name,
          points: points.filter(
            (_, i) => i < 40 || (i > 65 && (n !== 0 || i < 100)),
          ),
        })),
      },
    },
  },
}`,...T.parameters?.docs?.source}}},E.parameters={...E.parameters,docs:{...E.parameters?.docs,source:{originalSource:`{
  name: "No lag samples",
  args: {
    charts: {
      prometheus: "answered",
      charts: brokerCharts.slice(0, 2),
      errors: [],
      hiddenForVersion: { version: "8.10.0" },
      exporterLag: { window: lagWindow, series: [] },
    },
  },
}`,...E.parameters?.docs?.source}}},D.parameters={...D.parameters,docs:{...D.parameters?.docs,source:{originalSource:`{
  name: "Exporter lag unavailable",
  args: {
    charts: {
      prometheus: "answered",
      charts: [throughput],
      errors: [],
      exporterLag: { window: lagWindow, series: "unavailable" },
    },
  },
}`,...D.parameters?.docs?.source}}},O.parameters={...O.parameters,docs:{...O.parameters?.docs,source:{originalSource:`{
  name: "Prometheus not configured",
  args: { charts: { prometheus: "notConfigured" } },
}`,...O.parameters?.docs?.source}}},k.parameters={...k.parameters,docs:{...k.parameters?.docs,source:{originalSource:`{
  name: "No Camunda charts for the version",
  args: {
    charts: {
      prometheus: "answered",
      charts: brokerCharts.slice(0, 2),
      errors: [],
      hiddenForVersion: { version: "8.11.0" },
    },
  },
}`,...k.parameters?.docs?.source}}},A.parameters={...A.parameters,docs:{...A.parameters?.docs,source:{originalSource:`{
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
}`,...A.parameters?.docs?.source}}},j.parameters={...j.parameters,docs:{...j.parameters?.docs,source:{originalSource:`{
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
}`,...j.parameters?.docs?.source}}}})))()}N();export{j as ARequestQueryThatDoesNotRender,w as ChartsOfTheBrokers,D as ExporterLagUnavailable,T as GapsInExporterLag,k as NoCamundaChartsForTheVersion,E as NoLagSamples,A as NoMetricsServer,O as PrometheusNotConfigured,M as __namedExportsOrder,C as default};