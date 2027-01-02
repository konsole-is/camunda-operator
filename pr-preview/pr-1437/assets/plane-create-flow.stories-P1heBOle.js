import{n as e}from"./rolldown-runtime-BFuRBzZv.js";import{n as t,t as n}from"./runtime-C8xLgfVL.js";import{t as r}from"./react-CZ2p1054.js";import{t as i}from"./jsx-runtime-CGaD2xCj.js";import{t as a}from"./hooks-DbqAMrLt.js";import{a as o,c as s,x as c}from"./labels-BCdMnIH1.js";import{n as l,t as u}from"./circle-exclamation-point-DUNrBw1a.js";import{r as d,t as f}from"./button-BbZ3pDEg.js";import{p}from"./release-bfK6JC4A.js";import{s as m,t as h}from"./policy-BD_3ldi2.js";import{C as ee,S as te,a as ne,l as re,s as ie,x as ae}from"./draft-BRfQe6_d.js";import{i as oe,t as se}from"./drafts-BZu4_Xb8.js";import{i as ce}from"./plane-urls-CLsrqfKS.js";import{A as le,B as ue,E as de,F,H as et,L as tt,M as nt,N as rt,O as it,P as at,R as ot,S as st,T as ct,U as lt,V as ut,X as dt,Y as en,_ as tn,g as nn,h as rn,j as an,m as on,o as sn,q as cn,s as ln,v as un,x as dn,z as er}from"./session-xilh9wN3.js";import{n as tr,r as nr}from"./text-CsAIGkEu.js";import{n as rr,t as ir}from"./urls-DmVU83aX.js";import{n as ar,t as or}from"./locked-field-BeRxaEcN.js";import{n as sr,t as cr}from"./input-CjSsoRsx.js";import{n as lr,r as ur,t as dr}from"./native-select-DrR5edzW.js";import{n as ei}from"./secret-ref-picker-TdhyuAB3.js";import{i as ti,r as ni}from"./not-read-D38qe2O2.js";import{a as ri,n as ii}from"./deletion-choice-CurFIT07.js";import{n as ai,t as oi}from"./diff-BpAic7pv.js";import{n as si,t as ci}from"./review-panel-fCEM2g3G.js";import{n as li}from"./toast-DtoWKLj4.js";import{i as ui,r as di}from"./fixtures-Du8jyjKP.js";import{n as ea,t as ta}from"./precheck-line-DWGNq3av.js";import{n as na,r as ra,t as ia}from"./wizard-stepper-C5tbkTWe.js";import{t as aa,y as oa}from"./usage-C45oEB6n.js";import{n as sa,t as ca}from"./namespace-picker-BGWNxqF9.js";import{n as la,t as ua}from"./claim-name-field-J1jGp6q8.js";import{n as da,t as eo}from"./environment-cards-B8_BH5KZ.js";import{n as to,t as no}from"./use-create-flow-BZzOfkTD.js";import{n as ro,t as io}from"./progress-rows-8FOcuUbI.js";import{n as ao,t as oo}from"./use-create-review-Ctr1O0Az.js";import{n as so,t as co}from"./section-cards-6wasB0GI.js";import{i as lo,t as uo}from"./plane-Yxzg_snJ.js";import{n as es}from"./planes-table-C5-dVile.js";import{t as ts}from"./answered-cIoQboxg.js";import{n as ns,t as rs}from"./app-shell-uv5YLN1I.js";import{a as is,i as as,l as os,n as ss,o as cs,r as ls,s as us}from"./served-step-Cs94SlFK.js";function ds(){return(ds=e((()=>{r(),ei(),a()})))()}function ec({draft:e,set:t,ctx:n,namespaces:r,clusters:i,secrets:a}){let o=(0,tc.useId)(),s=n.environments.find(t=>t.metadata.name===e.environment),c=re(e.namespace,s);if((0,tc.useEffect)(()=>{c!==e.namespace&&t([`namespace`],c)}),n.environments.length===0)return(0,_.jsx)(`p`,{className:`text-sm text-muted`,children:rn});let l=s&&(s.spec.displayName||s.metadata.name),u=ct(e,n),d=n.platformConfigs.find(e=>e.metadata.name===u),f=u!==void 0&&u===s?.spec.platformConfigRef,h=n.platformConfigs.map(e=>e.metadata.name??``).sort();return(0,_.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-8`,children:[(0,_.jsx)(eo,{environments:n.environments,counts:oa(n.environments,r,i),value:e.environment,onChange:r=>{if(r===e.environment)return;t([`environment`],r),t([`namespace`],void 0);let i=n.environments.find(e=>e.metadata.name===r);e.releaseRef&&!p(e.releaseRef,i)&&t([`releaseRef`],void 0)}}),(0,_.jsx)(ua,{value:e.name,errors:ae(e.name,n.takenNames),hosts:[],hostsLabel:`The plane gets these hosts:`,onChange:e=>t([`name`],e)}),s?(0,_.jsx)(ca,{namespaces:r.map(e=>({name:e.metadata?.name??``,environment:m(e,n.environments).environment?.metadata.name})),environment:ie(s),defaultValue:e.namespace,onChange:(e,n)=>t([`namespace`],n.length?void 0:e)},e.environment??``):(0,_.jsxs)(`section`,{className:`flex min-w-0 flex-col gap-3`,children:[(0,_.jsx)(`h3`,{className:`font-heading text-base font-semibold`,children:`Namespace`}),(0,_.jsx)(`p`,{className:`text-sm text-muted`,children:`Choose an environment first.`})]}),l&&(0,_.jsx)(`p`,{className:`border-l-2 border-accent pl-3 text-sm text-text-2`,children:e.namespace?`Policy from the ${l} environment (namespace ${e.namespace.name}).`:`Policy from the ${l} environment.`}),(0,_.jsxs)(`div`,{className:`flex max-w-md flex-col gap-1`,children:[(0,_.jsx)(`label`,{htmlFor:`${o}-config`,className:`font-heading text-base font-semibold`,children:`Platform config`}),(0,_.jsxs)(dr,{id:`${o}-config`,value:u??``,"aria-describedby":f?`${o}-config-note`:void 0,onChange:e=>t([`platformConfig`],e.target.value||void 0),children:[!d&&(0,_.jsx)(lr,{value:u??``,children:`Pick a platform config`}),h.map(e=>(0,_.jsx)(lr,{value:e,children:e},e))]}),f&&l&&(0,_.jsx)(`p`,{id:`${o}-config-note`,className:`text-sm text-muted`,children:`Default from the ${l} environment.`})]}),(0,_.jsx)(is,{value:e.mode,platformConfig:d,onChange:e=>t([`mode`],e)}),e.mode===`externalKeycloak`&&(0,_.jsx)(as,{value:e.externalKeycloak,secrets:a,namespaceIsNew:e.namespace?.kind===`new`,onChange:e=>t([`externalKeycloak`],e)})]})}var _,tc;function nc(){return(nc=e((()=>{_=i(),tc=r(),la(),da(),sa(),ur(),te(),ne(),un(),h(),aa(),cs()})))()}function rc(e,t,n,r,i){let a=r?.status?.requests?.find(e=>e.section===n&&(i===void 0||e.registration===i));return{id:e,label:t,...a&&{detail:a.name},checks:[{label:`Outputs`,condition:ac(a?.outputsReady)},{label:`Ready`,condition:ac(a?.ready)}]}}function ic(e,t){return e.find(e=>e.spec.slot===t)?.metadata.name}function ac(e){return e===`True`||e===`False`||e===`Unknown`?{status:e}:void 0}function oc(e){return{status:e.status,...e.reason!==void 0&&{reason:e.reason},...e.message!==void 0&&{message:e.message}}}var sc;function cc(){return(cc=e((()=>{sn(),sc=`ManagementClusterReady`})))()}function lc({name:e,claim:t,sections:n}){let r=(0,uc.useId)(),i=t?.status?.conditions?.find(e=>e.type===dc);return(0,v.jsxs)(`section`,{"aria-labelledby":r,className:`flex max-w-3xl min-w-0 flex-col gap-4`,children:[(0,v.jsx)(`h2`,{id:r,className:`font-heading text-base font-semibold`,children:`Creating the management plane ${e}`}),(0,v.jsx)(io,{ready:i,rows:function(e,t){let n=e?.status,r=e&&ln(e),i={id:`environment`,label:`Environment and policy`,...n?.environment&&{detail:n.environment},checks:[{label:`Policy`,condition:r?oc(r):n?.environment?{status:`True`}:void 0}]},a=ic(t,`managementDatabases`),o=ic(t,`externalAccess`),s=(e?.spec.plugins??[]).filter(e=>e.section!==a&&e.section!==o),c=(e?.spec.plugins??[]).some(e=>e.section===o),l=n?.conditions?.find(e=>e.type===sc);return[i,rc(`database`,`Databases`,a,e),...c?[rc(`access`,`Access`,o,e)]:[],...s.map(({section:n,registration:r})=>{let i=t.find(e=>e.metadata.name===n)?.spec.label??n;return rc(`section:${n}/${r}`,(e=>s.filter(t=>t.section===e).length)(n)>1?`${i}: ${r}`:i,n,e,r)}),{id:`managementCluster`,label:`Management cluster`,checks:[{label:`Ready`,condition:l&&oc(l)}]}]}(t,n)}),t&&(0,v.jsx)(ta,{claim:t})]})}var v,uc,dc;function el(){return(el=e((()=>{v=i(),uc=r(),ea(),ro(),a(),cc(),dc=`Ready`})))()}function tl({change:e,claim:t,draft:n,ctx:r,mode:i,preview:a,create:o,onWritten:s,blocked:c=!1,onBack:l}){let d=ot(n,r),[f]=(0,nl.useState)(d),p=d.destination!==f.destination||d.retentionDays!==f.retentionDays,{refusals:m,pending:h,confirm:ee}=ao({change:e,preview:a,create:o,onWritten:s,blocked:c||p}),te=ra();return(0,y.jsx)(ci,{diffLabel:`The claim`,lines:ai(void 0,t),effects:function(e,t,n){let{name:r,namespace:i}=n.metadata,a=e=>t.registrations.find(t=>t.metadata.name===e)?.spec.label??e,o=at(t.sections)?.metadata.name,s=ut(e).find(e=>e.section===o),c=le(e);return[...e.namespace?.kind===`new`?[`Creates the namespace ${i}.`]:[],`Creates the claim ${r}.`,...s?[`Requests the databases: ${a(s.registration)}.`]:[],...c?[`Requests access: ${a(c.registration)}.`]:[],`Creates the CamundaManagementCluster ${r}.`,`The plane writes the contract ${nt(e)}.`]}(n,r,t),caution:n.console?rl:void 0,notices:(p||m.length>0)&&(0,y.jsxs)(`div`,{role:`alert`,className:`flex gap-3 rounded-md border border-bad/40 bg-bad/10 p-3 text-sm text-text`,children:[(0,y.jsx)(u,{"aria-hidden":!0,className:`mt-0.5 size-4 shrink-0 text-bad`}),(0,y.jsxs)(`ul`,{className:`flex flex-col gap-1`,children:[p&&(0,y.jsx)(`li`,{children:`Backup settings changed. Go back to Storage and access to review them.`}),m.map((e,t)=>(0,y.jsx)(`li`,{children:e},t))]})]}),mode:i,confirmLabel:`Create`,pending:h,describedBy:te,onConfirm:ee,onCancel:l})}var y,nl,rl;function il(){return(il=e((()=>{y=i(),l(),nl=r(),oo(),si(),na(),oi(),F(),rl=`Each cluster that attaches restarts its pods once, because it gets the Console settings.`})))()}function al({draft:e,set:t,ctx:n,objects:r,onSectionErrors:i}){let a=(0,sl.useId)(),o=dt(e),s=ue(e,n,r),c=ce(o),l=tt(e,n),u=r=>(a,o)=>{if(r===s.databases?.name&&a[0]?.registration===x){let r=an(a[0],e,n),i=s.databases.options.find(e=>e.registration===x)?.parameters;for(let n of[`objectStorageRef`,`retentionDays`]){if(!i?.some(e=>e.name===n&&e.claimEditable))continue;let o=a[0].parameters?.[n];(typeof o==`string`?o:void 0)!==e.backupChoices?.[n]?.name&&t([`backupChoices`,n],r[n])}}t([`storage`,r],a),i(r,o)},d=oe(et(e,n)),p=e=>{t([`storage`,e],[]),i(e,[])},m=s.databases&&(t=>e.storage[t.name]?.[0])(s.databases),h=rt(o).map(t=>`${e.name}-${it[t]}`);return(0,b.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-8`,children:[d.map(e=>(0,b.jsxs)(`div`,{className:`flex flex-col gap-3 rounded-md border border-warn/40 bg-warn/10 p-3 text-sm text-text sm:flex-row sm:items-center sm:justify-between`,children:[(0,b.jsx)(`span`,{children:`The section ${e} is no longer offered. Its pick does not apply.`}),(0,b.jsx)(f,{variant:`outline`,size:`sm`,onClick:()=>p(e),children:`Remove the ${e} pick`})]},e)),s.databases&&(0,b.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-3`,children:[(0,b.jsx)(ol,{view:s.databases,draft:e,onChange:u(s.databases.name)}),m?.registration===x&&(0,b.jsx)(`p`,{className:`text-sm text-text-2`,children:`Creates one DatabaseServer ${e.name}-db and one Database for each app that runs: ${nr(h)}.`}),m?.registration===`existing-database-configs`&&(0,b.jsx)(`p`,{className:`text-sm text-text-2`,children:`Uses the DatabaseConfigs that you pick. Each app needs its own.`})]}),(0,b.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-3`,children:[s.access&&(0,b.jsx)(ol,{view:s.access,draft:e,onChange:u(s.access.name)}),le(e)?l&&(0,b.jsxs)(`div`,{className:`flex flex-col gap-3`,children:[(0,b.jsx)(or,{label:`Hostname`,value:(0,b.jsx)(`span`,{className:`font-mono`,children:l.host}),reason:`From the pattern ${l.pattern}.`}),(0,b.jsx)(`ul`,{"aria-label":`URLs`,className:`flex flex-col divide-y divide-divider rounded-md border border-border text-sm`,children:Object.entries(ir(l.host,c)).map(([e,t])=>(0,b.jsxs)(`li`,{className:`flex flex-col gap-0.5 px-3 py-2 sm:flex-row sm:gap-4`,children:[(0,b.jsx)(`span`,{className:`text-text-2 sm:w-48`,children:c.find(t=>t.id===e)?.label}),(0,b.jsx)(`span`,{className:`font-mono break-all text-text`,children:t})]},e))}),(0,b.jsx)(`p`,{className:`text-xs text-muted`,children:`Paths are fixed. Each app serves under its path.`})]}):(0,b.jsx)(`div`,{className:`flex max-w-md flex-col gap-4`,children:c.map(n=>(0,b.jsxs)(`div`,{className:`flex flex-col gap-1`,children:[(0,b.jsx)(`label`,{htmlFor:`${a}-${n.id}`,className:`text-sm font-medium text-text`,children:`${n.label} URL`}),(0,b.jsx)(cr,{id:`${a}-${n.id}`,type:`url`,required:!0,value:e.urls[n.id]??``,placeholder:n.placeholder,autoComplete:`off`,spellCheck:!1,className:`font-mono`,onChange:e=>t([`urls`,n.id],e.target.value)})]},n.id))})]}),s.others?.map(t=>(0,b.jsx)(ol,{view:t,draft:e,onChange:u(t.name)},t.name)),(0,b.jsx)(ii,{subject:`management plane`,choice:er(e,n,r),onChange:e=>t([`deletionPolicy`],e)}),(0,b.jsxs)(`section`,{className:`flex max-w-md min-w-0 flex-col gap-1`,children:[(0,b.jsx)(`label`,{htmlFor:`${a}-contract`,className:`font-heading text-base font-semibold`,children:`Contract name`}),(0,b.jsx)(`p`,{id:`${a}-contract-hint`,className:`text-sm text-muted`,children:`The ManagementAuthConfig that Optimize reads. Empty means the plane name.`}),(0,b.jsx)(cr,{id:`${a}-contract`,value:e.contractName,placeholder:e.name,autoComplete:`off`,spellCheck:!1,"aria-describedby":`${a}-contract-hint`,onChange:e=>t([`contractName`],e.target.value)})]})]})}function ol({view:e,draft:t,onChange:n}){let r=JSON.stringify(e),i=(0,sl.useMemo)(()=>JSON.parse(r),[r]),a=Object.hasOwn(t.storage,e.name);return(0,b.jsx)(co,{section:i,defaultValue:a?t.storage[e.name]:void 0,onChange:n})}var b,sl,x;function cl(){return(cl=e((()=>{b=i(),sl=r(),ri(),ar(),so(),d(),sr(),se(),en(),F(),rr(),tr(),x=`management-database-server`})))()}function ll(e,t){return{environments:e.environments,platformConfigs:e.platformConfigs,takenNames:t.namespace?.kind===`existing`?ee(t.namespace.name,e.sources.claims,e.sources.clusters):[],namespaces:e.namespaces.map(t=>({name:t.metadata?.name??``,environment:m(t,e.environments).environment?.metadata.name})),releases:e.releases,sections:e.sections,registrations:e.registrations,accessRequests:e.accessRequests,authConfigs:e.authConfigs,objectStorageConfigs:e.objects.ObjectStorageConfig,planeClaims:e.sources.claims}}function ul(e,t,n={},r={},i){let a=e=>`The fleet manager could not read the ${e.kind} objects: ${e.message}`,o=n.errors??[],s=o.filter(e=>C.includes(e.kind)),c=o.filter(e=>!C.includes(e.kind)),l=e=>{let t=(n.stale??[]).filter(t=>C.includes(t)===e&&!o.some(e=>e.kind===t));return t.length>0?[ti(t)]:[]},u=e=>i&&(e.namespace?.kind===`existing`?i:[]);return eu.map(n=>({...n,check:i=>{let o=ll(e,i);switch(n.id){case`basics`:return[...c.map(a),...l(!1),...nn(i,o,u(i))];case`served`:return de(i,o,t);case`components`:return tn(i,o,u(i));case`storage`:{let t=ue(i,o,e.objects);return[...s.map(a),...l(!0),...lt(i,o,r,t,e.objects)]}default:return[]}}}))}function dl({current:e,draft:t,set:n,models:r,secrets:i,onSelectorErrors:a,onSectionErrors:o,review:s}){let c=ll(r,t);return e===`review`&&s?(0,S.jsx)(tl,{change:st(t,c),claim:dn(t,c),draft:t,ctx:c,...s}):e===`storage`?(0,S.jsx)(al,{draft:t,set:n,ctx:c,objects:r.objects,onSectionErrors:o}):e===`components`?(0,S.jsx)(us,{draft:t,set:n,ctx:c,secrets:i}):e===`served`?(0,S.jsx)(ss,{draft:t,set:n,ctx:c,namespaces:r.namespaces,clusters:r.clusters,planes:r.planes,onSelectorErrors:a}):(0,S.jsx)(ec,{draft:t,set:n,ctx:c,namespaces:r.namespaces,clusters:r.clusters,secrets:i})}var S,C,eu;function tu(){return(tu=e((()=>{S=i(),r(),no(),ds(),li(),ni(),na(),es(),te(),c(),h(),ts(),a(),un(),F(),os(),nc(),el(),il(),ls(),cl(),C=[`PluginSection`,`PluginRegistration`,`PluginRequest`,`ManagementAuthConfig`,`DatabaseServerClass`,`DatabaseConfig`],eu=[{id:`basics`,label:`Basics`},{id:`served`,label:`Environments served`},{id:`components`,label:`Components and versions`},{id:`storage`,label:`Storage and access`},{id:`review`,label:`Review`}]})))()}function nu({data:e,initial:t,step:n,...r}){let i={environments:e.environments,namespaces:e.namespaces,clusters:e.clusters,platformConfigs:e.platformConfigs,releases:e.releases,sections:e.sections,registrations:e.registrations,accessRequests:e.accessRequests,authConfigs:e.authConfigs.map(e=>e.metadata?.name??``),objects:{DatabaseServerClass:e.databaseServerClasses,DatabaseConfig:e.databaseConfigs},planes:lo(e.planes),sources:e.planes},[a,o]=(0,ru.useState)([]),[s,c]=(0,ru.useState)({}),l=ul(i,a,{},s),u=to({steps:l,initial:t}),d=l.slice(0,l.findIndex(e=>e.id===n)+1);return(0,w.jsx)(ia,{steps:l.map(e=>({id:e.id,label:e.label,errors:d.includes(e)?e.check?.(u.draft):void 0})),current:n,children:(0,w.jsx)(dl,{current:n,draft:u.draft,set:u.set,models:i,secrets:[{name:`keycloak-admin`,keys:[`password`,`username`]}],onSelectorErrors:o,onSectionErrors:(e,t)=>c(n=>({...n,[e]:t})),review:r})})}var w,ru,iu,T,au,ou,su,E,cu,D,lu,uu,du,O,k,A,j,M,N,P,ed,td,g,I,L,R,z,B,V,H,U,W,G,K,q,J,Y,X,Z,Q,$,nd;function rd(){return(rd=e((()=>{n(),w=i(),ru=r(),no(),ns(),ui(),na(),uo(),c(),en(),un(),tu(),el(),t(),{expect:iu,fn:T,within:au}=__STORYBOOK_MODULE_TEST__,ou=(e,t,n,r)=>({apiVersion:`fleet.camunda.io/v1alpha1`,kind:`Environment`,metadata:{name:e},spec:{displayName:t,color:n,...r&&{platformConfigRef:r},managementReleases:{allowed:[`standard`,`next`,`warning`],default:`standard`},namespaceCreation:{allowed:!0,requiredLabelKeys:[`team`]},sections:{"management-database":{required:!0,allowed:[`existing-database-configs`,`management-database-server`],default:`management-database-server`},access:{allowed:[`gateway`]}},databaseServerClasses:[`cloudnative-pg`],parameters:{"management-database-server":{class:{claimEditable:!0,value:`cloudnative-pg`},overrides:{claimEditable:!0}},"existing-database-configs":{keycloak:{claimEditable:!0},identity:{claimEditable:!0},webModeler:{claimEditable:!0}}}}}),su=(e,t,n,r,i,a)=>({apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginSection`,metadata:{name:e},spec:{appliesTo:[`CamundaManagementClusterClaim`],label:t,description:n,selection:`One`,slot:r,order:i,...a&&{emptyOptionLabel:a}}}),E=(e,t,n,r)=>({apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginRegistration`,metadata:{name:e},spec:{mode:`Optional`,label:t,description:n,deletionPolicies:[`Delete`],serviceAccount:{name:e,namespace:`plugins`},...r},status:{conditions:[`Accepted`,`Ready`].map(e=>({type:e,status:`True`,reason:`Ready`,message:``,lastTransitionTime:`2026-11-10T00:00:00Z`}))}}),cu={name:`camunda-operator`,version:`0.0.0`},D=e=>({type:`string`,minLength:1,title:e}),lu={type:`object`,properties:{cpu:{type:`string`},memory:{type:`string`}}},uu={type:`object`,title:`Size`,properties:{resources:{type:`object`,properties:{requests:lu,limits:lu}},instanceClass:{type:`string`}}},du={apiVersion:`core.camunda.io/v1`,kind:`DatabaseServerClass`,metadata:{name:`cloudnative-pg`},spec:{controller:`camunda.io/cloudnative-pg`,sizes:[{name:`small`,description:`For development.`,size:{resources:{requests:{cpu:`1`,memory:`2Gi`}}}},{name:`large`,description:`For production.`,size:{resources:{requests:{cpu:`4`,memory:`16Gi`}}}}]},status:{conditions:[{type:`Accepted`,status:`True`,reason:`Accepted`,message:``,lastTransitionTime:`2026-11-10T00:00:00Z`}]}},O=e=>({apiVersion:`core.camunda.io/v1`,kind:`DatabaseConfig`,metadata:{namespace:`platform`,name:e},spec:{}}),k=(e,t)=>({apiVersion:`v1`,kind:`Namespace`,metadata:{name:e,...t&&{labels:{"fleet.camunda.io/environment":t}}}}),A=(e,t,n={})=>({apiVersion:`core.camunda.io/v1`,kind:`CamundaCluster`,metadata:{namespace:e,name:t,...n.holder&&{annotations:{"camunda.io/management-cluster":n.holder}}},spec:n.config===``?{}:{platformConfigRef:n.config??`basic-auth`},...n.gateway!==!1&&{status:{gateway:{grpcEndpoint:`${t}-gateway.${e}.svc:26500`,restEndpoint:`http://${t}-gateway.${e}.svc:8080`}}}}),j={environments:[ou(`production`,`Production`,`#2E7D32`,`basic-auth`),ou(`staging`,`Staging`,`#F9A825`,`basic-auth`)],namespaces:[k(`platform`,`production`),k(`team-orders`,`production`),k(`team-billing`,`production`),k(`team-search`,`staging`),k(`sandbox`)],clusters:[A(`team-orders`,`orders`),A(`team-billing`,`billing`,{holder:`ops/plane-legacy`}),A(`team-orders`,`orders-next`,{gateway:!1}),A(`team-billing`,`billing-sso`,{config:`sso`}),A(`team-search`,`search`,{config:``})],platformConfigs:[{apiVersion:`core.camunda.io/v1`,kind:`CamundaPlatformConfig`,metadata:{name:`basic-auth`},spec:{}},{apiVersion:`core.camunda.io/v1`,kind:`CamundaPlatformConfig`,metadata:{name:`sso`},spec:{auth:{method:`oidc`,oidc:{issuerUrl:`https://login.example.com/realms/camunda`}}}}],releases:[{metadata:{name:`standard`},spec:{identity:{version:`8.9.14`},console:{version:`8.9.133`},webModeler:{version:`8.9.15`},keycloak:{version:`26.6.4`},databaseServer:{version:`17`}}},{metadata:{name:`next`},spec:{identity:{version:`8.10.7`},hub:{version:`8.10.9`},keycloak:{version:`26.6.4`},databaseServer:{version:`17`}}},{metadata:{name:`warning`},spec:{identity:{version:`8.9.14`},console:{version:`8.9.133`},keycloak:{version:`26.7.0`}}}],sections:[su(`management-database`,`Databases`,`The databases of Keycloak, Management Identity, Web Modeler and Hub.`,`managementDatabases`,80),su(`access`,`Access`,`How users and clients reach the cluster or the management plane from outside.`,`externalAccess`,60,`No access from outside`)],registrations:[E(`management-database-server`,`New PostgreSQL server`,`Runs a PostgreSQL server with one database for each component of the management plane.`,{sections:[`management-database`],controller:cu,parameters:{type:`object`,required:[`class`,`releaseRef`],properties:{class:{type:`string`,minLength:1,title:`Class`},releaseRef:{type:`string`},databases:{type:`array`,items:{type:`string`}},overrides:{type:`object`,title:`Overrides`,properties:{size:uu,instances:{type:`integer`,minimum:1,title:`Instances`},storageSize:{type:`string`,title:`Storage size`}}}}}}),E(`existing-database-configs`,`Existing databases`,`Uses DatabaseConfigs that are already in the namespace, one for each component.`,{sections:[`management-database`],controller:cu,parameters:{type:`object`,properties:{keycloak:D(`Keycloak`),identity:D(`Management Identity`),webModeler:D(`Web Modeler`)}}}),E(`gateway`,`Gateway`,`Routes the plane through the shared Gateway.`,{sections:[`access`],parameterValues:{managementHostnamePattern:`{name}.mgmt.example.com`}})],accessRequests:[],authConfigs:[{apiVersion:`core.camunda.io/v1`,kind:`ManagementAuthConfig`,metadata:{name:`plane-legacy`}}],databaseServerClasses:[du],objectStorageConfigs:[],databaseConfigs:[O(`keycloak-db`),O(`identity-db`),O(`modeler-db`)],planes:{clusters:[{apiVersion:`core.camunda.io/v1`,kind:`CamundaManagementCluster`,metadata:{namespace:`ops`,name:`plane-legacy`,labels:{[o]:`plane-legacy`}},spec:{identityProvider:{keycloak:{}}}}],claims:[{apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaManagementClusterClaim`,metadata:{namespace:`ops`,name:`plane-legacy`},spec:{environments:[`staging`],management:{identityProvider:{keycloak:{}}}}}],namespaces:[],environments:[]}},M={...on,environment:`production`,name:`plane-a`,namespace:{kind:`existing`,name:`platform`},mode:`keycloak`},N={...M,admin:{...cn,username:`admin`,email:`admin@example.com`},console:!0},P={"management-database":[{section:`management-database`,registration:`management-database-server`,parameters:{class:`cloudnative-pg`,overrides:{size:{resources:{requests:{cpu:`1`,memory:`2Gi`}}},storageSize:`20Gi`}}}],access:[{section:`access`,registration:`gateway`}]},ed={apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaManagementClusterClaim`,metadata:{namespace:`platform`,name:`plane-a`,generation:1},spec:{environments:[`production`],management:{identityProvider:{keycloak:{}},identity:{admin:{}}},releaseRef:`standard`,plugins:P[`management-database`]},status:{environment:`production`,requests:[{section:`management-database`,registration:`management-database-server`,name:`plane-a-management-database`,outputsReady:`True`,ready:`True`}],conditions:[{type:`Ready`,status:`False`,reason:`Creating`,message:`The CamundaManagementCluster plane-a has not reported Ready yet.`,lastTransitionTime:`2026-11-10T00:00:00Z`},{type:`ManagementClusterReady`,status:`False`,reason:`Creating`,message:`The CamundaManagementCluster plane-a has not reported Ready yet.`,lastTransitionTime:`2026-11-10T00:00:00Z`}]}},td={title:`planes/create/PlaneCreateFlow`,component:nu,args:{data:j,initial:M,step:`basics`,mode:`direct`,preview:T(async()=>({objects:[],errors:[]})),create:T(async()=>({ok:!0,mode:`direct`})),onWritten:T(),onBack:T()},render:e=>(0,w.jsx)(nu,{...e},JSON.stringify(e.initial))},g={name:`Basics`},I={name:`Basics with no Environment`,args:{data:{...j,environments:[]},initial:on}},L={name:`External Keycloak`,args:{initial:{...M,mode:`externalKeycloak`,externalKeycloak:{url:`https://keycloak.example.com/auth`,realm:`camunda-platform`,adminSecret:`keycloak-admin`}}}},R={name:`Environments served with every result`,args:{step:`served`,initial:{...M,platformConfig:`sso`,mode:`oidc`,served:[`production`,`staging`]}}},z={name:`Keycloak mode preview`,args:{step:`served`}},B={name:`Components and versions in Keycloak mode`,args:{step:`components`,initial:{...N,webModeler:!0}}},V={name:`Components and versions in OIDC mode`,args:{step:`components`,initial:{...N,platformConfig:`sso`,mode:`oidc`,admin:{...cn,claimName:`sub`}}}},H={args:{step:`components`,initial:{...N,console:!1,releaseRef:`next`,hub:!0,mail:{...N.mail,smtpHost:`smtp.example.com`,fromAddress:`hub@example.com`}}}},U={name:`Keycloak version with a warning`,args:{step:`components`,initial:{...N,releaseRef:`warning`}}},W={name:`Storage and access with no access from outside`,args:{step:`storage`,initial:{...N,urls:{keycloak:`https://management.example.com/auth`}}}},G={name:`Storage and access with an access option`,args:{step:`storage`,initial:{...N,storage:{"management-database":[{section:`management-database`,registration:`existing-database-configs`,parameters:{keycloak:`keycloak-db`,identity:`identity-db`}}],access:[{section:`access`,registration:`gateway`}]}}}},K={name:`Storage and access in the page frame`,args:G.args,parameters:{layout:`fullscreen`},render:e=>(0,w.jsx)(rs,{pathname:`/fleet/planes/new`,children:(0,w.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[di(`New management plane`),(0,w.jsx)(nu,{...e},JSON.stringify(e.initial))]})})},q={name:`Storage and access with a taken host`,args:{data:{...j,accessRequests:[{apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginRequest`,metadata:{namespace:`ops`,name:`plane-b-access`},spec:{claimRef:{kind:`CamundaManagementClusterClaim`,name:`plane-b`},section:`access`,registration:`gateway`},status:{outputs:{managementHost:`plane-a.mgmt.example.com`}}}]},step:`storage`,initial:{...N,storage:{access:[{section:`access`,registration:`gateway`}]}}}},J={name:`Storage and access with a pick of a section that is gone`,args:{step:`storage`,initial:{...N,storage:{"dns-zone":[{section:`dns-zone`,registration:`route53`}]}}}},Y={name:`Storage and access with a default that keeps the resources`,args:{data:{...j,environments:j.environments.map(e=>e.metadata.name===`production`?{...e,spec:{...e.spec,deletionPolicy:`Orphan`}}:e)},step:`storage`,initial:{...N,storage:P}}},X={name:`Review in direct mode`,args:{step:`review`,initial:{...N,storage:P}},play:async({canvasElement:e})=>{let t=au(au(e).getByRole(`region`,{name:`Review`}));await iu(t.getByRole(`button`,{name:`Create`})).toBeVisible(),await iu(t.getByRole(`button`,{name:`Back`})).toBeVisible()}},Z={name:`Review in Git mode`,args:{step:`review`,mode:`git`,initial:{...N,namespace:{kind:`new`,name:`team-plane`,labels:{[s]:`production`,team:`platform`}},storage:P}}},Q={name:`Progress with every row pending`,parameters:{controls:{disable:!0}},render:()=>(0,w.jsx)(lc,{name:`plane-a`,sections:j.sections})},$={name:`Progress with the databases ready`,parameters:{controls:{disable:!0}},render:()=>(0,w.jsx)(lc,{name:`plane-a`,sections:j.sections,claim:ed})},nd=[`Basics`,`BasicsWithNoEnvironment`,`ExternalKeycloak`,`EnvironmentsServedWithEveryResult`,`KeycloakModePreview`,`ComponentsAndVersionsInKeycloakMode`,`ComponentsAndVersionsInOidcMode`,`Hub`,`KeycloakVersionWithAWarning`,`StorageAndAccessWithNoAccessFromOutside`,`StorageAndAccessWithAnAccessOption`,`StorageAndAccessInThePageFrame`,`StorageAndAccessWithATakenHost`,`StorageAndAccessWithAPickOfASectionThatIsGone`,`StorageAndAccessWithADefaultThatKeepsTheResources`,`ReviewInDirectMode`,`ReviewInGitMode`,`ProgressWithEveryRowPending`,`ProgressWithTheDatabasesReady`],g.parameters={...g.parameters,docs:{...g.parameters?.docs,source:{originalSource:`{ name: "Basics" }`,...g.parameters?.docs?.source}}},I.parameters={...I.parameters,docs:{...I.parameters?.docs,source:{originalSource:`{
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
}`,...$.parameters?.docs?.source}}}})))()}rd();export{g as Basics,I as BasicsWithNoEnvironment,B as ComponentsAndVersionsInKeycloakMode,V as ComponentsAndVersionsInOidcMode,R as EnvironmentsServedWithEveryResult,L as ExternalKeycloak,H as Hub,z as KeycloakModePreview,U as KeycloakVersionWithAWarning,Q as ProgressWithEveryRowPending,$ as ProgressWithTheDatabasesReady,X as ReviewInDirectMode,Z as ReviewInGitMode,K as StorageAndAccessInThePageFrame,Y as StorageAndAccessWithADefaultThatKeepsTheResources,J as StorageAndAccessWithAPickOfASectionThatIsGone,q as StorageAndAccessWithATakenHost,G as StorageAndAccessWithAnAccessOption,W as StorageAndAccessWithNoAccessFromOutside,nd as __namedExportsOrder,td as default};