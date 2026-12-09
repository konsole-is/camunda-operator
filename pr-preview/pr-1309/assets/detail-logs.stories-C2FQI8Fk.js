import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-CEZ7jkpA.js";import{t as r}from"./react-DZrhAQ_7.js";import{t as i}from"./jsx-runtime-CndCZlyt.js";import{i as a,n as o,r as s,t as c}from"./detail-logs-Brl2vaRg.js";import{r as l,t as u}from"./fixtures-Dr1JTW37.js";function d(e,t,n,r,i){let o=`2026-10-30T11:58:${String(t).padStart(2,`0`)}.120Z`;return{...a(JSON.stringify({timestamp:o,severity:n,logger_name:r,message:i})),pod:e}}function f(e){let[t,n]=(0,m.useState)(e.picked);return(0,p.jsx)(c,{...e,picked:t,onPick:t=>{e.onPick?.(t),n(t)}})}var p,m,h,g,_,v,y;function b(){return(b=e((()=>{n(),p=i(),m=r(),s(),o(),l(),t(),{fn:h}=__STORYBOOK_MODULE_TEST__,g={title:`cluster/DetailLogs`,component:c,args:{picked:``,onPick:h()},render:e=>(0,p.jsx)(f,{...e},e.picked)},_={name:`All pods of the brokers`,args:{pods:u.map(e=>e.metadata.name),lines:[d(`orders-zeebe-0`,2,`INFO`,`io.camunda.zeebe.broker.system`,`Broker 0 is ready`),d(`orders-zeebe-1`,3,`INFO`,`io.camunda.zeebe.broker.system`,`Broker 1 is ready`),d(`orders-zeebe-0`,9,`INFO`,`io.camunda.zeebe.raft`,`Partition 1 transitioned to LEADER in term 4`),d(`orders-zeebe-2`,11,`WARN`,`io.camunda.zeebe.broker.system`,`Disk usage is above 80 percent of the data volume`),d(`orders-zeebe-2`,14,`ERROR`,`io.camunda.zeebe.journal`,`Could not append to the journal of partition 3, because the disk is full`),d(`orders-zeebe-1`,20,`INFO`,`io.camunda.zeebe.raft`,`Partition 2 transitioned to LEADER in term 7`)],errors:[]}},v={name:`A request with its controller`,args:{pods:[`rustfs-0`],controllerPods:[`rustfs-controller-6f9c-2xk4p`],lines:[d(`rustfs-0`,1,`INFO`,`rustfs::server`,`Bucket orders-backup-storage is ready`),{...a(JSON.stringify({ts:`2026-10-30T11:58:04.000Z`,level:`info`,logger:`plugin`,msg:`Reconciled the bucket`,request:{namespace:`team-a`,name:`orders-backup-storage`}})),pod:`rustfs-controller-6f9c-2xk4p`}],errors:[{pod:`rustfs-0`,error:`The connection to the log stream broke`}]}},y=[`AllPodsOfTheBrokers`,`ARequestWithItsController`],_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
  name: "All pods of the brokers",
  args: {
    pods: brokers.map((p) => p.metadata.name),
    lines: [
      logLine(
        "orders-zeebe-0",
        2,
        "INFO",
        "io.camunda.zeebe.broker.system",
        "Broker 0 is ready",
      ),
      logLine(
        "orders-zeebe-1",
        3,
        "INFO",
        "io.camunda.zeebe.broker.system",
        "Broker 1 is ready",
      ),
      logLine(
        "orders-zeebe-0",
        9,
        "INFO",
        "io.camunda.zeebe.raft",
        "Partition 1 transitioned to LEADER in term 4",
      ),
      logLine(
        "orders-zeebe-2",
        11,
        "WARN",
        "io.camunda.zeebe.broker.system",
        "Disk usage is above 80 percent of the data volume",
      ),
      logLine(
        "orders-zeebe-2",
        14,
        "ERROR",
        "io.camunda.zeebe.journal",
        "Could not append to the journal of partition 3, because the disk is full",
      ),
      logLine(
        "orders-zeebe-1",
        20,
        "INFO",
        "io.camunda.zeebe.raft",
        "Partition 2 transitioned to LEADER in term 7",
      ),
    ],
    errors: [],
  },
}`,..._.parameters?.docs?.source}}},v.parameters={...v.parameters,docs:{...v.parameters?.docs,source:{originalSource:`{
  name: "A request with its controller",
  args: {
    pods: ["rustfs-0"],
    controllerPods: ["rustfs-controller-6f9c-2xk4p"],
    lines: [
      logLine(
        "rustfs-0",
        1,
        "INFO",
        "rustfs::server",
        "Bucket orders-backup-storage is ready",
      ),
      {
        ...parseLogLine(
          JSON.stringify({
            ts: "2026-10-30T11:58:04.000Z",
            level: "info",
            logger: "plugin",
            msg: "Reconciled the bucket",
            request: { namespace: "team-a", name: "orders-backup-storage" },
          }),
        ),
        pod: "rustfs-controller-6f9c-2xk4p",
      },
    ],
    errors: [
      { pod: "rustfs-0", error: "The connection to the log stream broke" },
    ],
  },
}`,...v.parameters?.docs?.source}}}})))()}b();export{v as ARequestWithItsController,_ as AllPodsOfTheBrokers,y as __namedExportsOrder,g as default};