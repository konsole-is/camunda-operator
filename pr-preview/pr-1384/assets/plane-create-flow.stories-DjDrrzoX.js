import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-OXVNg_XM.js";import{t as r}from"./react-DZrhAQ_7.js";import{t as i}from"./jsx-runtime-CndCZlyt.js";import{t as a}from"./hooks-BWdXrI2f.js";import{a as o,c as s,x as c}from"./labels-CDoxw-wk.js";import{n as l,t as u}from"./circle-exclamation-point-jpEoxFxv.js";import{r as d,t as f}from"./button-P6RDMX_g.js";import{p as ee}from"./release-BrKO7_nB.js";import{s as p,t as m}from"./policy-CxH6Rti3.js";import{C as te,S as ne,a as re,l as ie,s as ae,x as oe}from"./draft-BLG5LZ4u.js";import{i as se,t as ce}from"./drafts-CxiBQFVj.js";import{i as le}from"./plane-urls-D1AnbQR9.js";import{A as ue,B as de,E as fe,G as pe,I as me,J as he,L as ge,M as _e,N as ve,O as ye,P as h,R as be,S as xe,T as Se,V as Ce,_ as we,g as Te,h as Ee,j as De,m as Oe,o as ke,q as Ae,s as je,v as Me,x as Ne,z as Pe}from"./session-BFeMeVH1.js";import{n as Fe,r as Ie}from"./text-CUiOo2BY.js";import{n as Le,t as Re}from"./urls-BFAelqjj.js";import{n as ze,t as Be}from"./locked-field-BWzAUHa4.js";import{n as Ve,t as He}from"./input-gwCSeUUb.js";import{n as Ue,r as We,t as Ge}from"./native-select-B4fDk9jh.js";import{n as Ke}from"./secret-ref-picker-C5PGKn49.js";import{i as qe,r as Je}from"./not-read-S-1StbkR.js";import{a as Ye,n as Xe}from"./deletion-choice-C2U9qycr.js";import{n as Ze,t as Qe}from"./diff-BLIgMNCc.js";import{n as $e,t as et}from"./review-panel-CK38b4Zn.js";import{n as tt}from"./toast-DoINZu0B.js";import{i as nt,r as rt}from"./fixtures-nM8aHf50.js";import{n as it,t as at}from"./precheck-line-Dpsqz8aK.js";import{n as ot,r as st,t as ct}from"./wizard-stepper-DoZ71Oma.js";import{t as lt,y as ut}from"./usage-C5_OHzcY.js";import{n as dt,t as ft}from"./namespace-picker-623f_8vv.js";import{n as pt,t as mt}from"./claim-name-field-BA7tJEPi.js";import{n as ht,t as gt}from"./environment-cards-XGwWAiFy.js";import{n as _t,t as vt}from"./use-create-flow-D2EONG-I.js";import{n as yt,t as bt}from"./progress-rows-DDX17oAy.js";import{n as xt,t as St}from"./use-create-review-DmJhBv8T.js";import{n as Ct,t as wt}from"./section-cards-CDb9BjH3.js";import{i as Tt,t as Et}from"./plane-BUY3ZnAi.js";import{n as Dt}from"./planes-table-DV4FMZ6A.js";import{t as Ot}from"./answered-DJoZv-Jb.js";import{n as kt,t as At}from"./app-shell-CqUO-gDh.js";import{a as jt,i as Mt,l as Nt,n as Pt,o as Ft,r as It,s as Lt}from"./served-step-DhWRcsVn.js";function Rt(){return(Rt=e((()=>{r(),Ke(),a()})))()}function zt({draft:e,set:t,ctx:n,namespaces:r,clusters:i,secrets:a}){let o=(0,Bt.useId)(),s=n.environments.find(t=>t.metadata.name===e.environment),c=ie(e.namespace,s);if((0,Bt.useEffect)(()=>{c!==e.namespace&&t([`namespace`],c)}),n.environments.length===0)return(0,g.jsx)(`p`,{className:`text-sm text-muted`,children:Ee});let l=s&&(s.spec.displayName||s.metadata.name),u=Se(e,n),d=n.platformConfigs.find(e=>e.metadata.name===u),f=u!==void 0&&u===s?.spec.platformConfigRef,m=n.platformConfigs.map(e=>e.metadata.name??``).sort();return(0,g.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-8`,children:[(0,g.jsx)(gt,{environments:n.environments,counts:ut(n.environments,r,i),value:e.environment,onChange:r=>{if(r===e.environment)return;t([`environment`],r),t([`namespace`],void 0);let i=n.environments.find(e=>e.metadata.name===r);e.releaseRef&&!ee(e.releaseRef,i)&&t([`releaseRef`],void 0)}}),(0,g.jsx)(mt,{value:e.name,errors:oe(e.name,n.takenNames),hosts:[],hostsLabel:`The plane gets these hosts:`,onChange:e=>t([`name`],e)}),s?(0,g.jsx)(ft,{namespaces:r.map(e=>({name:e.metadata?.name??``,environment:p(e,n.environments).environment?.metadata.name})),environment:ae(s),defaultValue:e.namespace,onChange:(e,n)=>t([`namespace`],n.length?void 0:e)},e.environment??``):(0,g.jsxs)(`section`,{className:`flex min-w-0 flex-col gap-3`,children:[(0,g.jsx)(`h3`,{className:`font-heading text-base font-semibold`,children:`Namespace`}),(0,g.jsx)(`p`,{className:`text-sm text-muted`,children:`Choose an environment first.`})]}),l&&(0,g.jsx)(`p`,{className:`border-l-2 border-accent pl-3 text-sm text-text-2`,children:e.namespace?`Policy from the ${l} environment (namespace ${e.namespace.name}).`:`Policy from the ${l} environment.`}),(0,g.jsxs)(`div`,{className:`flex max-w-md flex-col gap-1`,children:[(0,g.jsx)(`label`,{htmlFor:`${o}-config`,className:`font-heading text-base font-semibold`,children:`Platform config`}),(0,g.jsxs)(Ge,{id:`${o}-config`,value:u??``,"aria-describedby":f?`${o}-config-note`:void 0,onChange:e=>t([`platformConfig`],e.target.value||void 0),children:[!d&&(0,g.jsx)(Ue,{value:u??``,children:`Pick a platform config`}),m.map(e=>(0,g.jsx)(Ue,{value:e,children:e},e))]}),f&&l&&(0,g.jsx)(`p`,{id:`${o}-config-note`,className:`text-sm text-muted`,children:`Default from the ${l} environment.`})]}),(0,g.jsx)(jt,{value:e.mode,platformConfig:d,onChange:e=>t([`mode`],e)}),e.mode===`externalKeycloak`&&(0,g.jsx)(Mt,{value:e.externalKeycloak,secrets:a,namespaceIsNew:e.namespace?.kind===`new`,onChange:e=>t([`externalKeycloak`],e)})]})}var g,Bt;function Vt(){return(Vt=e((()=>{g=i(),Bt=r(),pt(),ht(),dt(),We(),ne(),re(),Me(),m(),lt(),Ft()})))()}function Ht(e,t){let n=e?.status,r=e&&je(e),i={id:`environment`,label:`Environment and policy`,...n?.environment&&{detail:n.environment},checks:[{label:`Policy`,condition:r?Kt(r):n?.environment?{status:`True`}:void 0}]},a=Wt(t,`managementDatabases`),o=Wt(t,`externalAccess`),s=(e?.spec.plugins??[]).filter(e=>e.section!==a&&e.section!==o),c=e=>s.filter(t=>t.section===e).length,l=(e?.spec.plugins??[]).some(e=>e.section===o),u=n?.conditions?.find(e=>e.type===qt);return[i,Ut(`database`,`Databases`,a,e),...l?[Ut(`access`,`Access`,o,e)]:[],...s.map(({section:n,registration:r})=>{let i=t.find(e=>e.metadata.name===n)?.spec.label??n;return Ut(`section:${n}/${r}`,c(n)>1?`${i}: ${r}`:i,n,e,r)}),{id:`managementCluster`,label:`Management cluster`,checks:[{label:`Ready`,condition:u&&Kt(u)}]}]}function Ut(e,t,n,r,i){let a=r?.status?.requests?.find(e=>e.section===n&&(i===void 0||e.registration===i));return{id:e,label:t,...a&&{detail:a.name},checks:[{label:`Outputs`,condition:Gt(a?.outputsReady)},{label:`Ready`,condition:Gt(a?.ready)}]}}function Wt(e,t){return e.find(e=>e.spec.slot===t)?.metadata.name}function Gt(e){return e===`True`||e===`False`||e===`Unknown`?{status:e}:void 0}function Kt(e){return{status:e.status,...e.reason!==void 0&&{reason:e.reason},...e.message!==void 0&&{message:e.message}}}var qt;function Jt(){return(Jt=e((()=>{ke(),qt=`ManagementClusterReady`})))()}function Yt({name:e,claim:t,sections:n}){let r=(0,Xt.useId)(),i=t?.status?.conditions?.find(e=>e.type===Zt);return(0,_.jsxs)(`section`,{"aria-labelledby":r,className:`flex max-w-3xl min-w-0 flex-col gap-4`,children:[(0,_.jsx)(`h2`,{id:r,className:`font-heading text-base font-semibold`,children:`Creating the management plane ${e}`}),(0,_.jsx)(bt,{ready:i,rows:Ht(t,n)}),t&&(0,_.jsx)(at,{claim:t})]})}var _,Xt,Zt;function Qt(){return(Qt=e((()=>{_=i(),Xt=r(),it(),yt(),a(),Jt(),Zt=`Ready`})))()}function $t({change:e,claim:t,draft:n,ctx:r,mode:i,preview:a,create:o,onWritten:s,blocked:c=!1,onBack:l}){let{refusals:d,pending:f,confirm:ee}=xt({change:e,preview:a,create:o,onWritten:s,blocked:c}),p=st();return(0,v.jsx)(et,{diffLabel:`The claim`,lines:Ze(void 0,t),effects:en(n,r,t),caution:n.console?tn:void 0,notices:d.length>0&&(0,v.jsxs)(`div`,{role:`alert`,className:`flex gap-3 rounded-md border border-bad/40 bg-bad/10 p-3 text-sm text-text`,children:[(0,v.jsx)(u,{"aria-hidden":!0,className:`mt-0.5 size-4 shrink-0 text-bad`}),(0,v.jsx)(`ul`,{className:`flex flex-col gap-1`,children:d.map((e,t)=>(0,v.jsx)(`li`,{children:e},t))})]}),mode:i,confirmLabel:`Create`,pending:f,describedBy:p,onConfirm:ee,onCancel:l})}function en(e,t,n){let{name:r,namespace:i}=n.metadata,a=e=>t.registrations.find(t=>t.metadata.name===e)?.spec.label??e,o=ve(t.sections)?.metadata.name,s=Pe(e).find(e=>e.section===o),c=ue(e);return[...e.namespace?.kind===`new`?[`Creates the namespace ${i}.`]:[],`Creates the claim ${r}.`,...s?[`Requests the databases: ${a(s.registration)}.`]:[],...c?[`Requests access: ${a(c.registration)}.`]:[],`Creates the CamundaManagementCluster ${r}.`,`The plane writes the contract ${De(e)}.`]}var v,tn;function nn(){return(nn=e((()=>{v=i(),l(),St(),$e(),ot(),Qe(),h(),tn=`Each cluster that attaches restarts its pods once, because it gets the Console settings.`})))()}function rn({draft:e,set:t,ctx:n,objects:r,onSectionErrors:i}){let a=(0,on.useId)(),o=he(e),s=be(e,n,r),c=le(o),l=me(e,n),u=t=>e.storage[t.name]?.[0],d=e=>(n,r)=>{t([`storage`,e],n),i(e,r)},ee=se(de(e,n)),p=e=>{t([`storage`,e],[]),i(e,[])},m=s.databases&&u(s.databases),te=_e(o).map(t=>`${e.name}-${ye[t]}`);return(0,y.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-8`,children:[ee.map(e=>(0,y.jsxs)(`div`,{className:`flex flex-col gap-3 rounded-md border border-warn/40 bg-warn/10 p-3 text-sm text-text sm:flex-row sm:items-center sm:justify-between`,children:[(0,y.jsx)(`span`,{children:`The section ${e} is no longer offered. Its pick does not apply.`}),(0,y.jsx)(f,{variant:`outline`,size:`sm`,onClick:()=>p(e),children:`Remove the ${e} pick`})]},e)),s.databases&&(0,y.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-3`,children:[(0,y.jsx)(an,{view:s.databases,draft:e,onChange:d(s.databases.name)}),m?.registration===sn&&(0,y.jsx)(`p`,{className:`text-sm text-text-2`,children:`Creates one DatabaseServer ${e.name}-db and one Database for each app that runs: ${Ie(te)}.`}),m?.registration===`existing-database-configs`&&(0,y.jsx)(`p`,{className:`text-sm text-text-2`,children:`Uses the DatabaseConfigs that you pick. Each app needs its own.`})]}),(0,y.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-3`,children:[s.access&&(0,y.jsx)(an,{view:s.access,draft:e,onChange:d(s.access.name)}),ue(e)?l&&(0,y.jsxs)(`div`,{className:`flex flex-col gap-3`,children:[(0,y.jsx)(Be,{label:`Hostname`,value:(0,y.jsx)(`span`,{className:`font-mono`,children:l.host}),reason:`From the pattern ${l.pattern}.`}),(0,y.jsx)(`ul`,{"aria-label":`URLs`,className:`flex flex-col divide-y divide-divider rounded-md border border-border text-sm`,children:Object.entries(Re(l.host,c)).map(([e,t])=>(0,y.jsxs)(`li`,{className:`flex flex-col gap-0.5 px-3 py-2 sm:flex-row sm:gap-4`,children:[(0,y.jsx)(`span`,{className:`text-text-2 sm:w-48`,children:c.find(t=>t.id===e)?.label}),(0,y.jsx)(`span`,{className:`font-mono break-all text-text`,children:t})]},e))}),(0,y.jsx)(`p`,{className:`text-xs text-muted`,children:`Paths are fixed. Each app serves under its path.`})]}):(0,y.jsx)(`div`,{className:`flex max-w-md flex-col gap-4`,children:c.map(n=>(0,y.jsxs)(`div`,{className:`flex flex-col gap-1`,children:[(0,y.jsx)(`label`,{htmlFor:`${a}-${n.id}`,className:`text-sm font-medium text-text`,children:`${n.label} URL`}),(0,y.jsx)(He,{id:`${a}-${n.id}`,type:`url`,required:!0,value:e.urls[n.id]??``,placeholder:n.placeholder,autoComplete:`off`,spellCheck:!1,className:`font-mono`,onChange:e=>t([`urls`,n.id],e.target.value)})]},n.id))})]}),s.others?.map(t=>(0,y.jsx)(an,{view:t,draft:e,onChange:d(t.name)},t.name)),(0,y.jsx)(Xe,{subject:`management plane`,choice:ge(e,n,r),onChange:e=>t([`deletionPolicy`],e)}),(0,y.jsxs)(`section`,{className:`flex max-w-md min-w-0 flex-col gap-1`,children:[(0,y.jsx)(`label`,{htmlFor:`${a}-contract`,className:`font-heading text-base font-semibold`,children:`Contract name`}),(0,y.jsx)(`p`,{id:`${a}-contract-hint`,className:`text-sm text-muted`,children:`The ManagementAuthConfig that Optimize reads. Empty means the plane name.`}),(0,y.jsx)(He,{id:`${a}-contract`,value:e.contractName,placeholder:e.name,autoComplete:`off`,spellCheck:!1,"aria-describedby":`${a}-contract-hint`,onChange:e=>t([`contractName`],e.target.value)})]})]})}function an({view:e,draft:t,onChange:n}){let r=JSON.stringify(e),i=(0,on.useMemo)(()=>JSON.parse(r),[r]),a=Object.hasOwn(t.storage,e.name);return(0,y.jsx)(wt,{section:i,defaultValue:a?t.storage[e.name]:void 0,onChange:n})}var y,on,sn;function cn(){return(cn=e((()=>{y=i(),on=r(),Ye(),ze(),Ct(),d(),Ve(),ce(),Ae(),h(),Le(),Fe(),sn=`management-database-server`})))()}function ln(e,t){return{environments:e.environments,platformConfigs:e.platformConfigs,takenNames:t.namespace?.kind===`existing`?te(t.namespace.name,e.sources.claims,e.sources.clusters):[],namespaces:e.namespaces.map(t=>({name:t.metadata?.name??``,environment:p(t,e.environments).environment?.metadata.name})),releases:e.releases,sections:e.sections,registrations:e.registrations,accessRequests:e.accessRequests,authConfigs:e.authConfigs,planeClaims:fn(e.sources.claims)}}function un(e,t,n={},r={},i){let a=e=>`The fleet manager could not read the ${e.kind} objects: ${e.message}`,o=n.errors??[],s=o.filter(e=>x.includes(e.kind)),c=o.filter(e=>!x.includes(e.kind)),l=e=>{let t=(n.stale??[]).filter(t=>x.includes(t)===e&&!o.some(e=>e.kind===t));return t.length>0?[qe(t)]:[]},u=e=>i&&(e.namespace?.kind===`existing`?i:[]);return pn.map(n=>({...n,check:i=>{let o=ln(e,i);switch(n.id){case`basics`:return[...c.map(a),...l(!1),...Te(i,o,u(i))];case`served`:return fe(i,o,t);case`components`:return we(i,o,u(i));case`storage`:{let t=be(i,o,e.objects);return[...s.map(a),...l(!0),...Ce(i,o,r,t,e.objects)]}default:return[]}}}))}function dn({current:e,draft:t,set:n,models:r,secrets:i,onSelectorErrors:a,onSectionErrors:o,review:s}){let c=ln(r,t);return e===`review`&&s?(0,b.jsx)($t,{change:xe(t,c),claim:Ne(t,c),draft:t,ctx:c,...s}):e===`storage`?(0,b.jsx)(rn,{draft:t,set:n,ctx:c,objects:r.objects,onSectionErrors:o}):e===`components`?(0,b.jsx)(Lt,{draft:t,set:n,ctx:c,secrets:i}):e===`served`?(0,b.jsx)(Pt,{draft:t,set:n,ctx:c,namespaces:r.namespaces,clusters:r.clusters,planes:r.planes,onSelectorErrors:a}):(0,b.jsx)(zt,{draft:t,set:n,ctx:c,namespaces:r.namespaces,clusters:r.clusters,secrets:i})}function fn(e){return e}var b,x,pn;function mn(){return(mn=e((()=>{b=i(),r(),vt(),Rt(),tt(),Je(),ot(),Dt(),ne(),c(),m(),Ot(),a(),Me(),h(),Nt(),Vt(),Qt(),nn(),It(),cn(),x=[`PluginSection`,`PluginRegistration`,`PluginRequest`,`ManagementAuthConfig`,`DatabaseServerClass`,`DatabaseConfig`],pn=[{id:`basics`,label:`Basics`},{id:`served`,label:`Environments served`},{id:`components`,label:`Components and versions`},{id:`storage`,label:`Storage and access`},{id:`review`,label:`Review`}]})))()}function hn({data:e,initial:t,step:n,...r}){let i={environments:e.environments,namespaces:e.namespaces,clusters:e.clusters,platformConfigs:e.platformConfigs,releases:e.releases,sections:e.sections,registrations:e.registrations,accessRequests:e.accessRequests,authConfigs:e.authConfigs.map(e=>e.metadata?.name??``),objects:{DatabaseServerClass:e.databaseServerClasses,DatabaseConfig:e.databaseConfigs},planes:Tt(e.planes),sources:e.planes},[a,o]=(0,gn.useState)([]),[s,c]=(0,gn.useState)({}),l=un(i,a,{},s),u=_t({steps:l,initial:t}),d=l.slice(0,l.findIndex(e=>e.id===n)+1);return(0,S.jsx)(ct,{steps:l.map(e=>({id:e.id,label:e.label,errors:d.includes(e)?e.check?.(u.draft):void 0})),current:n,children:(0,S.jsx)(dn,{current:n,draft:u.draft,set:u.set,models:i,secrets:[{name:`keycloak-admin`,keys:[`password`,`username`]}],onSelectorErrors:o,onSectionErrors:(e,t)=>c(n=>({...n,[e]:t})),review:r})})}var S,gn,_n,C,vn,yn,w,T,E,D,bn,xn,Sn,O,k,A,j,M,N,P,Cn,wn,F,I,L,R,z,B,V,H,U,W,G,K,q,J,Y,X,Z,Q,$,Tn;function En(){return(En=e((()=>{n(),S=i(),gn=r(),vt(),kt(),nt(),ot(),Et(),c(),Ae(),Me(),mn(),Qt(),t(),{expect:_n,fn:C,within:vn}=__STORYBOOK_MODULE_TEST__,yn=(e,t,n,r)=>({apiVersion:`fleet.camunda.io/v1alpha1`,kind:`Environment`,metadata:{name:e},spec:{displayName:t,color:n,...r&&{platformConfigRef:r},managementReleases:{allowed:[`standard`,`next`,`warning`],default:`standard`},namespaceCreation:{allowed:!0,requiredLabelKeys:[`team`]},sections:{"management-database":{required:!0,allowed:[`existing-database-configs`,`management-database-server`],default:`management-database-server`},access:{allowed:[`gateway`]}},databaseServerClasses:[`cloudnative-pg`],parameters:{"management-database-server":{class:{claimEditable:!0,value:`cloudnative-pg`},overrides:{claimEditable:!0}},"existing-database-configs":{keycloak:{claimEditable:!0},identity:{claimEditable:!0},webModeler:{claimEditable:!0}}}}}),w=(e,t,n,r,i,a)=>({apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginSection`,metadata:{name:e},spec:{appliesTo:[`CamundaManagementClusterClaim`],label:t,description:n,selection:`One`,slot:r,order:i,...a&&{emptyOptionLabel:a}}}),T=(e,t,n,r)=>({apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginRegistration`,metadata:{name:e},spec:{mode:`Optional`,label:t,description:n,deletionPolicies:[`Delete`],serviceAccount:{name:e,namespace:`plugins`},...r},status:{conditions:[`Accepted`,`Ready`].map(e=>({type:e,status:`True`,reason:`Ready`,message:``,lastTransitionTime:`2026-11-10T00:00:00Z`}))}}),E={name:`camunda-operator`,version:`0.0.0`},D=e=>({type:`string`,minLength:1,title:e}),bn={type:`object`,properties:{cpu:{type:`string`},memory:{type:`string`}}},xn={type:`object`,title:`Size`,properties:{resources:{type:`object`,properties:{requests:bn,limits:bn}},instanceClass:{type:`string`}}},Sn={apiVersion:`core.camunda.io/v1`,kind:`DatabaseServerClass`,metadata:{name:`cloudnative-pg`},spec:{controller:`camunda.io/cloudnative-pg`,sizes:[{name:`small`,description:`For development.`,size:{resources:{requests:{cpu:`1`,memory:`2Gi`}}}},{name:`large`,description:`For production.`,size:{resources:{requests:{cpu:`4`,memory:`16Gi`}}}}]},status:{conditions:[{type:`Accepted`,status:`True`,reason:`Accepted`,message:``,lastTransitionTime:`2026-11-10T00:00:00Z`}]}},O=e=>({apiVersion:`core.camunda.io/v1`,kind:`DatabaseConfig`,metadata:{namespace:`platform`,name:e},spec:{}}),k=(e,t)=>({apiVersion:`v1`,kind:`Namespace`,metadata:{name:e,...t&&{labels:{"fleet.camunda.io/environment":t}}}}),A=(e,t,n={})=>({apiVersion:`core.camunda.io/v1`,kind:`CamundaCluster`,metadata:{namespace:e,name:t,...n.holder&&{annotations:{"camunda.io/management-cluster":n.holder}}},spec:n.config===``?{}:{platformConfigRef:n.config??`basic-auth`},...n.gateway!==!1&&{status:{gateway:{grpcEndpoint:`${t}-gateway.${e}.svc:26500`,restEndpoint:`http://${t}-gateway.${e}.svc:8080`}}}}),j={environments:[yn(`production`,`Production`,`#2E7D32`,`basic-auth`),yn(`staging`,`Staging`,`#F9A825`,`basic-auth`)],namespaces:[k(`platform`,`production`),k(`team-orders`,`production`),k(`team-billing`,`production`),k(`team-search`,`staging`),k(`sandbox`)],clusters:[A(`team-orders`,`orders`),A(`team-billing`,`billing`,{holder:`ops/plane-legacy`}),A(`team-orders`,`orders-next`,{gateway:!1}),A(`team-billing`,`billing-sso`,{config:`sso`}),A(`team-search`,`search`,{config:``})],platformConfigs:[{apiVersion:`core.camunda.io/v1`,kind:`CamundaPlatformConfig`,metadata:{name:`basic-auth`},spec:{}},{apiVersion:`core.camunda.io/v1`,kind:`CamundaPlatformConfig`,metadata:{name:`sso`},spec:{auth:{method:`oidc`,oidc:{issuerUrl:`https://login.example.com/realms/camunda`}}}}],releases:[{metadata:{name:`standard`},spec:{identity:{version:`8.9.14`},console:{version:`8.9.133`},webModeler:{version:`8.9.15`},keycloak:{version:`26.6.4`},databaseServer:{version:`17`}}},{metadata:{name:`next`},spec:{identity:{version:`8.10.7`},hub:{version:`8.10.9`},keycloak:{version:`26.6.4`},databaseServer:{version:`17`}}},{metadata:{name:`warning`},spec:{identity:{version:`8.9.14`},console:{version:`8.9.133`},keycloak:{version:`26.7.0`}}}],sections:[w(`management-database`,`Databases`,`The databases of Keycloak, Management Identity, Web Modeler and Hub.`,`managementDatabases`,80),w(`access`,`Access`,`How users and clients reach the cluster or the management plane from outside.`,`externalAccess`,60,`No access from outside`)],registrations:[T(`management-database-server`,`New PostgreSQL server`,`Runs a PostgreSQL server with one database for each component of the management plane.`,{sections:[`management-database`],controller:E,parameters:{type:`object`,required:[`class`,`releaseRef`],properties:{class:{type:`string`,minLength:1,title:`Class`},releaseRef:{type:`string`},databases:{type:`array`,items:{type:`string`}},overrides:{type:`object`,title:`Overrides`,properties:{size:xn,instances:{type:`integer`,minimum:1,title:`Instances`},storageSize:{type:`string`,title:`Storage size`}}}}}}),T(`existing-database-configs`,`Existing databases`,`Uses DatabaseConfigs that are already in the namespace, one for each component.`,{sections:[`management-database`],controller:E,parameters:{type:`object`,properties:{keycloak:D(`Keycloak`),identity:D(`Management Identity`),webModeler:D(`Web Modeler`)}}}),T(`gateway`,`Gateway`,`Routes the plane through the shared Gateway.`,{sections:[`access`],parameterValues:{managementHostnamePattern:`{name}.mgmt.example.com`}})],accessRequests:[],authConfigs:[{apiVersion:`core.camunda.io/v1`,kind:`ManagementAuthConfig`,metadata:{name:`plane-legacy`}}],databaseServerClasses:[Sn],databaseConfigs:[O(`keycloak-db`),O(`identity-db`),O(`modeler-db`)],planes:{clusters:[{apiVersion:`core.camunda.io/v1`,kind:`CamundaManagementCluster`,metadata:{namespace:`ops`,name:`plane-legacy`,labels:{[o]:`plane-legacy`}},spec:{identityProvider:{keycloak:{}}}}],claims:[{apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaManagementClusterClaim`,metadata:{namespace:`ops`,name:`plane-legacy`},spec:{environments:[`staging`],management:{identityProvider:{keycloak:{}}}}}],namespaces:[],environments:[]}},M={...Oe,environment:`production`,name:`plane-a`,namespace:{kind:`existing`,name:`platform`},mode:`keycloak`},N={...M,admin:{...pe,username:`admin`,email:`admin@example.com`},console:!0},P={"management-database":[{section:`management-database`,registration:`management-database-server`,parameters:{class:`cloudnative-pg`,overrides:{size:{resources:{requests:{cpu:`1`,memory:`2Gi`}}},storageSize:`20Gi`}}}],access:[{section:`access`,registration:`gateway`}]},Cn={apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaManagementClusterClaim`,metadata:{namespace:`platform`,name:`plane-a`,generation:1},spec:{environments:[`production`],management:{identityProvider:{keycloak:{}},identity:{admin:{}}},releaseRef:`standard`,plugins:P[`management-database`]},status:{environment:`production`,requests:[{section:`management-database`,registration:`management-database-server`,name:`plane-a-management-database`,outputsReady:`True`,ready:`True`}],conditions:[{type:`Ready`,status:`False`,reason:`Creating`,message:`The CamundaManagementCluster plane-a has not reported Ready yet.`,lastTransitionTime:`2026-11-10T00:00:00Z`},{type:`ManagementClusterReady`,status:`False`,reason:`Creating`,message:`The CamundaManagementCluster plane-a has not reported Ready yet.`,lastTransitionTime:`2026-11-10T00:00:00Z`}]}},wn={title:`planes/create/PlaneCreateFlow`,component:hn,args:{data:j,initial:M,step:`basics`,mode:`direct`,preview:C(async()=>({objects:[],errors:[]})),create:C(async()=>({ok:!0,mode:`direct`})),onWritten:C(),onBack:C()},render:e=>(0,S.jsx)(hn,{...e},JSON.stringify(e.initial))},F={name:`Basics`},I={name:`Basics with no Environment`,args:{data:{...j,environments:[]},initial:Oe}},L={name:`External Keycloak`,args:{initial:{...M,mode:`externalKeycloak`,externalKeycloak:{url:`https://keycloak.example.com/auth`,realm:`camunda-platform`,adminSecret:`keycloak-admin`}}}},R={name:`Environments served with every result`,args:{step:`served`,initial:{...M,platformConfig:`sso`,mode:`oidc`,served:[`production`,`staging`]}}},z={name:`Keycloak mode preview`,args:{step:`served`}},B={name:`Components and versions in Keycloak mode`,args:{step:`components`,initial:{...N,webModeler:!0}}},V={name:`Components and versions in OIDC mode`,args:{step:`components`,initial:{...N,platformConfig:`sso`,mode:`oidc`,admin:{...pe,claimName:`sub`}}}},H={args:{step:`components`,initial:{...N,console:!1,releaseRef:`next`,hub:!0,mail:{...N.mail,smtpHost:`smtp.example.com`,fromAddress:`hub@example.com`}}}},U={name:`Keycloak version with a warning`,args:{step:`components`,initial:{...N,releaseRef:`warning`}}},W={name:`Storage and access with no access from outside`,args:{step:`storage`,initial:{...N,urls:{keycloak:`https://management.example.com/auth`}}}},G={name:`Storage and access with an access option`,args:{step:`storage`,initial:{...N,storage:{"management-database":[{section:`management-database`,registration:`existing-database-configs`,parameters:{keycloak:`keycloak-db`,identity:`identity-db`}}],access:[{section:`access`,registration:`gateway`}]}}}},K={name:`Storage and access in the page frame`,args:G.args,parameters:{layout:`fullscreen`},render:e=>(0,S.jsx)(At,{pathname:`/fleet/planes/new`,children:(0,S.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[rt(`New management plane`),(0,S.jsx)(hn,{...e},JSON.stringify(e.initial))]})})},q={name:`Storage and access with a taken host`,args:{data:{...j,accessRequests:[{apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginRequest`,metadata:{namespace:`ops`,name:`plane-b-access`},spec:{claimRef:{kind:`CamundaManagementClusterClaim`,name:`plane-b`},section:`access`,registration:`gateway`},status:{outputs:{managementHost:`plane-a.mgmt.example.com`}}}]},step:`storage`,initial:{...N,storage:{access:[{section:`access`,registration:`gateway`}]}}}},J={name:`Storage and access with a pick of a section that is gone`,args:{step:`storage`,initial:{...N,storage:{"dns-zone":[{section:`dns-zone`,registration:`route53`}]}}}},Y={name:`Storage and access with a default that keeps the resources`,args:{data:{...j,environments:j.environments.map(e=>e.metadata.name===`production`?{...e,spec:{...e.spec,deletionPolicy:`Orphan`}}:e)},step:`storage`,initial:{...N,storage:P}}},X={name:`Review in direct mode`,args:{step:`review`,initial:{...N,storage:P}},play:async({canvasElement:e})=>{let t=vn(vn(e).getByRole(`region`,{name:`Review`}));await _n(t.getByRole(`button`,{name:`Create`})).toBeVisible(),await _n(t.getByRole(`button`,{name:`Back`})).toBeVisible()}},Z={name:`Review in Git mode`,args:{step:`review`,mode:`git`,initial:{...N,namespace:{kind:`new`,name:`team-plane`,labels:{[s]:`production`,team:`platform`}},storage:P}}},Q={name:`Progress with every row pending`,parameters:{controls:{disable:!0}},render:()=>(0,S.jsx)(Yt,{name:`plane-a`,sections:j.sections})},$={name:`Progress with the databases ready`,parameters:{controls:{disable:!0}},render:()=>(0,S.jsx)(Yt,{name:`plane-a`,sections:j.sections,claim:Cn})},Tn=[`Basics`,`BasicsWithNoEnvironment`,`ExternalKeycloak`,`EnvironmentsServedWithEveryResult`,`KeycloakModePreview`,`ComponentsAndVersionsInKeycloakMode`,`ComponentsAndVersionsInOidcMode`,`Hub`,`KeycloakVersionWithAWarning`,`StorageAndAccessWithNoAccessFromOutside`,`StorageAndAccessWithAnAccessOption`,`StorageAndAccessInThePageFrame`,`StorageAndAccessWithATakenHost`,`StorageAndAccessWithAPickOfASectionThatIsGone`,`StorageAndAccessWithADefaultThatKeepsTheResources`,`ReviewInDirectMode`,`ReviewInGitMode`,`ProgressWithEveryRowPending`,`ProgressWithTheDatabasesReady`],F.parameters={...F.parameters,docs:{...F.parameters?.docs,source:{originalSource:`{ name: "Basics" }`,...F.parameters?.docs?.source}}},I.parameters={...I.parameters,docs:{...I.parameters?.docs,source:{originalSource:`{
  name: "Basics with no Environment",
  args: { data: { ...data, environments: [] }, initial: EMPTY_PLANE_DRAFT },
}`,...I.parameters?.docs?.source}}},L.parameters={...L.parameters,docs:{...L.parameters?.docs,source:{originalSource:`{
  name: "External Keycloak",
  args: {
    initial: {
      ...basics,
      mode: "externalKeycloak",
      externalKeycloak: {
        url: "https://keycloak.example.com/auth",
        realm: "camunda-platform",
        adminSecret: "keycloak-admin",
      },
    },
  },
}`,...L.parameters?.docs?.source}}},R.parameters={...R.parameters,docs:{...R.parameters?.docs,source:{originalSource:`{
  name: "Environments served with every result",
  args: {
    step: "served",
    initial: {
      ...basics,
      platformConfig: "sso",
      mode: "oidc",
      served: ["production", "staging"],
    },
  },
}`,...R.parameters?.docs?.source}}},z.parameters={...z.parameters,docs:{...z.parameters?.docs,source:{originalSource:`{
  name: "Keycloak mode preview",
  args: { step: "served" },
}`,...z.parameters?.docs?.source}}},B.parameters={...B.parameters,docs:{...B.parameters?.docs,source:{originalSource:`{
  name: "Components and versions in Keycloak mode",
  args: { step: "components", initial: { ...components, webModeler: true } },
}`,...B.parameters?.docs?.source}}},V.parameters={...V.parameters,docs:{...V.parameters?.docs,source:{originalSource:`{
  name: "Components and versions in OIDC mode",
  args: {
    step: "components",
    initial: {
      ...components,
      platformConfig: "sso",
      mode: "oidc",
      admin: { ...EMPTY_ADMIN, claimName: "sub" },
    },
  },
}`,...V.parameters?.docs?.source}}},H.parameters={...H.parameters,docs:{...H.parameters?.docs,source:{originalSource:`{
  args: {
    step: "components",
    initial: {
      ...components,
      console: false,
      releaseRef: "next",
      hub: true,
      mail: {
        ...components.mail,
        smtpHost: "smtp.example.com",
        fromAddress: "hub@example.com",
      },
    },
  },
}`,...H.parameters?.docs?.source}}},U.parameters={...U.parameters,docs:{...U.parameters?.docs,source:{originalSource:`{
  name: "Keycloak version with a warning",
  args: {
    step: "components",
    initial: { ...components, releaseRef: "warning" },
  },
}`,...U.parameters?.docs?.source}}},W.parameters={...W.parameters,docs:{...W.parameters?.docs,source:{originalSource:`{
  name: "Storage and access with no access from outside",
  args: {
    step: "storage",
    initial: {
      ...components,
      urls: { keycloak: "https://management.example.com/auth" },
    },
  },
}`,...W.parameters?.docs?.source}}},G.parameters={...G.parameters,docs:{...G.parameters?.docs,source:{originalSource:`{
  name: "Storage and access with an access option",
  args: {
    step: "storage",
    initial: {
      ...components,
      storage: {
        "management-database": [
          {
            section: "management-database",
            registration: "existing-database-configs",
            parameters: { keycloak: "keycloak-db", identity: "identity-db" },
          },
        ],
        access: [{ section: "access", registration: "gateway" }],
      },
    },
  },
}`,...G.parameters?.docs?.source}}},K.parameters={...K.parameters,docs:{...K.parameters?.docs,source:{originalSource:`{
  name: "Storage and access in the page frame",
  args: StorageAndAccessWithAnAccessOption.args,
  parameters: { layout: "fullscreen" },
  render: (args) => (
    <AppShell pathname="/fleet/planes/new">
      <div className="flex flex-col gap-6">
        {heading("New management plane")}
        <PlaneCreateHarness key={JSON.stringify(args.initial)} {...args} />
      </div>
    </AppShell>
  ),
}`,...K.parameters?.docs?.source}}},q.parameters={...q.parameters,docs:{...q.parameters?.docs,source:{originalSource:`{
  name: "Storage and access with a taken host",
  args: {
    data: {
      ...data,
      accessRequests: [
        {
          apiVersion: "plugins.camunda.io/v1alpha1",
          kind: "PluginRequest",
          metadata: { namespace: "ops", name: "plane-b-access" },
          spec: {
            claimRef: {
              kind: "CamundaManagementClusterClaim",
              name: "plane-b",
            },
            section: "access",
            registration: "gateway",
          },
          status: { outputs: { managementHost: "plane-a.mgmt.example.com" } },
        },
      ] as unknown as PlaneCreateData["accessRequests"],
    },
    step: "storage",
    initial: {
      ...components,
      storage: { access: [{ section: "access", registration: "gateway" }] },
    },
  },
}`,...q.parameters?.docs?.source}}},J.parameters={...J.parameters,docs:{...J.parameters?.docs,source:{originalSource:`{
  name: "Storage and access with a pick of a section that is gone",
  args: {
    step: "storage",
    initial: {
      ...components,
      storage: {
        "dns-zone": [{ section: "dns-zone", registration: "route53" }],
      },
    },
  },
}`,...J.parameters?.docs?.source}}},Y.parameters={...Y.parameters,docs:{...Y.parameters?.docs,source:{originalSource:`{
  name: "Storage and access with a default that keeps the resources",
  args: {
    data: {
      ...data,
      environments: data.environments.map((e) =>
        e.metadata.name === "production"
          ? { ...e, spec: { ...e.spec, deletionPolicy: "Orphan" as const } }
          : e,
      ),
    },
    step: "storage",
    initial: { ...components, storage: reviewStorage },
  },
}`,...Y.parameters?.docs?.source}}},X.parameters={...X.parameters,docs:{...X.parameters?.docs,source:{originalSource:`{
  name: "Review in direct mode",
  args: { step: "review", initial: { ...components, storage: reviewStorage } },
  play: async ({ canvasElement }) => {
    const review = within(
      within(canvasElement).getByRole("region", { name: "Review" }),
    );
    await expect(review.getByRole("button", { name: "Create" })).toBeVisible();
    await expect(review.getByRole("button", { name: "Back" })).toBeVisible();
  },
}`,...X.parameters?.docs?.source}}},Z.parameters={...Z.parameters,docs:{...Z.parameters?.docs,source:{originalSource:`{
  name: "Review in Git mode",
  args: {
    step: "review",
    mode: "git",
    initial: {
      ...components,
      namespace: {
        kind: "new",
        name: "team-plane",
        labels: { [ENVIRONMENT_LABEL]: "production", team: "platform" },
      },
      storage: reviewStorage,
    },
  },
}`,...Z.parameters?.docs?.source}}},Q.parameters={...Q.parameters,docs:{...Q.parameters?.docs,source:{originalSource:`{
  name: "Progress with every row pending",
  parameters: { controls: { disable: true } },
  render: () => (
    <PlaneProgressView
      name="plane-a"
      sections={data.sections as unknown as PluginSection[]}
    />
  ),
}`,...Q.parameters?.docs?.source}}},$.parameters={...$.parameters,docs:{...$.parameters?.docs,source:{originalSource:`{
  name: "Progress with the databases ready",
  parameters: { controls: { disable: true } },
  render: () => (
    <PlaneProgressView
      name="plane-a"
      sections={data.sections as unknown as PluginSection[]}
      claim={progressClaim}
    />
  ),
}`,...$.parameters?.docs?.source}}}})))()}En();export{F as Basics,I as BasicsWithNoEnvironment,B as ComponentsAndVersionsInKeycloakMode,V as ComponentsAndVersionsInOidcMode,R as EnvironmentsServedWithEveryResult,L as ExternalKeycloak,H as Hub,z as KeycloakModePreview,U as KeycloakVersionWithAWarning,Q as ProgressWithEveryRowPending,$ as ProgressWithTheDatabasesReady,X as ReviewInDirectMode,Z as ReviewInGitMode,K as StorageAndAccessInThePageFrame,Y as StorageAndAccessWithADefaultThatKeepsTheResources,J as StorageAndAccessWithAPickOfASectionThatIsGone,q as StorageAndAccessWithATakenHost,G as StorageAndAccessWithAnAccessOption,W as StorageAndAccessWithNoAccessFromOutside,Tn as __namedExportsOrder,wn as default};