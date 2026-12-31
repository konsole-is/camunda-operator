import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{n as t,t as n}from"./runtime-OXVNg_XM.js";import{t as r}from"./react-DZrhAQ_7.js";import{t as i}from"./jsx-runtime-CndCZlyt.js";import{t as a}from"./hooks-DbNGsdgT.js";import{a as o,c as s,x as c}from"./labels-CDoxw-wk.js";import{n as l,t as u}from"./circle-exclamation-point-jpEoxFxv.js";import{p as d}from"./release-BrKO7_nB.js";import{s as f,t as p}from"./policy-CxH6Rti3.js";import{C as m,S as h,a as ee,l as te,s as ne,x as re}from"./draft-BLG5LZ4u.js";import{i as ie,t as ae}from"./drafts-CxiBQFVj.js";import{i as oe}from"./plane-urls-D1AnbQR9.js";import{A as se,B as ce,E as le,G as ue,I as de,J as fe,L as pe,M as me,N as he,O as ge,P as g,R as _e,S as ve,T as ye,V as be,_ as xe,g as Se,h as Ce,j as we,m as Te,o as Ee,q as De,s as Oe,v as ke,x as Ae,z as je}from"./session-Ctw80EWA.js";import{r as Me}from"./text-CUiOo2BY.js";import{n as Ne,t as Pe}from"./urls-BFAelqjj.js";import{n as Fe,t as Ie}from"./locked-field-BWzAUHa4.js";import{n as Le,t as Re}from"./input-DXkXaWPV.js";import{n as ze,r as Be,t as Ve}from"./native-select-BqzGLipP.js";import{r as He,t as Ue}from"./button-DAPFX4ni.js";import{n as We}from"./secret-ref-picker-CJMOymX6.js";import{i as Ge,r as Ke}from"./not-read-S-1StbkR.js";import{a as qe,n as Je}from"./deletion-choice-CY46vhva.js";import{n as Ye,t as Xe}from"./diff-BLIgMNCc.js";import{n as Ze,t as Qe}from"./review-panel-F6LTLa2c.js";import{n as $e}from"./toast-suPmwf6k.js";import{i as et,r as tt}from"./fixtures-vek9ksKl.js";import{n as nt,t as rt}from"./precheck-line-Ci3hBSsJ.js";import{n as it,r as at,t as ot}from"./wizard-stepper-D7yVXyOE.js";import{t as st,y as ct}from"./usage-C5_OHzcY.js";import{n as lt,t as ut}from"./namespace-picker-DLOL5ypO.js";import{n as dt,t as ft}from"./claim-name-field-BroFV9eB.js";import{n as pt,t as mt}from"./environment-cards-ZblloYk4.js";import{n as ht,t as gt}from"./use-create-flow-D2EONG-I.js";import{n as _t,t as vt}from"./progress-rows-CL5ZFp2I.js";import{n as yt,t as bt}from"./use-create-review-BfdfBgJB.js";import{n as xt,t as St}from"./section-cards-C_PkjnzB.js";import{i as Ct,t as wt}from"./plane-BUY3ZnAi.js";import{n as Tt}from"./planes-table-BKkdHQMY.js";import{t as Et}from"./answered-CIYT_F8k.js";import{n as Dt,t as Ot}from"./app-shell-CXOBQQna.js";import{a as kt,i as At,l as jt,n as Mt,o as Nt,r as Pt,s as Ft}from"./served-step-BmJxPiQF.js";function It(){return(It=e((()=>{r(),We(),a()})))()}function Lt({draft:e,set:t,ctx:n,namespaces:r,clusters:i,secrets:a}){let o=(0,Rt.useId)(),s=n.environments.find(t=>t.metadata.name===e.environment),c=te(e.namespace,s);if((0,Rt.useEffect)(()=>{c!==e.namespace&&t([`namespace`],c)}),n.environments.length===0)return(0,_.jsx)(`p`,{className:`text-sm text-muted`,children:Ce});let l=s&&(s.spec.displayName||s.metadata.name),u=ye(e,n),p=n.platformConfigs.find(e=>e.metadata.name===u),m=u!==void 0&&u===s?.spec.platformConfigRef,h=n.platformConfigs.map(e=>e.metadata.name??``).sort();return(0,_.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-8`,children:[(0,_.jsx)(mt,{environments:n.environments,counts:ct(n.environments,r,i),value:e.environment,onChange:r=>{if(r===e.environment)return;t([`environment`],r),t([`namespace`],void 0);let i=n.environments.find(e=>e.metadata.name===r);e.releaseRef&&!d(e.releaseRef,i)&&t([`releaseRef`],void 0)}}),(0,_.jsx)(ft,{value:e.name,errors:re(e.name,n.takenNames),hosts:[],hostsLabel:`The plane gets these hosts:`,onChange:e=>t([`name`],e)}),s?(0,_.jsx)(ut,{namespaces:r.map(e=>({name:e.metadata?.name??``,environment:f(e,n.environments).environment?.metadata.name})),environment:ne(s),defaultValue:e.namespace,onChange:(e,n)=>t([`namespace`],n.length?void 0:e)},e.environment??``):(0,_.jsxs)(`section`,{className:`flex min-w-0 flex-col gap-3`,children:[(0,_.jsx)(`h3`,{className:`font-heading text-base font-semibold`,children:`Namespace`}),(0,_.jsx)(`p`,{className:`text-sm text-muted`,children:`Choose an environment first.`})]}),l&&(0,_.jsx)(`p`,{className:`border-l-2 border-accent pl-3 text-sm text-text-2`,children:e.namespace?`Policy from the ${l} environment (namespace ${e.namespace.name}).`:`Policy from the ${l} environment.`}),(0,_.jsxs)(`div`,{className:`flex max-w-md flex-col gap-1`,children:[(0,_.jsx)(`label`,{htmlFor:`${o}-config`,className:`font-heading text-base font-semibold`,children:`Platform config`}),(0,_.jsxs)(Ve,{id:`${o}-config`,value:u??``,"aria-describedby":m?`${o}-config-note`:void 0,onChange:e=>t([`platformConfig`],e.target.value||void 0),children:[!p&&(0,_.jsx)(ze,{value:u??``,children:`Pick a platform config`}),h.map(e=>(0,_.jsx)(ze,{value:e,children:e},e))]}),m&&l&&(0,_.jsx)(`p`,{id:`${o}-config-note`,className:`text-sm text-muted`,children:`Default from the ${l} environment.`})]}),(0,_.jsx)(kt,{value:e.mode,platformConfig:p,onChange:e=>t([`mode`],e)}),e.mode===`externalKeycloak`&&(0,_.jsx)(At,{value:e.externalKeycloak,secrets:a,namespaceIsNew:e.namespace?.kind===`new`,onChange:e=>t([`externalKeycloak`],e)})]})}var _,Rt;function zt(){return(zt=e((()=>{_=i(),Rt=r(),dt(),pt(),lt(),Be(),h(),ee(),ke(),p(),st(),Nt()})))()}function Bt(e,t){let n=e?.status,r=e&&Oe(e),i={id:`environment`,label:`Environment and policy`,...n?.environment&&{detail:n.environment},checks:[{label:`Policy`,condition:r?Wt(r):n?.environment?{status:`True`}:void 0}]},a=Ht(t,`managementDatabases`),o=Ht(t,`externalAccess`),s=(e?.spec.plugins??[]).filter(e=>e.section!==a&&e.section!==o),c=e=>s.filter(t=>t.section===e).length,l=(e?.spec.plugins??[]).some(e=>e.section===o),u=n?.conditions?.find(e=>e.type===Gt);return[i,Vt(`database`,`Databases`,a,e),...l?[Vt(`access`,`Access`,o,e)]:[],...s.map(({section:n,registration:r})=>{let i=t.find(e=>e.metadata.name===n)?.spec.label??n;return Vt(`section:${n}/${r}`,c(n)>1?`${i}: ${r}`:i,n,e,r)}),{id:`managementCluster`,label:`Management cluster`,checks:[{label:`Ready`,condition:u&&Wt(u)}]}]}function Vt(e,t,n,r,i){let a=r?.status?.requests?.find(e=>e.section===n&&(i===void 0||e.registration===i));return{id:e,label:t,...a&&{detail:a.name},checks:[{label:`Outputs`,condition:Ut(a?.outputsReady)},{label:`Ready`,condition:Ut(a?.ready)}]}}function Ht(e,t){return e.find(e=>e.spec.slot===t)?.metadata.name}function Ut(e){return e===`True`||e===`False`||e===`Unknown`?{status:e}:void 0}function Wt(e){return{status:e.status,...e.reason!==void 0&&{reason:e.reason},...e.message!==void 0&&{message:e.message}}}var Gt;function Kt(){return(Kt=e((()=>{Ee(),Gt=`ManagementClusterReady`})))()}function qt({name:e,claim:t,sections:n}){let r=(0,Jt.useId)(),i=t?.status?.conditions?.find(e=>e.type===Yt);return(0,v.jsxs)(`section`,{"aria-labelledby":r,className:`flex max-w-3xl min-w-0 flex-col gap-4`,children:[(0,v.jsx)(`h2`,{id:r,className:`font-heading text-base font-semibold`,children:`Creating the management plane ${e}`}),(0,v.jsx)(vt,{ready:i,rows:Bt(t,n)}),t&&(0,v.jsx)(rt,{claim:t})]})}var v,Jt,Yt;function Xt(){return(Xt=e((()=>{v=i(),Jt=r(),nt(),_t(),a(),Kt(),Yt=`Ready`})))()}function Zt({change:e,claim:t,draft:n,ctx:r,mode:i,preview:a,create:o,onWritten:s,blocked:c=!1,onBack:l}){let{refusals:d,pending:f,confirm:p}=yt({change:e,preview:a,create:o,onWritten:s,blocked:c}),m=at();return(0,y.jsx)(Qe,{diffLabel:`The claim`,lines:Ye(void 0,t),effects:Qt(n,r,t),caution:n.console?$t:void 0,notices:d.length>0&&(0,y.jsxs)(`div`,{role:`alert`,className:`flex gap-3 rounded-md border border-bad/40 bg-bad/10 p-3 text-sm text-text`,children:[(0,y.jsx)(u,{"aria-hidden":!0,className:`mt-0.5 size-4 shrink-0 text-bad`}),(0,y.jsx)(`ul`,{className:`flex flex-col gap-1`,children:d.map((e,t)=>(0,y.jsx)(`li`,{children:e},t))})]}),mode:i,confirmLabel:`Create`,pending:f,describedBy:m,onConfirm:p,onCancel:l})}function Qt(e,t,n){let{name:r,namespace:i}=n.metadata,a=e=>t.registrations.find(t=>t.metadata.name===e)?.spec.label??e,o=he(t.sections)?.metadata.name,s=je(e).find(e=>e.section===o),c=se(e);return[...e.namespace?.kind===`new`?[`Creates the namespace ${i}.`]:[],`Creates the claim ${r}.`,...s?[`Requests the databases: ${a(s.registration)}.`]:[],...c?[`Requests access: ${a(c.registration)}.`]:[],`Creates the CamundaManagementCluster ${r}.`,`The plane writes the contract ${we(e)}.`]}var y,$t;function en(){return(en=e((()=>{y=i(),l(),bt(),Ze(),it(),Xe(),g(),$t=`Each cluster that attaches restarts its pods once, because it gets the Console settings.`})))()}function tn({draft:e,set:t,ctx:n,objects:r,onSectionErrors:i}){let a=(0,rn.useId)(),o=fe(e),s=_e(e,n,r),c=oe(o),l=de(e,n),u=t=>e.storage[t.name]?.[0],d=e=>(n,r)=>{t([`storage`,e],n),i(e,r)},f=ie(ce(e,n)),p=e=>{t([`storage`,e],[]),i(e,[])},m=s.databases&&u(s.databases),h=me(o).map(t=>`${e.name}-${ge[t]}`);return(0,b.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-8`,children:[f.map(e=>(0,b.jsxs)(`div`,{className:`flex flex-col gap-3 rounded-md border border-warn/40 bg-warn/10 p-3 text-sm text-text sm:flex-row sm:items-center sm:justify-between`,children:[(0,b.jsx)(`span`,{children:`The section ${e} is no longer offered. Its pick does not apply.`}),(0,b.jsx)(Ue,{variant:`outline`,size:`sm`,onClick:()=>p(e),children:`Remove the ${e} pick`})]},e)),s.databases&&(0,b.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-3`,children:[(0,b.jsx)(nn,{view:s.databases,draft:e,onChange:d(s.databases.name)}),m?.registration===an&&(0,b.jsx)(`p`,{className:`text-sm text-text-2`,children:`Creates one DatabaseServer ${e.name}-db and one Database for each app that runs: ${Me(h)}.`}),m?.registration===`existing-database-configs`&&(0,b.jsx)(`p`,{className:`text-sm text-text-2`,children:`Uses the DatabaseConfigs that you pick. Each app needs its own.`})]}),(0,b.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-3`,children:[s.access&&(0,b.jsx)(nn,{view:s.access,draft:e,onChange:d(s.access.name)}),se(e)?l&&(0,b.jsxs)(`div`,{className:`flex flex-col gap-3`,children:[(0,b.jsx)(Ie,{label:`Hostname`,value:(0,b.jsx)(`span`,{className:`font-mono`,children:l.host}),reason:`From the pattern ${l.pattern}.`}),(0,b.jsx)(`ul`,{"aria-label":`URLs`,className:`flex flex-col divide-y divide-divider rounded-md border border-border text-sm`,children:Object.entries(Pe(l.host,c)).map(([e,t])=>(0,b.jsxs)(`li`,{className:`flex flex-col gap-0.5 px-3 py-2 sm:flex-row sm:gap-4`,children:[(0,b.jsx)(`span`,{className:`text-text-2 sm:w-48`,children:c.find(t=>t.id===e)?.label}),(0,b.jsx)(`span`,{className:`font-mono break-all text-text`,children:t})]},e))}),(0,b.jsx)(`p`,{className:`text-xs text-muted`,children:`Paths are fixed. Each app serves under its path.`})]}):(0,b.jsx)(`div`,{className:`flex max-w-md flex-col gap-4`,children:c.map(n=>(0,b.jsxs)(`div`,{className:`flex flex-col gap-1`,children:[(0,b.jsx)(`label`,{htmlFor:`${a}-${n.id}`,className:`text-sm font-medium text-text`,children:`${n.label} URL`}),(0,b.jsx)(Re,{id:`${a}-${n.id}`,type:`url`,required:!0,value:e.urls[n.id]??``,placeholder:n.placeholder,autoComplete:`off`,spellCheck:!1,className:`font-mono`,onChange:e=>t([`urls`,n.id],e.target.value)})]},n.id))})]}),s.others?.map(t=>(0,b.jsx)(nn,{view:t,draft:e,onChange:d(t.name)},t.name)),(0,b.jsx)(Je,{subject:`management plane`,choice:pe(e,n,r),onChange:e=>t([`deletionPolicy`],e)}),(0,b.jsxs)(`section`,{className:`flex max-w-md min-w-0 flex-col gap-1`,children:[(0,b.jsx)(`label`,{htmlFor:`${a}-contract`,className:`font-heading text-base font-semibold`,children:`Contract name`}),(0,b.jsx)(`p`,{id:`${a}-contract-hint`,className:`text-sm text-muted`,children:`The ManagementAuthConfig that Optimize reads. Empty means the plane name.`}),(0,b.jsx)(Re,{id:`${a}-contract`,value:e.contractName,placeholder:e.name,autoComplete:`off`,spellCheck:!1,"aria-describedby":`${a}-contract-hint`,onChange:e=>t([`contractName`],e.target.value)})]})]})}function nn({view:e,draft:t,onChange:n}){let r=JSON.stringify(e),i=(0,rn.useMemo)(()=>JSON.parse(r),[r]),a=Object.hasOwn(t.storage,e.name);return(0,b.jsx)(St,{section:i,defaultValue:a?t.storage[e.name]:void 0,onChange:n})}var b,rn,an;function on(){return(on=e((()=>{b=i(),rn=r(),qe(),Fe(),xt(),He(),Le(),ae(),De(),g(),Ne(),an=`management-database-server`})))()}function sn(e,t){return{environments:e.environments,platformConfigs:e.platformConfigs,takenNames:t.namespace?.kind===`existing`?m(t.namespace.name,e.sources.claims,e.sources.clusters):[],namespaces:e.namespaces.map(t=>({name:t.metadata?.name??``,environment:f(t,e.environments).environment?.metadata.name})),releases:e.releases,sections:e.sections,registrations:e.registrations,accessRequests:e.accessRequests,authConfigs:e.authConfigs,planeClaims:un(e.sources.claims)}}function cn(e,t,n={},r={},i){let a=e=>`The fleet manager could not read the ${e.kind} objects: ${e.message}`,o=n.errors??[],s=o.filter(e=>S.includes(e.kind)),c=o.filter(e=>!S.includes(e.kind)),l=e=>{let t=(n.stale??[]).filter(t=>S.includes(t)===e&&!o.some(e=>e.kind===t));return t.length>0?[Ge(t)]:[]},u=e=>i&&(e.namespace?.kind===`existing`?i:[]);return dn.map(n=>({...n,check:i=>{let o=sn(e,i);switch(n.id){case`basics`:return[...c.map(a),...l(!1),...Se(i,o,u(i))];case`served`:return le(i,o,t);case`components`:return xe(i,o,u(i));case`storage`:{let t=_e(i,o,e.objects);return[...s.map(a),...l(!0),...be(i,o,r,t,e.objects)]}default:return[]}}}))}function ln({current:e,draft:t,set:n,models:r,secrets:i,onSelectorErrors:a,onSectionErrors:o,review:s}){let c=sn(r,t);return e===`review`&&s?(0,x.jsx)(Zt,{change:ve(t,c),claim:Ae(t,c),draft:t,ctx:c,...s}):e===`storage`?(0,x.jsx)(tn,{draft:t,set:n,ctx:c,objects:r.objects,onSectionErrors:o}):e===`components`?(0,x.jsx)(Ft,{draft:t,set:n,ctx:c,secrets:i}):e===`served`?(0,x.jsx)(Mt,{draft:t,set:n,ctx:c,namespaces:r.namespaces,clusters:r.clusters,planes:r.planes,onSelectorErrors:a}):(0,x.jsx)(Lt,{draft:t,set:n,ctx:c,namespaces:r.namespaces,clusters:r.clusters,secrets:i})}function un(e){return e}var x,S,dn;function fn(){return(fn=e((()=>{x=i(),r(),gt(),It(),$e(),Ke(),it(),Tt(),h(),c(),p(),Et(),a(),ke(),g(),jt(),zt(),Xt(),en(),Pt(),on(),S=[`PluginSection`,`PluginRegistration`,`PluginRequest`,`ManagementAuthConfig`,`DatabaseServerClass`,`DatabaseConfig`],dn=[{id:`basics`,label:`Basics`},{id:`served`,label:`Environments served`},{id:`components`,label:`Components and versions`},{id:`storage`,label:`Storage and access`},{id:`review`,label:`Review`}]})))()}function pn({data:e,initial:t,step:n,...r}){let i={environments:e.environments,namespaces:e.namespaces,clusters:e.clusters,platformConfigs:e.platformConfigs,releases:e.releases,sections:e.sections,registrations:e.registrations,accessRequests:e.accessRequests,authConfigs:e.authConfigs.map(e=>e.metadata?.name??``),objects:{DatabaseServerClass:e.databaseServerClasses,DatabaseConfig:e.databaseConfigs},planes:Ct(e.planes),sources:e.planes},[a,o]=(0,mn.useState)([]),[s,c]=(0,mn.useState)({}),l=cn(i,a,{},s),u=ht({steps:l,initial:t}),d=l.slice(0,l.findIndex(e=>e.id===n)+1);return(0,C.jsx)(ot,{steps:l.map(e=>({id:e.id,label:e.label,errors:d.includes(e)?e.check?.(u.draft):void 0})),current:n,children:(0,C.jsx)(ln,{current:n,draft:u.draft,set:u.set,models:i,secrets:[{name:`keycloak-admin`,keys:[`password`,`username`]}],onSelectorErrors:o,onSectionErrors:(e,t)=>c(n=>({...n,[e]:t})),review:r})})}var C,mn,hn,w,gn,_n,vn,T,E,D,yn,bn,xn,O,k,A,j,M,N,P,Sn,Cn,F,I,L,R,z,B,V,H,U,W,G,K,q,J,Y,X,Z,Q,$,wn;function Tn(){return(Tn=e((()=>{n(),C=i(),mn=r(),gt(),Dt(),et(),it(),wt(),c(),De(),ke(),fn(),Xt(),t(),{expect:hn,fn:w,within:gn}=__STORYBOOK_MODULE_TEST__,_n=(e,t,n,r)=>({apiVersion:`fleet.camunda.io/v1alpha1`,kind:`Environment`,metadata:{name:e},spec:{displayName:t,color:n,...r&&{platformConfigRef:r},managementReleases:{allowed:[`standard`,`next`,`warning`],default:`standard`},namespaceCreation:{allowed:!0,requiredLabelKeys:[`team`]},sections:{"management-database":{required:!0,allowed:[`existing-database-configs`,`management-database-server`],default:`management-database-server`},access:{allowed:[`gateway`]}},databaseServerClasses:[`cloudnative-pg`],parameters:{"management-database-server":{class:{claimEditable:!0,value:`cloudnative-pg`},overrides:{claimEditable:!0}},"existing-database-configs":{keycloak:{claimEditable:!0},identity:{claimEditable:!0},webModeler:{claimEditable:!0}}}}}),vn=(e,t,n,r,i,a)=>({apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginSection`,metadata:{name:e},spec:{appliesTo:[`CamundaManagementClusterClaim`],label:t,description:n,selection:`One`,slot:r,order:i,...a&&{emptyOptionLabel:a}}}),T=(e,t,n,r)=>({apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginRegistration`,metadata:{name:e},spec:{mode:`Optional`,label:t,description:n,deletionPolicies:[`Delete`],serviceAccount:{name:e,namespace:`plugins`},...r},status:{conditions:[`Accepted`,`Ready`].map(e=>({type:e,status:`True`,reason:`Ready`,message:``,lastTransitionTime:`2026-11-10T00:00:00Z`}))}}),E={name:`camunda-operator`,version:`0.0.0`},D=e=>({type:`string`,minLength:1,title:e}),yn={type:`object`,properties:{cpu:{type:`string`},memory:{type:`string`}}},bn={type:`object`,title:`Size`,properties:{resources:{type:`object`,properties:{requests:yn,limits:yn}},instanceClass:{type:`string`}}},xn={apiVersion:`core.camunda.io/v1`,kind:`DatabaseServerClass`,metadata:{name:`cloudnative-pg`},spec:{controller:`camunda.io/cloudnative-pg`,sizes:[{name:`small`,description:`For development.`,size:{resources:{requests:{cpu:`1`,memory:`2Gi`}}}},{name:`large`,description:`For production.`,size:{resources:{requests:{cpu:`4`,memory:`16Gi`}}}}]},status:{conditions:[{type:`Accepted`,status:`True`,reason:`Accepted`,message:``,lastTransitionTime:`2026-11-10T00:00:00Z`}]}},O=e=>({apiVersion:`core.camunda.io/v1`,kind:`DatabaseConfig`,metadata:{namespace:`platform`,name:e},spec:{}}),k=(e,t)=>({apiVersion:`v1`,kind:`Namespace`,metadata:{name:e,...t&&{labels:{"fleet.camunda.io/environment":t}}}}),A=(e,t,n={})=>({apiVersion:`core.camunda.io/v1`,kind:`CamundaCluster`,metadata:{namespace:e,name:t,...n.holder&&{annotations:{"camunda.io/management-cluster":n.holder}}},spec:n.config===``?{}:{platformConfigRef:n.config??`basic-auth`},...n.gateway!==!1&&{status:{gateway:{grpcEndpoint:`${t}-gateway.${e}.svc:26500`,restEndpoint:`http://${t}-gateway.${e}.svc:8080`}}}}),j={environments:[_n(`production`,`Production`,`#2E7D32`,`basic-auth`),_n(`staging`,`Staging`,`#F9A825`,`basic-auth`)],namespaces:[k(`platform`,`production`),k(`team-orders`,`production`),k(`team-billing`,`production`),k(`team-search`,`staging`),k(`sandbox`)],clusters:[A(`team-orders`,`orders`),A(`team-billing`,`billing`,{holder:`ops/plane-legacy`}),A(`team-orders`,`orders-next`,{gateway:!1}),A(`team-billing`,`billing-sso`,{config:`sso`}),A(`team-search`,`search`,{config:``})],platformConfigs:[{apiVersion:`core.camunda.io/v1`,kind:`CamundaPlatformConfig`,metadata:{name:`basic-auth`},spec:{}},{apiVersion:`core.camunda.io/v1`,kind:`CamundaPlatformConfig`,metadata:{name:`sso`},spec:{auth:{method:`oidc`,oidc:{issuerUrl:`https://login.example.com/realms/camunda`}}}}],releases:[{metadata:{name:`standard`},spec:{identity:{version:`8.9.14`},console:{version:`8.9.133`},webModeler:{version:`8.9.15`},keycloak:{version:`26.6.4`},databaseServer:{version:`17`}}},{metadata:{name:`next`},spec:{identity:{version:`8.10.7`},hub:{version:`8.10.9`},keycloak:{version:`26.6.4`},databaseServer:{version:`17`}}},{metadata:{name:`warning`},spec:{identity:{version:`8.9.14`},console:{version:`8.9.133`},keycloak:{version:`26.7.0`}}}],sections:[vn(`management-database`,`Databases`,`The databases of Keycloak, Management Identity, Web Modeler and Hub.`,`managementDatabases`,80),vn(`access`,`Access`,`How users and clients reach the cluster or the management plane from outside.`,`externalAccess`,60,`No access from outside`)],registrations:[T(`management-database-server`,`New PostgreSQL server`,`Runs a PostgreSQL server with one database for each component of the management plane.`,{sections:[`management-database`],controller:E,parameters:{type:`object`,required:[`class`,`releaseRef`],properties:{class:{type:`string`,minLength:1,title:`Class`},releaseRef:{type:`string`},databases:{type:`array`,items:{type:`string`}},overrides:{type:`object`,title:`Overrides`,properties:{size:bn,instances:{type:`integer`,minimum:1,title:`Instances`},storageSize:{type:`string`,title:`Storage size`}}}}}}),T(`existing-database-configs`,`Existing databases`,`Uses DatabaseConfigs that are already in the namespace, one for each component.`,{sections:[`management-database`],controller:E,parameters:{type:`object`,properties:{keycloak:D(`Keycloak`),identity:D(`Management Identity`),webModeler:D(`Web Modeler`)}}}),T(`gateway`,`Gateway`,`Routes the plane through the shared Gateway.`,{sections:[`access`],parameterValues:{managementHostnamePattern:`{name}.mgmt.example.com`}})],accessRequests:[],authConfigs:[{apiVersion:`core.camunda.io/v1`,kind:`ManagementAuthConfig`,metadata:{name:`plane-legacy`}}],databaseServerClasses:[xn],databaseConfigs:[O(`keycloak-db`),O(`identity-db`),O(`modeler-db`)],planes:{clusters:[{apiVersion:`core.camunda.io/v1`,kind:`CamundaManagementCluster`,metadata:{namespace:`ops`,name:`plane-legacy`,labels:{[o]:`plane-legacy`}},spec:{identityProvider:{keycloak:{}}}}],claims:[{apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaManagementClusterClaim`,metadata:{namespace:`ops`,name:`plane-legacy`},spec:{environments:[`staging`],management:{identityProvider:{keycloak:{}}}}}],namespaces:[],environments:[]}},M={...Te,environment:`production`,name:`plane-a`,namespace:{kind:`existing`,name:`platform`},mode:`keycloak`},N={...M,admin:{...ue,username:`admin`,email:`admin@example.com`},console:!0},P={"management-database":[{section:`management-database`,registration:`management-database-server`,parameters:{class:`cloudnative-pg`,overrides:{size:{resources:{requests:{cpu:`1`,memory:`2Gi`}}},storageSize:`20Gi`}}}],access:[{section:`access`,registration:`gateway`}]},Sn={apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaManagementClusterClaim`,metadata:{namespace:`platform`,name:`plane-a`,generation:1},spec:{environments:[`production`],management:{identityProvider:{keycloak:{}},identity:{admin:{}}},releaseRef:`standard`,plugins:P[`management-database`]},status:{environment:`production`,requests:[{section:`management-database`,registration:`management-database-server`,name:`plane-a-management-database`,outputsReady:`True`,ready:`True`}],conditions:[{type:`Ready`,status:`False`,reason:`Creating`,message:`The CamundaManagementCluster plane-a has not reported Ready yet.`,lastTransitionTime:`2026-11-10T00:00:00Z`},{type:`ManagementClusterReady`,status:`False`,reason:`Creating`,message:`The CamundaManagementCluster plane-a has not reported Ready yet.`,lastTransitionTime:`2026-11-10T00:00:00Z`}]}},Cn={title:`planes/create/PlaneCreateFlow`,component:pn,args:{data:j,initial:M,step:`basics`,mode:`direct`,preview:w(async()=>({objects:[],errors:[]})),create:w(async()=>({ok:!0,mode:`direct`})),onWritten:w(),onBack:w()},render:e=>(0,C.jsx)(pn,{...e},JSON.stringify(e.initial))},F={name:`Basics`},I={name:`Basics with no Environment`,args:{data:{...j,environments:[]},initial:Te}},L={name:`External Keycloak`,args:{initial:{...M,mode:`externalKeycloak`,externalKeycloak:{url:`https://keycloak.example.com/auth`,realm:`camunda-platform`,adminSecret:`keycloak-admin`}}}},R={name:`Environments served with every result`,args:{step:`served`,initial:{...M,platformConfig:`sso`,mode:`oidc`,served:[`production`,`staging`]}}},z={name:`Keycloak mode preview`,args:{step:`served`}},B={name:`Components and versions in Keycloak mode`,args:{step:`components`,initial:{...N,webModeler:!0}}},V={name:`Components and versions in OIDC mode`,args:{step:`components`,initial:{...N,platformConfig:`sso`,mode:`oidc`,admin:{...ue,claimName:`sub`}}}},H={args:{step:`components`,initial:{...N,console:!1,releaseRef:`next`,hub:!0,mail:{...N.mail,smtpHost:`smtp.example.com`,fromAddress:`hub@example.com`}}}},U={name:`Keycloak version with a warning`,args:{step:`components`,initial:{...N,releaseRef:`warning`}}},W={name:`Storage and access with no access from outside`,args:{step:`storage`,initial:{...N,urls:{keycloak:`https://management.example.com/auth`}}}},G={name:`Storage and access with an access option`,args:{step:`storage`,initial:{...N,storage:{"management-database":[{section:`management-database`,registration:`existing-database-configs`,parameters:{keycloak:`keycloak-db`,identity:`identity-db`}}],access:[{section:`access`,registration:`gateway`}]}}}},K={name:`Storage and access in the page frame`,args:G.args,parameters:{layout:`fullscreen`},render:e=>(0,C.jsx)(Ot,{pathname:`/fleet/planes/new`,children:(0,C.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[tt(`New management plane`),(0,C.jsx)(pn,{...e},JSON.stringify(e.initial))]})})},q={name:`Storage and access with a taken host`,args:{data:{...j,accessRequests:[{apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginRequest`,metadata:{namespace:`ops`,name:`plane-b-access`},spec:{claimRef:{kind:`CamundaManagementClusterClaim`,name:`plane-b`},section:`access`,registration:`gateway`},status:{outputs:{managementHost:`plane-a.mgmt.example.com`}}}]},step:`storage`,initial:{...N,storage:{access:[{section:`access`,registration:`gateway`}]}}}},J={name:`Storage and access with a pick of a section that is gone`,args:{step:`storage`,initial:{...N,storage:{"dns-zone":[{section:`dns-zone`,registration:`route53`}]}}}},Y={name:`Storage and access with a default that keeps the resources`,args:{data:{...j,environments:j.environments.map(e=>e.metadata.name===`production`?{...e,spec:{...e.spec,deletionPolicy:`Orphan`}}:e)},step:`storage`,initial:{...N,storage:P}}},X={name:`Review in direct mode`,args:{step:`review`,initial:{...N,storage:P}},play:async({canvasElement:e})=>{let t=gn(gn(e).getByRole(`region`,{name:`Review`}));await hn(t.getByRole(`button`,{name:`Create`})).toBeVisible(),await hn(t.getByRole(`button`,{name:`Back`})).toBeVisible()}},Z={name:`Review in Git mode`,args:{step:`review`,mode:`git`,initial:{...N,namespace:{kind:`new`,name:`team-plane`,labels:{[s]:`production`,team:`platform`}},storage:P}}},Q={name:`Progress with every row pending`,parameters:{controls:{disable:!0}},render:()=>(0,C.jsx)(qt,{name:`plane-a`,sections:j.sections})},$={name:`Progress with the databases ready`,parameters:{controls:{disable:!0}},render:()=>(0,C.jsx)(qt,{name:`plane-a`,sections:j.sections,claim:Sn})},wn=[`Basics`,`BasicsWithNoEnvironment`,`ExternalKeycloak`,`EnvironmentsServedWithEveryResult`,`KeycloakModePreview`,`ComponentsAndVersionsInKeycloakMode`,`ComponentsAndVersionsInOidcMode`,`Hub`,`KeycloakVersionWithAWarning`,`StorageAndAccessWithNoAccessFromOutside`,`StorageAndAccessWithAnAccessOption`,`StorageAndAccessInThePageFrame`,`StorageAndAccessWithATakenHost`,`StorageAndAccessWithAPickOfASectionThatIsGone`,`StorageAndAccessWithADefaultThatKeepsTheResources`,`ReviewInDirectMode`,`ReviewInGitMode`,`ProgressWithEveryRowPending`,`ProgressWithTheDatabasesReady`],F.parameters={...F.parameters,docs:{...F.parameters?.docs,source:{originalSource:`{ name: "Basics" }`,...F.parameters?.docs?.source}}},I.parameters={...I.parameters,docs:{...I.parameters?.docs,source:{originalSource:`{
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
}`,...$.parameters?.docs?.source}}}})))()}Tn();export{F as Basics,I as BasicsWithNoEnvironment,B as ComponentsAndVersionsInKeycloakMode,V as ComponentsAndVersionsInOidcMode,R as EnvironmentsServedWithEveryResult,L as ExternalKeycloak,H as Hub,z as KeycloakModePreview,U as KeycloakVersionWithAWarning,Q as ProgressWithEveryRowPending,$ as ProgressWithTheDatabasesReady,X as ReviewInDirectMode,Z as ReviewInGitMode,K as StorageAndAccessInThePageFrame,Y as StorageAndAccessWithADefaultThatKeepsTheResources,J as StorageAndAccessWithAPickOfASectionThatIsGone,q as StorageAndAccessWithATakenHost,G as StorageAndAccessWithAnAccessOption,W as StorageAndAccessWithNoAccessFromOutside,wn as __namedExportsOrder,Cn as default};