import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";import{i as n,n as r}from"./topology-6TEpAp4v.js";import{a as i,c as a,i as o,n as s,o as c,s as l,t as u}from"./table-CqH2QLX4.js";import{n as d,r as f}from"./status-chip-UQQU50G0.js";import{n as p,r as m}from"./usage-bars-BOwsWocE.js";function h(e){return[...e.status?.initContainerStatuses??[],...e.status?.containerStatuses??[]].reduce((e,t)=>e+t.restartCount,0)}function g({pods:e,usage:t}){let r=t!==`unavailable`;return(0,_.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-2`,children:[(0,_.jsxs)(u,{label:`Pods`,children:[(0,_.jsx)(c,{children:(0,_.jsxs)(l,{children:[(0,_.jsx)(i,{children:`Pod`}),(0,_.jsx)(i,{children:`State`}),(0,_.jsx)(i,{children:`Restarts`}),r&&(0,_.jsx)(i,{children:`CPU`}),r&&(0,_.jsx)(i,{children:`Memory`})]})}),(0,_.jsx)(s,{children:e.map(e=>{let i=e.metadata?.name??``,a=n(e),s=r?t.find(e=>e.pod===i):void 0;return(0,_.jsxs)(l,{children:[(0,_.jsxs)(`th`,{scope:`row`,className:`px-2 py-2 text-left align-top font-normal whitespace-nowrap`,children:[(0,_.jsx)(`span`,{className:`block font-mono text-xs text-text`,children:i}),(0,_.jsx)(`span`,{className:`block text-xs text-muted`,children:e.spec?.nodeName??`-`})]}),(0,_.jsx)(o,{className:`align-top`,children:(0,_.jsx)(d,{tone:a.tone,children:a.state})}),(0,_.jsx)(o,{className:`align-top tabular-nums`,children:h(e)}),r&&[`cpu`,`memory`].map(e=>(0,_.jsx)(o,{className:`align-top`,children:s?(0,_.jsx)(p,{usage:s,resource:e}):`-`},e))]},i)})})]}),(0,_.jsx)(`p`,{className:`text-xs text-muted`,children:r?b:v})]})}var _,v,y,b;function x(){return(x=e((()=>{_=t(),f(),m(),a(),r(),v=`Usage is not available. The cluster has no metrics server, or the app could not read the usage.`,y=`This component runs no pods.`,b=`CPU and memory show the use now, against the limit of the pod, or its request without a limit. They come from the metrics API of Kubernetes, so they need no Prometheus.`,g.__docgenInfo={description:`PodTable lists pods with their node, their state in the words of the
topology, the restarts of their containers, and their CPU and memory.
When usage is "unavailable", the CPU and memory columns are hidden and a
note says why. A pod without usage data shows "-" in those columns.`,methods:[],displayName:`PodTable`,props:{pods:{required:!0,tsType:{name:`Array`,elements:[{name:`signature`,type:`object`,raw:`{
  metadata?: NonNullable<PodStateLike["metadata"]> & {
    creationTimestamp?: string | Date;
  };
  spec?: { containers?: unknown[]; nodeName?: string };
  status?: Omit<
    NonNullable<PodStateLike["status"]>,
    "containerStatuses" | "initContainerStatuses"
  > & {
    initContainerStatuses?: ContainerStatusLike[];
    containerStatuses?: ContainerStatusLike[];
  };
}`,signature:{properties:[{key:`metadata`,value:{name:`intersection`,raw:`NonNullable<PodStateLike["metadata"]> & {
  creationTimestamp?: string | Date;
}`,elements:[{name:`NonNullable`,elements:[{name:`signature`,raw:`PodStateLike["metadata"]`}],raw:`NonNullable<PodStateLike["metadata"]>`},{name:`signature`,type:`object`,raw:`{
  creationTimestamp?: string | Date;
}`,signature:{properties:[{key:`creationTimestamp`,value:{name:`union`,raw:`string | Date`,elements:[{name:`string`},{name:`Date`}],required:!1}}]}}],required:!1}},{key:`spec`,value:{name:`signature`,type:`object`,raw:`{ containers?: unknown[]; nodeName?: string }`,signature:{properties:[{key:`containers`,value:{name:`Array`,elements:[{name:`unknown`}],raw:`unknown[]`,required:!1}},{key:`nodeName`,value:{name:`string`,required:!1}}]},required:!1}},{key:`status`,value:{name:`intersection`,raw:`Omit<
  NonNullable<PodStateLike["status"]>,
  "containerStatuses" | "initContainerStatuses"
> & {
  initContainerStatuses?: ContainerStatusLike[];
  containerStatuses?: ContainerStatusLike[];
}`,elements:[{name:`Omit`,elements:[{name:`NonNullable`,elements:[{name:`signature`,raw:`PodStateLike["status"]`}],raw:`NonNullable<PodStateLike["status"]>`},{name:`union`,raw:`"containerStatuses" | "initContainerStatuses"`,elements:[{name:`literal`,value:`"containerStatuses"`},{name:`literal`,value:`"initContainerStatuses"`}]}],raw:`Omit<
  NonNullable<PodStateLike["status"]>,
  "containerStatuses" | "initContainerStatuses"
>`},{name:`signature`,type:`object`,raw:`{
  initContainerStatuses?: ContainerStatusLike[];
  containerStatuses?: ContainerStatusLike[];
}`,signature:{properties:[{key:`initContainerStatuses`,value:{name:`Array`,elements:[{name:`intersection`,raw:`ContainerStateLike & {
  ready: boolean;
  restartCount: number;
}`,elements:[{name:`signature`,type:`object`,raw:`{ state?: { waiting?: { reason?: string } } }`,signature:{properties:[{key:`state`,value:{name:`signature`,type:`object`,raw:`{ waiting?: { reason?: string } }`,signature:{properties:[{key:`waiting`,value:{name:`signature`,type:`object`,raw:`{ reason?: string }`,signature:{properties:[{key:`reason`,value:{name:`string`,required:!1}}]},required:!1}}]},required:!1}}]}},{name:`signature`,type:`object`,raw:`{
  ready: boolean;
  restartCount: number;
}`,signature:{properties:[{key:`ready`,value:{name:`boolean`,required:!0}},{key:`restartCount`,value:{name:`number`,required:!0}}]}}]}],raw:`ContainerStatusLike[]`,required:!1}},{key:`containerStatuses`,value:{name:`Array`,elements:[{name:`intersection`,raw:`ContainerStateLike & {
  ready: boolean;
  restartCount: number;
}`,elements:[{name:`signature`,type:`object`,raw:`{ state?: { waiting?: { reason?: string } } }`,signature:{properties:[{key:`state`,value:{name:`signature`,type:`object`,raw:`{ waiting?: { reason?: string } }`,signature:{properties:[{key:`waiting`,value:{name:`signature`,type:`object`,raw:`{ reason?: string }`,signature:{properties:[{key:`reason`,value:{name:`string`,required:!1}}]},required:!1}}]},required:!1}}]}},{name:`signature`,type:`object`,raw:`{
  ready: boolean;
  restartCount: number;
}`,signature:{properties:[{key:`ready`,value:{name:`boolean`,required:!0}},{key:`restartCount`,value:{name:`number`,required:!0}}]}}]}],raw:`ContainerStatusLike[]`,required:!1}}]}}],required:!1}}]}}],raw:`PodLike[]`},description:``},usage:{required:!0,tsType:{name:`union`,raw:`PodUsage[] | Unavailable`,elements:[{name:`Array`,elements:[{name:`PodUsage`}],raw:`PodUsage[]`},{name:`Unavailable`}]},description:``}}}})))()}export{h as a,x as i,g as n,v as r,y as t};