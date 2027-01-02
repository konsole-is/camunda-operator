import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{t as s}from"./react-CZ2p1054.js";import{t as a}from"./jsx-runtime-CGaD2xCj.js";import{i,n as o,r,t as c}from"./detail-logs-1E5KKEX3.js";import{r as l,t as u}from"./fixtures-BSZSuEV5.js";function d(n,e,t,s,a){let o=`2026-10-30T11:58:${String(e).padStart(2,`0`)}.120Z`;return{...i(JSON.stringify({timestamp:o,severity:t,logger_name:s,message:a})),pod:n}}function f(n){let[e,t]=(0,m.useState)(n.picked);return(0,p.jsx)(c,{...n,picked:e,onPick:e=>{n.onPick?.(e),t(e)}})}var p,m,h,g,_,v,y;function b(){return(b=n((()=>{t(),p=a(),m=s(),r(),o(),l(),e(),{fn:h}=__STORYBOOK_MODULE_TEST__,g={title:`cluster/DetailLogs`,component:c,args:{picked:``,onPick:h()},render:n=>(0,p.jsx)(f,{...n},n.picked)},_={name:`All pods of the brokers`,args:{pods:u.map(n=>n.metadata.name),lines:[d(`orders-zeebe-0`,2,`INFO`,`io.camunda.zeebe.broker.system`,`Broker 0 is ready`),d(`orders-zeebe-1`,3,`INFO`,`io.camunda.zeebe.broker.system`,`Broker 1 is ready`),d(`orders-zeebe-0`,9,`INFO`,`io.camunda.zeebe.raft`,`Partition 1 transitioned to LEADER in term 4`),d(`orders-zeebe-2`,11,`WARN`,`io.camunda.zeebe.broker.system`,`Disk usage is above 80 percent of the data volume`),d(`orders-zeebe-2`,14,`ERROR`,`io.camunda.zeebe.journal`,`Could not append to the journal of partition 3, because the disk is full`),d(`orders-zeebe-1`,20,`INFO`,`io.camunda.zeebe.raft`,`Partition 2 transitioned to LEADER in term 7`)],errors:[]}},v={name:`A request with its controller`,args:{pods:[`rustfs-0`],controllerPods:[`rustfs-controller-6f9c-2xk4p`],lines:[d(`rustfs-0`,1,`INFO`,`rustfs::server`,`Bucket orders-backup-storage is ready`),{...i(JSON.stringify({ts:`2026-10-30T11:58:04.000Z`,level:`info`,logger:`plugin`,msg:`Reconciled the bucket`,request:{namespace:`team-a`,name:`orders-backup-storage`}})),pod:`rustfs-controller-6f9c-2xk4p`}],errors:[{pod:`rustfs-0`,error:`The connection to the log stream broke`}]}},y=[`AllPodsOfTheBrokers`,`ARequestWithItsController`],_.parameters={..._.parameters,docs:{..._.parameters?.docs,source:{originalSource:`{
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