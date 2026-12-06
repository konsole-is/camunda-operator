import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./react-DZrhAQ_7.js";import{t as n}from"./jsx-runtime-CndCZlyt.js";import{t as r}from"./hooks-MrQBl7oF.js";import{a as i,b as a,c as o,t as s,x as c}from"./labels-B2zybmgY.js";import{n as l,t as u}from"./circle-exclamation-point-jpEoxFxv.js";import{s as d,t as f}from"./policy-BE1eVqb-.js";import{i as p,t as m}from"./drafts-CIMHOLyO.js";import{C as ee,S as te,a as ne,l as re,s as ie,x as ae}from"./draft-DX2YrP4u.js";import{A as oe,B as se,E as ce,F as le,I as ue,J as de,L as fe,M as pe,N as h,O as me,R as he,T as ge,X as _e,Z as ve,_ as ye,b as be,g as xe,h as Se,j as Ce,m as we,o as Te,p as Ee,s as De,x as Oe,z as ke}from"./session-Baejds8S.js";import{r as Ae}from"./text-CUiOo2BY.js";import{a as je,n as Me,r as Ne}from"./urls-CtMTDBAs.js";import{n as Pe,t as Fe}from"./locked-field-BEGQxrUK.js";import{n as Ie,t as Le}from"./input-CNryO5Sa.js";import{n as Re,r as ze,t as Be}from"./native-select-Ccw9634N.js";import{r as Ve,t as He}from"./button-D-Q2zu1i.js";import{n as Ue}from"./secret-ref-picker-Beg9OEGu.js";import{i as We,r as Ge}from"./not-read-C3y41HUw.js";import{a as Ke,n as qe}from"./deletion-choice-BFh6QoWq.js";import{n as Je,t as Ye}from"./diff-BLIgMNCc.js";import{n as Xe,t as Ze}from"./review-panel-CqOMsCoq.js";import{n as Qe}from"./toast-CCDii9Bu.js";import{i as $e,r as et}from"./fixtures-DB1YMYG4.js";import{n as tt,t as nt}from"./precheck-line-DUXBktmO.js";import{i as rt}from"./unread-K7aHi6-q.js";import{n as it,r as at,t as ot}from"./wizard-stepper-DOeKjm3R.js";import{t as st,v as ct}from"./usage-BfKVrkWY.js";import{n as lt,t as ut}from"./namespace-picker-BhAr66P3.js";import{n as dt,t as ft}from"./claim-name-field-DKGUh8IZ.js";import{n as pt,t as mt}from"./environment-cards-BLI0RhSN.js";import{n as ht,t as gt}from"./use-create-flow-D2EONG-I.js";import{n as _t,t as vt}from"./progress-rows-C0bOpGai.js";import{n as yt,t as bt}from"./use-create-review-BfdfBgJB.js";import{n as xt,t as St}from"./section-cards-D0VGAzXy.js";import{i as Ct,t as wt}from"./plane-BLe_2a-T.js";import{n as Tt}from"./planes-table-CHeHWbB8.js";import{t as Et}from"./answered-BjwW-1-T.js";import{n as Dt,t as Ot}from"./app-shell-BiPTVI4I.js";import{a as kt,i as At,l as jt,n as Mt,o as Nt,r as Pt,s as Ft}from"./served-step-rZs8uZnu.js";function It(){return(It=e((()=>{t(),Ue(),r()})))()}function Lt({draft:e,set:t,ctx:n,namespaces:r,clusters:i,secrets:a}){let o=(0,Rt.useId)(),s=n.environments.find(t=>t.metadata.name===e.environment),c=re(e.namespace,s);if((0,Rt.useEffect)(()=>{c!==e.namespace&&t([`namespace`],c)}),n.environments.length===0)return(0,g.jsx)(`p`,{className:`text-sm text-muted`,children:we});let l=s&&(s.spec.displayName||s.metadata.name),u=ge(e,n),f=n.platformConfigs.find(e=>e.metadata.name===u),p=u!==void 0&&u===s?.spec.platformConfigRef,m=n.platformConfigs.map(e=>e.metadata.name??``).sort();return(0,g.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-8`,children:[(0,g.jsx)(mt,{environments:n.environments,counts:ct(n.environments,r,i),value:e.environment,onChange:n=>{n!==e.environment&&(t([`environment`],n),t([`namespace`],void 0))}}),(0,g.jsx)(ft,{value:e.name,errors:ae(e.name,n.takenNames),hosts:[],hostsLabel:`The plane gets these hosts:`,onChange:e=>t([`name`],e)}),s?(0,g.jsx)(ut,{namespaces:r.map(e=>({name:e.metadata?.name??``,environment:d(e,n.environments).environment?.metadata.name})),environment:ie(s),defaultValue:e.namespace,onChange:(e,n)=>t([`namespace`],n.length?void 0:e)},e.environment??``):(0,g.jsxs)(`section`,{className:`flex min-w-0 flex-col gap-3`,children:[(0,g.jsx)(`h3`,{className:`font-heading text-base font-semibold`,children:`Namespace`}),(0,g.jsx)(`p`,{className:`text-sm text-muted`,children:`Choose an environment first.`})]}),l&&(0,g.jsx)(`p`,{className:`border-l-2 border-accent pl-3 text-sm text-text-2`,children:e.namespace?`Policy from the ${l} environment (namespace ${e.namespace.name}).`:`Policy from the ${l} environment.`}),(0,g.jsxs)(`div`,{className:`flex max-w-md flex-col gap-1`,children:[(0,g.jsx)(`label`,{htmlFor:`${o}-config`,className:`font-heading text-base font-semibold`,children:`Platform config`}),(0,g.jsxs)(Be,{id:`${o}-config`,value:u??``,"aria-describedby":p?`${o}-config-note`:void 0,onChange:e=>t([`platformConfig`],e.target.value||void 0),children:[!f&&(0,g.jsx)(Re,{value:u??``,children:`Pick a platform config`}),m.map(e=>(0,g.jsx)(Re,{value:e,children:e},e))]}),p&&l&&(0,g.jsx)(`p`,{id:`${o}-config-note`,className:`text-sm text-muted`,children:`Default from the ${l} environment.`})]}),(0,g.jsx)(kt,{value:e.mode,platformConfig:f,onChange:e=>t([`mode`],e)}),e.mode===`externalKeycloak`&&(0,g.jsx)(At,{value:e.externalKeycloak,secrets:a,namespaceIsNew:e.namespace?.kind===`new`,onChange:e=>t([`externalKeycloak`],e)})]})}var g,Rt;function zt(){return(zt=e((()=>{g=n(),Rt=t(),dt(),pt(),lt(),ze(),te(),ne(),ye(),f(),st(),Nt(),Lt.__docgenInfo={description:`PlaneBasicsStep is step 1 of the plane create flow: the environment, the
name, the namespace, the platform config, and where users sign in.
Without any Environment it shows only that a plane needs one. A new
environment clears the namespace. secrets are the Secrets of the chosen
namespace, none for a new one.`,methods:[],displayName:`PlaneBasicsStep`,props:{draft:{required:!0,tsType:{name:`PlaneDraft`},description:``},set:{required:!0,tsType:{name:`signature`,type:`function`,raw:`(path: DraftPath, value: unknown) => void`,signature:{arguments:[{type:{name:`DraftPath`},name:`path`},{type:{name:`unknown`},name:`value`}],return:{name:`void`}}},description:``},ctx:{required:!0,tsType:{name:`PlaneContext`},description:``},namespaces:{required:!0,tsType:{name:`unknown`},description:``},clusters:{required:!0,tsType:{name:`unknown`},description:``},secrets:{required:!0,tsType:{name:`SecretRefs`},description:``}}}})))()}function Bt(e,t){let n=e?.status,r=e&&De(e),i={id:`environment`,label:`Environment and policy`,...n?.environment&&{detail:n.environment},checks:[{label:`Policy`,condition:r?Wt(r):n?.environment?{status:`True`}:void 0}]},a=Ht(t,`managementDatabases`),o=Ht(t,`externalAccess`),s=(e?.spec.plugins??[]).filter(e=>e.section!==a&&e.section!==o),c=e=>s.filter(t=>t.section===e).length,l=(e?.spec.plugins??[]).some(e=>e.section===o),u=n?.conditions?.find(e=>e.type===Gt);return[i,Vt(`database`,`Databases`,a,e),...l?[Vt(`access`,`Access`,o,e)]:[],...s.map(({section:n,registration:r})=>{let i=t.find(e=>e.metadata.name===n)?.spec.label??n;return Vt(`section:${n}/${r}`,c(n)>1?`${i}: ${r}`:i,n,e,r)}),{id:`managementCluster`,label:`Management cluster`,checks:[{label:`Ready`,condition:u&&Wt(u)}]}]}function Vt(e,t,n,r,i){let a=r?.status?.requests?.find(e=>e.section===n&&(i===void 0||e.registration===i));return{id:e,label:t,...a&&{detail:a.name},checks:[{label:`Outputs`,condition:Ut(a?.outputsReady)},{label:`Ready`,condition:Ut(a?.ready)}]}}function Ht(e,t){return e.find(e=>e.spec.slot===t)?.metadata.name}function Ut(e){return e===`True`||e===`False`||e===`Unknown`?{status:e}:void 0}function Wt(e){return{status:e.status,...e.reason!==void 0&&{reason:e.reason},...e.message!==void 0&&{message:e.message}}}var Gt;function Kt(){return(Kt=e((()=>{Te(),Gt=`ManagementClusterReady`})))()}function qt({name:e,claim:t,sections:n}){let r=(0,Jt.useId)(),i=t?.status?.conditions?.find(e=>e.type===Yt);return(0,_.jsxs)(`section`,{"aria-labelledby":r,className:`flex max-w-3xl min-w-0 flex-col gap-4`,children:[(0,_.jsx)(`h2`,{id:r,className:`font-heading text-base font-semibold`,children:`Creating the management plane ${e}`}),(0,_.jsx)(vt,{ready:i,rows:Bt(t,n)}),t&&(0,_.jsx)(nt,{claim:t})]})}var _,Jt,Yt;function Xt(){return(Xt=e((()=>{_=n(),Jt=t(),tt(),_t(),r(),Kt(),Yt=`Ready`,qt.__docgenInfo={description:`PlaneProgressView shows the progress of the plane claim named name: its
Ready condition, planeProgressRows, and the refusal of the claim
controller.`,methods:[],displayName:`PlaneProgressView`,props:{name:{required:!0,tsType:{name:`string`},description:``},claim:{required:!1,tsType:{name:`CamundaManagementClusterClaim`},description:``},sections:{required:!0,tsType:{name:`unknown`},description:``}}}})))()}function Zt({change:e,claim:t,draft:n,ctx:r,mode:i,preview:a,create:o,onWritten:s,blocked:c=!1,onBack:l}){let{refusals:d,pending:f,confirm:p}=yt({change:e,preview:a,create:o,onWritten:s,blocked:c}),m=at();return(0,v.jsx)(Ze,{diffLabel:`The claim`,lines:Je(void 0,t),effects:Qt(n,r,t),caution:n.console?$t:void 0,notices:d.length>0&&(0,v.jsxs)(`div`,{role:`alert`,className:`flex gap-3 rounded-md border border-bad/40 bg-bad/10 p-3 text-sm text-text`,children:[(0,v.jsx)(u,{"aria-hidden":!0,className:`mt-0.5 size-4 shrink-0 text-bad`}),(0,v.jsx)(`ul`,{className:`flex flex-col gap-1`,children:d.map((e,t)=>(0,v.jsx)(`li`,{children:e},t))})]}),mode:i,confirmLabel:`Create`,pending:f,describedBy:m,onConfirm:p,onCancel:l})}function Qt(e,t,n){let{name:r,namespace:i}=n.metadata,a=e=>t.registrations.find(t=>t.metadata.name===e)?.spec.label??e,o=pe(t.sections)?.metadata.name,s=he(e).find(e=>e.section===o),c=oe(e);return[...e.namespace?.kind===`new`?[`Creates the namespace ${i}.`]:[],`Creates the claim ${r}.`,...s?[`Requests the databases: ${a(s.registration)}.`]:[],...c?[`Requests access: ${a(c.registration)}.`]:[],`Creates the CamundaManagementCluster ${r}.`,`The plane writes the contract ${Ce(e)}.`]}var v,$t;function en(){return(en=e((()=>{v=n(),l(),bt(),Xe(),it(),Ye(),h(),$t=`Each cluster that attaches restarts its pods once, because it gets the Console settings.`,Zt.__docgenInfo={description:`PlaneReviewStep is step 5 of the plane create flow: the YAML of claim,
what change creates, and the confirm. It previews change once for each
change, and Create stays disabled until that preview is clean and while
a write runs or while blocked. Create sends change to create once and
gives the result to onWritten, also when the write is refused. With
onBack, Back sits beside Create.`,methods:[],displayName:`PlaneReviewStep`,props:{change:{required:!0,tsType:{name:`Change`},description:``},claim:{required:!0,tsType:{name:`PlaneCreateClaim`},description:``},draft:{required:!0,tsType:{name:`PlaneDraft`},description:``},ctx:{required:!0,tsType:{name:`PlaneContext`},description:``},mode:{required:!0,tsType:{name:`WriteMode`},description:``},preview:{required:!0,tsType:{name:`signature`,type:`function`,raw:`(change: Change) => Promise<Preview>`,signature:{arguments:[{type:{name:`Change`},name:`change`}],return:{name:`Promise`,elements:[{name:`Preview`}],raw:`Promise<Preview>`}}},description:``},create:{required:!0,tsType:{name:`signature`,type:`function`,raw:`(change: Change) => Promise<WriteResult>`,signature:{arguments:[{type:{name:`Change`},name:`change`}],return:{name:`Promise`,elements:[{name:`WriteResult`}],raw:`Promise<WriteResult>`}}},description:``},onWritten:{required:!0,tsType:{name:`signature`,type:`function`,raw:`(result: WriteResult) => void`,signature:{arguments:[{type:{name:`WriteResult`},name:`result`}],return:{name:`void`}}},description:``},blocked:{required:!1,tsType:{name:`boolean`},description:``,defaultValue:{value:`false`,computed:!1}},onBack:{required:!1,tsType:{name:`signature`,type:`function`,raw:`() => void`,signature:{arguments:[],return:{name:`void`}}},description:``}}}})))()}function tn({draft:e,set:t,ctx:n,objects:r,onSectionErrors:i}){let a=(0,rn.useId)(),o=ve(e),s=fe(e,n,r),c=je(o),l=le(e,n),u=t=>e.storage[t.name]?.[0],d=e=>(n,r)=>{t([`storage`,e],n),i(e,r)},f=p(ke(e,n)),m=e=>{t([`storage`,e],[]),i(e,[])},ee=s.databases&&u(s.databases),te=[`keycloak`,`identity`,`webModeler`].filter(e=>e===`identity`||o[e]).map(t=>`${e.name}-${me[t]}`);return(0,y.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-8`,children:[f.map(e=>(0,y.jsxs)(`div`,{className:`flex flex-col gap-3 rounded-md border border-warn/40 bg-warn/10 p-3 text-sm text-text sm:flex-row sm:items-center sm:justify-between`,children:[(0,y.jsx)(`span`,{children:`The section ${e} is no longer offered. Its pick does not apply.`}),(0,y.jsx)(He,{variant:`outline`,size:`sm`,onClick:()=>m(e),children:`Remove the ${e} pick`})]},e)),s.databases&&(0,y.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-3`,children:[(0,y.jsx)(nn,{view:s.databases,draft:e,onChange:d(s.databases.name)}),ee?.registration===an&&(0,y.jsx)(`p`,{className:`text-sm text-text-2`,children:`Creates one DatabaseServer ${e.name}-db and one Database for each app that runs: ${Ae(te)}.`}),ee?.registration===`existing-database-configs`&&(0,y.jsx)(`p`,{className:`text-sm text-text-2`,children:`Uses the DatabaseConfigs that you pick. Each app needs its own.`})]}),(0,y.jsxs)(`div`,{className:`flex min-w-0 flex-col gap-3`,children:[s.access&&(0,y.jsx)(nn,{view:s.access,draft:e,onChange:d(s.access.name)}),oe(e)?l&&(0,y.jsxs)(`div`,{className:`flex flex-col gap-3`,children:[(0,y.jsx)(Fe,{label:`Hostname`,value:(0,y.jsx)(`span`,{className:`font-mono`,children:l.host}),reason:`From the pattern ${l.pattern}.`}),(0,y.jsx)(`ul`,{"aria-label":`URLs`,className:`flex flex-col divide-y divide-divider rounded-md border border-border text-sm`,children:Object.entries(Me(l.host,c)).map(([e,t])=>(0,y.jsxs)(`li`,{className:`flex flex-col gap-0.5 px-3 py-2 sm:flex-row sm:gap-4`,children:[(0,y.jsx)(`span`,{className:`text-text-2 sm:w-48`,children:c.find(t=>t.id===e)?.label}),(0,y.jsx)(`span`,{className:`font-mono break-all text-text`,children:t})]},e))}),(0,y.jsx)(`p`,{className:`text-xs text-muted`,children:`Paths are fixed. Each app serves under its path.`})]}):(0,y.jsx)(`div`,{className:`flex max-w-md flex-col gap-4`,children:c.map(n=>(0,y.jsxs)(`div`,{className:`flex flex-col gap-1`,children:[(0,y.jsx)(`label`,{htmlFor:`${a}-${n.id}`,className:`text-sm font-medium text-text`,children:`${n.label} URL`}),(0,y.jsx)(Le,{id:`${a}-${n.id}`,type:`url`,required:!0,value:e.urls[n.id]??``,placeholder:n.placeholder,autoComplete:`off`,spellCheck:!1,className:`font-mono`,onChange:e=>t([`urls`,n.id],e.target.value)})]},n.id))})]}),s.others?.map(t=>(0,y.jsx)(nn,{view:t,draft:e,onChange:d(t.name)},t.name)),(0,y.jsx)(qe,{subject:`management plane`,choice:ue(e,n,r),onChange:e=>t([`deletionPolicy`],e)}),(0,y.jsxs)(`section`,{className:`flex max-w-md min-w-0 flex-col gap-1`,children:[(0,y.jsx)(`label`,{htmlFor:`${a}-contract`,className:`font-heading text-base font-semibold`,children:`Contract name`}),(0,y.jsx)(`p`,{id:`${a}-contract-hint`,className:`text-sm text-muted`,children:`The ManagementAuthConfig that Optimize reads. Empty means the plane name.`}),(0,y.jsx)(Le,{id:`${a}-contract`,value:e.contractName,placeholder:e.name,autoComplete:`off`,spellCheck:!1,"aria-describedby":`${a}-contract-hint`,onChange:e=>t([`contractName`],e.target.value)})]})]})}function nn({view:e,draft:t,onChange:n}){let r=JSON.stringify(e),i=(0,rn.useMemo)(()=>JSON.parse(r),[r]),a=Object.hasOwn(t.storage,e.name);return(0,y.jsx)(St,{section:i,defaultValue:a?t.storage[e.name]:void 0,onChange:n})}var y,rn,an;function on(){return(on=e((()=>{y=n(),rn=t(),Ke(),Pe(),xt(),Ve(),Ie(),m(),_e(),h(),Ne(),an=`management-database-server`,tn.__docgenInfo={description:`StorageAccessStep is step 4 of the plane create flow: the database
option, the access option with the URLs of the running apps, the other
sections of planeSectionViews, the deletion choice of planeDeletion, and
the contract name. A section that the step showed before restores its
selections from draft.storage; any other preselects its default. Each
section reports its selections to draft.storage and its errors to
onSectionErrors. A pick of a section that no PluginSection holds any more
gets a button that empties it and its errors. objects are the source
kinds of builtinOption, in every namespace.`,methods:[],displayName:`StorageAccessStep`,props:{draft:{required:!0,tsType:{name:`PlaneDraft`},description:``},set:{required:!0,tsType:{name:`signature`,type:`function`,raw:`(path: DraftPath, value: unknown) => void`,signature:{arguments:[{type:{name:`DraftPath`},name:`path`},{type:{name:`unknown`},name:`value`}],return:{name:`void`}}},description:``},ctx:{required:!0,tsType:{name:`PlaneContext`},description:``},objects:{required:!0,tsType:{name:`BuiltinObjects`},description:``},onSectionErrors:{required:!0,tsType:{name:`signature`,type:`function`,raw:`(section: string, errors: ValidationError[]) => void`,signature:{arguments:[{type:{name:`string`},name:`section`},{type:{name:`Array`,elements:[{name:`ValidationError`}],raw:`ValidationError[]`},name:`errors`}],return:{name:`void`}}},description:``}}}})))()}function sn(e,t){return{environments:e.environments,platformConfigs:e.platformConfigs,takenNames:t.namespace?.kind===`existing`?ee(t.namespace.name,e.sources.claims,e.sources.clusters):[],namespaces:e.namespaces.map(t=>({name:t.metadata?.name??``,environment:d(t,e.environments).environment?.metadata.name})),releases:e.releases,images:e.images,sections:e.sections,registrations:e.registrations,accessRequests:e.accessRequests,authConfigs:e.authConfigs,planeClaims:un(e.sources.claims)}}function cn(e,t,n={},r={},i){let a=e=>`The fleet manager could not read the ${e.kind} objects: ${e.message}`,o=n.errors??[],s=o.filter(e=>x.includes(e.kind)),c=o.filter(e=>!x.includes(e.kind)),l=e=>{let t=(n.stale??[]).filter(t=>x.includes(t)===e&&!o.some(e=>e.kind===t));return t.length>0?[We(t)]:[]},u=e=>i&&(e.namespace?.kind===`existing`?i:[]);return dn.map(n=>({...n,check:i=>{let o=sn(e,i);switch(n.id){case`basics`:return[...c.map(a),...l(!1),...Se(i,o,u(i))];case`served`:return ce(i,o,t);case`components`:return xe(i,o,u(i));case`storage`:{let t=fe(i,o,e.objects);return[...s.map(a),...l(!0),...se(i,o,r,t,e.objects)]}default:return[]}}}))}function ln({current:e,draft:t,set:n,models:r,secrets:i,onSelectorErrors:a,onSectionErrors:o,review:s}){let c=sn(r,t);return e===`review`&&s?(0,b.jsx)(Zt,{change:Oe(t,c),claim:be(t,c),draft:t,ctx:c,...s}):e===`storage`?(0,b.jsx)(tn,{draft:t,set:n,ctx:c,objects:r.objects,onSectionErrors:o}):e===`components`?(0,b.jsx)(Ft,{draft:t,set:n,ctx:c,secrets:i}):e===`served`?(0,b.jsx)(Mt,{draft:t,set:n,ctx:c,namespaces:r.namespaces,clusters:r.clusters,planes:r.planes,onSelectorErrors:a}):(0,b.jsx)(Lt,{draft:t,set:n,ctx:c,namespaces:r.namespaces,clusters:r.clusters,secrets:i})}function un(e){return e}var b,x,dn;function fn(){return(fn=e((()=>{b=n(),t(),gt(),It(),Qe(),Ge(),it(),Tt(),te(),rt(),c(),f(),Et(),r(),ye(),h(),jt(),zt(),Xt(),en(),Pt(),on(),`${a}${s}`,x=[`PluginSection`,`PluginRegistration`,`PluginRequest`,`ManagementAuthConfig`,`DatabaseServerClass`,`DatabaseConfig`],dn=[{id:`basics`,label:`Basics`},{id:`served`,label:`Environments served`},{id:`components`,label:`Components and versions`},{id:`storage`,label:`Storage and access`},{id:`review`,label:`Review`}],ln.__docgenInfo={description:`PlaneStepBody renders the step current of the plane create flow. secrets
are the Secrets of the namespace of draft. The review step needs review.`,methods:[],displayName:`PlaneStepBody`,props:{current:{required:!0,tsType:{name:`string`},description:``},draft:{required:!0,tsType:{name:`PlaneDraft`},description:``},set:{required:!0,tsType:{name:`signature`,type:`function`,raw:`(path: DraftPath, value: unknown) => void`,signature:{arguments:[{type:{name:`DraftPath`},name:`path`},{type:{name:`unknown`},name:`value`}],return:{name:`void`}}},description:``},models:{required:!0,tsType:{name:`signature`,type:`object`,raw:`{
  environments: Environment[];
  namespaces: V1Namespace[];
  clusters: CamundaCluster[];
  platformConfigs: CamundaPlatformConfig[];
  releases: CamundaRelease[];
  sections: PluginSection[];
  registrations: PluginRegistration[];
  accessRequests: PluginRequest[];
  authConfigs: string[];
  objects: BuiltinObjects;
  planes: Plane[];
  sources: PlaneSources;
  images: ImagesTable;
}`,signature:{properties:[{key:`environments`,value:{name:`Array`,elements:[{name:`Environment`}],raw:`Environment[]`,required:!0}},{key:`namespaces`,value:{name:`Array`,elements:[{name:`V1Namespace`}],raw:`V1Namespace[]`,required:!0}},{key:`clusters`,value:{name:`Array`,elements:[{name:`CamundaCluster`}],raw:`CamundaCluster[]`,required:!0}},{key:`platformConfigs`,value:{name:`Array`,elements:[{name:`CamundaPlatformConfig`}],raw:`CamundaPlatformConfig[]`,required:!0}},{key:`releases`,value:{name:`Array`,elements:[{name:`CamundaRelease`}],raw:`CamundaRelease[]`,required:!0}},{key:`sections`,value:{name:`Array`,elements:[{name:`PluginSection`}],raw:`PluginSection[]`,required:!0}},{key:`registrations`,value:{name:`Array`,elements:[{name:`PluginRegistration`}],raw:`PluginRegistration[]`,required:!0}},{key:`accessRequests`,value:{name:`Array`,elements:[{name:`PluginRequest`}],raw:`PluginRequest[]`,required:!0}},{key:`authConfigs`,value:{name:`Array`,elements:[{name:`string`}],raw:`string[]`,required:!0}},{key:`objects`,value:{name:`BuiltinObjects`,required:!0}},{key:`planes`,value:{name:`Array`,elements:[{name:`Plane`}],raw:`Plane[]`,required:!0}},{key:`sources`,value:{name:`PlaneSources`,required:!0}},{key:`images`,value:{name:`ImagesTable`,required:!0}}]}},description:``},secrets:{required:!0,tsType:{name:`SecretRefs`},description:``},onSelectorErrors:{required:!0,tsType:{name:`signature`,type:`function`,raw:`(errors: ValidationError[]) => void`,signature:{arguments:[{type:{name:`Array`,elements:[{name:`ValidationError`}],raw:`ValidationError[]`},name:`errors`}],return:{name:`void`}}},description:``},onSectionErrors:{required:!0,tsType:{name:`signature`,type:`function`,raw:`(section: string, errors: ValidationError[]) => void`,signature:{arguments:[{type:{name:`string`},name:`section`},{type:{name:`Array`,elements:[{name:`ValidationError`}],raw:`ValidationError[]`},name:`errors`}],return:{name:`void`}}},description:``},review:{required:!1,tsType:{name:`signature`,type:`object`,raw:`{
  mode: WriteMode;
  preview: (change: Change) => Promise<Preview>;
  create: (change: Change) => Promise<WriteResult>;
  onWritten: (result: WriteResult) => void;
  blocked?: boolean;
  onBack?: () => void;
}`,signature:{properties:[{key:`mode`,value:{name:`WriteMode`,required:!0}},{key:`preview`,value:{name:`signature`,type:`function`,raw:`(change: Change) => Promise<Preview>`,signature:{arguments:[{type:{name:`Change`},name:`change`}],return:{name:`Promise`,elements:[{name:`Preview`}],raw:`Promise<Preview>`}},required:!0}},{key:`create`,value:{name:`signature`,type:`function`,raw:`(change: Change) => Promise<WriteResult>`,signature:{arguments:[{type:{name:`Change`},name:`change`}],return:{name:`Promise`,elements:[{name:`WriteResult`}],raw:`Promise<WriteResult>`}},required:!0}},{key:`onWritten`,value:{name:`signature`,type:`function`,raw:`(result: WriteResult) => void`,signature:{arguments:[{type:{name:`WriteResult`},name:`result`}],return:{name:`void`}},required:!0}},{key:`blocked`,value:{name:`boolean`,required:!1}},{key:`onBack`,value:{name:`signature`,type:`function`,raw:`() => void`,signature:{arguments:[],return:{name:`void`}},required:!1}}]}},description:``}}}})))()}function pn({data:e,initial:t,step:n,...r}){let i={environments:e.environments,namespaces:e.namespaces,clusters:e.clusters,platformConfigs:e.platformConfigs,releases:e.releases,sections:e.sections,registrations:e.registrations,accessRequests:e.accessRequests,authConfigs:e.authConfigs.map(e=>e.metadata?.name??``),objects:{DatabaseServerClass:e.databaseServerClasses,DatabaseConfig:e.databaseConfigs},planes:Ct(e.planes),sources:e.planes,images:e.images},[a,o]=(0,mn.useState)([]),[s,c]=(0,mn.useState)({}),l=cn(i,a,{},s),u=ht({steps:l,initial:t}),d=l.slice(0,l.findIndex(e=>e.id===n)+1);return(0,S.jsx)(ot,{steps:l.map(e=>({id:e.id,label:e.label,errors:d.includes(e)?e.check?.(u.draft):void 0})),current:n,children:(0,S.jsx)(ln,{current:n,draft:u.draft,set:u.set,models:i,secrets:[{name:`keycloak-admin`,keys:[`password`,`username`]}],onSelectorErrors:o,onSectionErrors:(e,t)=>c(n=>({...n,[e]:t})),review:r})})}var S,mn,hn,C,gn,w,T,E,D,O,_n,vn,yn,k,A,j,M,N,P,F,bn,xn,I,L,R,z,B,V,H,U,W,G,K,q,J,Y,X,Z,Q,$,Sn;function Cn(){return(Cn=e((()=>{S=n(),mn=t(),gt(),Dt(),$e(),it(),wt(),c(),_e(),ye(),fn(),Xt(),{expect:hn,fn:C,within:gn}=__STORYBOOK_MODULE_TEST__,w=(e,t,n,r)=>({apiVersion:`fleet.camunda.io/v1alpha1`,kind:`Environment`,metadata:{name:e},spec:{displayName:t,color:n,...r&&{platformConfigRef:r},releases:{allowed:[`camunda-8-9-23`],default:`camunda-8-9-23`},namespaceCreation:{allowed:!0,requiredLabelKeys:[`team`]},sections:{"management-database":{required:!0,allowed:[`existing-database-configs`,`management-database-server`],default:`management-database-server`},access:{allowed:[`gateway`]}},databaseServerClasses:[`cloudnative-pg`],parameters:{"management-database-server":{class:{claimEditable:!0,value:`cloudnative-pg`},overrides:{claimEditable:!0}},"existing-database-configs":{keycloak:{claimEditable:!0},identity:{claimEditable:!0},webModeler:{claimEditable:!0}}}}}),T=(e,t,n,r,i,a)=>({apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginSection`,metadata:{name:e},spec:{appliesTo:[`CamundaManagementClusterClaim`],label:t,description:n,selection:`One`,slot:r,order:i,...a&&{emptyOptionLabel:a}}}),E=(e,t,n,r)=>({apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginRegistration`,metadata:{name:e},spec:{mode:`Optional`,label:t,description:n,deletionPolicies:[`Delete`],serviceAccount:{name:e,namespace:`plugins`},...r},status:{conditions:[`Accepted`,`Ready`].map(e=>({type:e,status:`True`,reason:`Ready`,message:``,lastTransitionTime:`2026-11-10T00:00:00Z`}))}}),D={name:`camunda-operator`,version:`0.0.0`},O=e=>({type:`string`,minLength:1,title:e}),_n={type:`object`,properties:{cpu:{type:`string`},memory:{type:`string`}}},vn={type:`object`,title:`Size`,properties:{resources:{type:`object`,properties:{requests:_n,limits:_n}},instanceClass:{type:`string`}}},yn={apiVersion:`core.camunda.io/v1`,kind:`DatabaseServerClass`,metadata:{name:`cloudnative-pg`},spec:{controller:`camunda.io/cloudnative-pg`,sizes:[{name:`small`,description:`For development.`,size:{resources:{requests:{cpu:`1`,memory:`2Gi`}}}},{name:`large`,description:`For production.`,size:{resources:{requests:{cpu:`4`,memory:`16Gi`}}}}]},status:{conditions:[{type:`Accepted`,status:`True`,reason:`Accepted`,message:``,lastTransitionTime:`2026-11-10T00:00:00Z`}]}},k=e=>({apiVersion:`core.camunda.io/v1`,kind:`DatabaseConfig`,metadata:{namespace:`platform`,name:e},spec:{}}),A=(e,t)=>({apiVersion:`v1`,kind:`Namespace`,metadata:{name:e,...t&&{labels:{"fleet.camunda.io/environment":t}}}}),j=(e,t,n={})=>({apiVersion:`core.camunda.io/v1`,kind:`CamundaCluster`,metadata:{namespace:e,name:t,...n.holder&&{annotations:{"camunda.io/management-cluster":n.holder}}},spec:n.config===``?{}:{platformConfigRef:n.config??`basic-auth`},...n.gateway!==!1&&{status:{gateway:{grpcEndpoint:`${t}-gateway.${e}.svc:26500`,restEndpoint:`http://${t}-gateway.${e}.svc:8080`}}}}),M={environments:[w(`production`,`Production`,`#2E7D32`,`basic-auth`),w(`staging`,`Staging`,`#F9A825`,`basic-auth`)],namespaces:[A(`platform`,`production`),A(`team-orders`,`production`),A(`team-billing`,`production`),A(`team-search`,`staging`),A(`sandbox`)],clusters:[j(`team-orders`,`orders`),j(`team-billing`,`billing`,{holder:`ops/plane-legacy`}),j(`team-orders`,`orders-next`,{gateway:!1}),j(`team-billing`,`billing-sso`,{config:`sso`}),j(`team-search`,`search`,{config:``})],platformConfigs:[{apiVersion:`core.camunda.io/v1`,kind:`CamundaPlatformConfig`,metadata:{name:`basic-auth`},spec:{}},{apiVersion:`core.camunda.io/v1`,kind:`CamundaPlatformConfig`,metadata:{name:`sso`},spec:{auth:{method:`oidc`,oidc:{issuerUrl:`https://login.example.com/realms/camunda`}}}}],releases:[{apiVersion:`core.camunda.io/v1`,kind:`CamundaRelease`,metadata:{name:`camunda-8-9-23`},spec:{version:`8.9.23`}}],images:{schemaVersion:1,minors:{"8.9":{identity:{repository:`camunda/identity`,version:`8.9.10`},console:{repository:`camunda/console`,version:`8.9.122`},"web-modeler-restapi":{repository:`camunda/web-modeler-restapi`,version:`8.9.11`},keycloak:{repository:`camunda/keycloak`,tagPrefix:`quay-optimized-`,version:`26.6.4`}}}},sections:[T(`management-database`,`Databases`,`The databases of Keycloak, Management Identity, and Web Modeler.`,`managementDatabases`,80),T(`access`,`Access`,`How users and clients reach the cluster or the management plane from outside.`,`externalAccess`,60,`No access from outside`)],registrations:[E(`management-database-server`,`New PostgreSQL server`,`Runs a PostgreSQL server with one database for each component of the management plane.`,{sections:[`management-database`],controller:D,parameters:{type:`object`,required:[`class`],properties:{class:{type:`string`,minLength:1,title:`Class`},databases:{type:`array`,items:{type:`string`}},overrides:{type:`object`,title:`Overrides`,properties:{size:vn,instances:{type:`integer`,minimum:1,title:`Instances`},storageSize:{type:`string`,title:`Storage size`}}}}}}),E(`existing-database-configs`,`Existing databases`,`Uses DatabaseConfigs that are already in the namespace, one for each component.`,{sections:[`management-database`],controller:D,parameters:{type:`object`,properties:{keycloak:O(`Keycloak`),identity:O(`Management Identity`),webModeler:O(`Web Modeler`)}}}),E(`gateway`,`Gateway`,`Routes the plane through the shared Gateway.`,{sections:[`access`],parameterValues:{managementHostnamePattern:`{name}.mgmt.example.com`}})],accessRequests:[],authConfigs:[{apiVersion:`core.camunda.io/v1`,kind:`ManagementAuthConfig`,metadata:{name:`plane-legacy`}}],databaseServerClasses:[yn],databaseConfigs:[k(`keycloak-db`),k(`identity-db`),k(`modeler-db`)],planes:{clusters:[{apiVersion:`core.camunda.io/v1`,kind:`CamundaManagementCluster`,metadata:{namespace:`ops`,name:`plane-legacy`,labels:{[i]:`plane-legacy`}},spec:{identityProvider:{keycloak:{}}}}],claims:[{apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaManagementClusterClaim`,metadata:{namespace:`ops`,name:`plane-legacy`},spec:{environments:[`staging`],management:{identityProvider:{keycloak:{}}}}}],namespaces:[],environments:[]}},N={...Ee,environment:`production`,name:`plane-a`,namespace:{kind:`existing`,name:`platform`},mode:`keycloak`},P={...N,admin:{...de,username:`admin`,email:`admin@example.com`},console:!0},F={"management-database":[{section:`management-database`,registration:`management-database-server`,parameters:{class:`cloudnative-pg`,overrides:{size:{resources:{requests:{cpu:`1`,memory:`2Gi`}}},storageSize:`20Gi`}}}],access:[{section:`access`,registration:`gateway`}]},bn={apiVersion:`fleet.camunda.io/v1alpha1`,kind:`CamundaManagementClusterClaim`,metadata:{namespace:`platform`,name:`plane-a`,generation:1},spec:{environments:[`production`],management:{identityProvider:{keycloak:{}},identity:{admin:{}}},versions:{identity:`8.9.10`},plugins:F[`management-database`]},status:{environment:`production`,requests:[{section:`management-database`,registration:`management-database-server`,name:`plane-a-management-database`,outputsReady:`True`,ready:`True`}],conditions:[{type:`Ready`,status:`False`,reason:`Creating`,message:`The CamundaManagementCluster plane-a has not reported Ready yet.`,lastTransitionTime:`2026-11-10T00:00:00Z`},{type:`ManagementClusterReady`,status:`False`,reason:`Creating`,message:`The CamundaManagementCluster plane-a has not reported Ready yet.`,lastTransitionTime:`2026-11-10T00:00:00Z`}]}},xn={title:`planes/create/PlaneCreateFlow`,component:pn,args:{data:M,initial:N,step:`basics`,mode:`direct`,preview:C(async()=>({objects:[],errors:[]})),create:C(async()=>({ok:!0,mode:`direct`})),onWritten:C(),onBack:C()},render:e=>(0,S.jsx)(pn,{...e},JSON.stringify(e.initial))},I={name:`Basics`},L={name:`Basics with no Environment`,args:{data:{...M,environments:[]},initial:Ee}},R={name:`External Keycloak`,args:{initial:{...N,mode:`externalKeycloak`,externalKeycloak:{url:`https://keycloak.example.com/auth`,realm:`camunda-platform`,adminSecret:`keycloak-admin`}}}},z={name:`Environments served with every result`,args:{step:`served`,initial:{...N,platformConfig:`sso`,mode:`oidc`,served:[`production`,`staging`]}}},B={name:`Keycloak mode preview`,args:{step:`served`}},V={name:`Components and versions in Keycloak mode`,args:{step:`components`,initial:{...P,webModeler:!0}}},H={name:`Components and versions in OIDC mode`,args:{step:`components`,initial:{...P,platformConfig:`sso`,mode:`oidc`,admin:{...de,claimName:`sub`}}}},U={name:`Keycloak version with a warning`,args:{step:`components`,initial:{...P,versions:{keycloak:`26.7.0`}}}},W={name:`Storage and access with no access from outside`,args:{step:`storage`,initial:{...P,urls:{keycloak:`https://management.example.com/auth`}}}},G={name:`Storage and access with an access option`,args:{step:`storage`,initial:{...P,storage:{"management-database":[{section:`management-database`,registration:`existing-database-configs`,parameters:{keycloak:`keycloak-db`,identity:`identity-db`}}],access:[{section:`access`,registration:`gateway`}]}}}},K={name:`Storage and access in the page frame`,args:G.args,parameters:{layout:`fullscreen`},render:e=>(0,S.jsx)(Ot,{pathname:`/fleet/planes/new`,children:(0,S.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[et(`New management plane`),(0,S.jsx)(pn,{...e},JSON.stringify(e.initial))]})})},q={name:`Storage and access with a taken host`,args:{data:{...M,accessRequests:[{apiVersion:`plugins.camunda.io/v1alpha1`,kind:`PluginRequest`,metadata:{namespace:`ops`,name:`plane-b-access`},spec:{claimRef:{kind:`CamundaManagementClusterClaim`,name:`plane-b`},section:`access`,registration:`gateway`},status:{outputs:{managementHost:`plane-a.mgmt.example.com`}}}]},step:`storage`,initial:{...P,storage:{access:[{section:`access`,registration:`gateway`}]}}}},J={name:`Storage and access with a pick of a section that is gone`,args:{step:`storage`,initial:{...P,storage:{"dns-zone":[{section:`dns-zone`,registration:`route53`}]}}}},Y={name:`Storage and access with a default that keeps the resources`,args:{data:{...M,environments:M.environments.map(e=>e.metadata.name===`production`?{...e,spec:{...e.spec,deletionPolicy:`Orphan`}}:e)},step:`storage`,initial:{...P,storage:F}}},X={name:`Review in direct mode`,args:{step:`review`,initial:{...P,storage:F}},play:async({canvasElement:e})=>{let t=gn(gn(e).getByRole(`region`,{name:`Review`}));await hn(t.getByRole(`button`,{name:`Create`})).toBeVisible(),await hn(t.getByRole(`button`,{name:`Back`})).toBeVisible()}},Z={name:`Review in Git mode`,args:{step:`review`,mode:`git`,initial:{...P,namespace:{kind:`new`,name:`team-plane`,labels:{[o]:`production`,team:`platform`}},storage:F}}},Q={name:`Progress with every row pending`,parameters:{controls:{disable:!0}},render:()=>(0,S.jsx)(qt,{name:`plane-a`,sections:M.sections})},$={name:`Progress with the databases ready`,parameters:{controls:{disable:!0}},render:()=>(0,S.jsx)(qt,{name:`plane-a`,sections:M.sections,claim:bn})},Sn=[`Basics`,`BasicsWithNoEnvironment`,`ExternalKeycloak`,`EnvironmentsServedWithEveryResult`,`KeycloakModePreview`,`ComponentsAndVersionsInKeycloakMode`,`ComponentsAndVersionsInOidcMode`,`KeycloakVersionWithAWarning`,`StorageAndAccessWithNoAccessFromOutside`,`StorageAndAccessWithAnAccessOption`,`StorageAndAccessInThePageFrame`,`StorageAndAccessWithATakenHost`,`StorageAndAccessWithAPickOfASectionThatIsGone`,`StorageAndAccessWithADefaultThatKeepsTheResources`,`ReviewInDirectMode`,`ReviewInGitMode`,`ProgressWithEveryRowPending`,`ProgressWithTheDatabasesReady`],I.parameters={...I.parameters,docs:{...I.parameters?.docs,source:{originalSource:`{
  name: "Basics"
}`,...I.parameters?.docs?.source}}},L.parameters={...L.parameters,docs:{...L.parameters?.docs,source:{originalSource:`{
  name: "Basics with no Environment",
  args: {
    data: {
      ...data,
      environments: []
    },
    initial: EMPTY_PLANE_DRAFT
  }
}`,...L.parameters?.docs?.source}}},R.parameters={...R.parameters,docs:{...R.parameters?.docs,source:{originalSource:`{
  name: "External Keycloak",
  args: {
    initial: {
      ...basics,
      mode: "externalKeycloak",
      externalKeycloak: {
        url: "https://keycloak.example.com/auth",
        realm: "camunda-platform",
        adminSecret: "keycloak-admin"
      }
    }
  }
}`,...R.parameters?.docs?.source}}},z.parameters={...z.parameters,docs:{...z.parameters?.docs,source:{originalSource:`{
  name: "Environments served with every result",
  args: {
    step: "served",
    initial: {
      ...basics,
      platformConfig: "sso",
      mode: "oidc",
      served: ["production", "staging"]
    }
  }
}`,...z.parameters?.docs?.source}}},B.parameters={...B.parameters,docs:{...B.parameters?.docs,source:{originalSource:`{
  name: "Keycloak mode preview",
  args: {
    step: "served"
  }
}`,...B.parameters?.docs?.source}}},V.parameters={...V.parameters,docs:{...V.parameters?.docs,source:{originalSource:`{
  name: "Components and versions in Keycloak mode",
  args: {
    step: "components",
    initial: {
      ...components,
      webModeler: true
    }
  }
}`,...V.parameters?.docs?.source}}},H.parameters={...H.parameters,docs:{...H.parameters?.docs,source:{originalSource:`{
  name: "Components and versions in OIDC mode",
  args: {
    step: "components",
    initial: {
      ...components,
      platformConfig: "sso",
      mode: "oidc",
      admin: {
        ...EMPTY_ADMIN,
        claimName: "sub"
      }
    }
  }
}`,...H.parameters?.docs?.source}}},U.parameters={...U.parameters,docs:{...U.parameters?.docs,source:{originalSource:`{
  name: "Keycloak version with a warning",
  args: {
    step: "components",
    initial: {
      ...components,
      versions: {
        keycloak: "26.7.0"
      }
    }
  }
}`,...U.parameters?.docs?.source}}},W.parameters={...W.parameters,docs:{...W.parameters?.docs,source:{originalSource:`{
  name: "Storage and access with no access from outside",
  args: {
    step: "storage",
    initial: {
      ...components,
      urls: {
        keycloak: "https://management.example.com/auth"
      }
    }
  }
}`,...W.parameters?.docs?.source}}},G.parameters={...G.parameters,docs:{...G.parameters?.docs,source:{originalSource:`{
  name: "Storage and access with an access option",
  args: {
    step: "storage",
    initial: {
      ...components,
      storage: {
        "management-database": [{
          section: "management-database",
          registration: "existing-database-configs",
          parameters: {
            keycloak: "keycloak-db",
            identity: "identity-db"
          }
        }],
        access: [{
          section: "access",
          registration: "gateway"
        }]
      }
    }
  }
}`,...G.parameters?.docs?.source}}},K.parameters={...K.parameters,docs:{...K.parameters?.docs,source:{originalSource:`{
  name: "Storage and access in the page frame",
  args: StorageAndAccessWithAnAccessOption.args,
  parameters: {
    layout: "fullscreen"
  },
  render: args => <AppShell pathname="/fleet/planes/new">
      <div className="flex flex-col gap-6">
        {heading("New management plane")}
        <PlaneCreateHarness key={JSON.stringify(args.initial)} {...args} />
      </div>
    </AppShell>
}`,...K.parameters?.docs?.source}}},q.parameters={...q.parameters,docs:{...q.parameters?.docs,source:{originalSource:`{
  name: "Storage and access with a taken host",
  args: {
    data: {
      ...data,
      accessRequests: [{
        apiVersion: "plugins.camunda.io/v1alpha1",
        kind: "PluginRequest",
        metadata: {
          namespace: "ops",
          name: "plane-b-access"
        },
        spec: {
          claimRef: {
            kind: "CamundaManagementClusterClaim",
            name: "plane-b"
          },
          section: "access",
          registration: "gateway"
        },
        status: {
          outputs: {
            managementHost: "plane-a.mgmt.example.com"
          }
        }
      }] as unknown as PlaneCreateData["accessRequests"]
    },
    step: "storage",
    initial: {
      ...components,
      storage: {
        access: [{
          section: "access",
          registration: "gateway"
        }]
      }
    }
  }
}`,...q.parameters?.docs?.source}}},J.parameters={...J.parameters,docs:{...J.parameters?.docs,source:{originalSource:`{
  name: "Storage and access with a pick of a section that is gone",
  args: {
    step: "storage",
    initial: {
      ...components,
      storage: {
        "dns-zone": [{
          section: "dns-zone",
          registration: "route53"
        }]
      }
    }
  }
}`,...J.parameters?.docs?.source}}},Y.parameters={...Y.parameters,docs:{...Y.parameters?.docs,source:{originalSource:`{
  name: "Storage and access with a default that keeps the resources",
  args: {
    data: {
      ...data,
      environments: data.environments.map(e => e.metadata.name === "production" ? {
        ...e,
        spec: {
          ...e.spec,
          deletionPolicy: "Orphan" as const
        }
      } : e)
    },
    step: "storage",
    initial: {
      ...components,
      storage: reviewStorage
    }
  }
}`,...Y.parameters?.docs?.source}}},X.parameters={...X.parameters,docs:{...X.parameters?.docs,source:{originalSource:`{
  name: "Review in direct mode",
  args: {
    step: "review",
    initial: {
      ...components,
      storage: reviewStorage
    }
  },
  play: async ({
    canvasElement
  }) => {
    const review = within(within(canvasElement).getByRole("region", {
      name: "Review"
    }));
    await expect(review.getByRole("button", {
      name: "Create"
    })).toBeVisible();
    await expect(review.getByRole("button", {
      name: "Back"
    })).toBeVisible();
  }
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
        labels: {
          [ENVIRONMENT_LABEL]: "production",
          team: "platform"
        }
      },
      storage: reviewStorage
    }
  }
}`,...Z.parameters?.docs?.source}}},Q.parameters={...Q.parameters,docs:{...Q.parameters?.docs,source:{originalSource:`{
  name: "Progress with every row pending",
  parameters: {
    controls: {
      disable: true
    }
  },
  render: () => <PlaneProgressView name="plane-a" sections={data.sections as unknown as PluginSection[]} />
}`,...Q.parameters?.docs?.source}}},$.parameters={...$.parameters,docs:{...$.parameters?.docs,source:{originalSource:`{
  name: "Progress with the databases ready",
  parameters: {
    controls: {
      disable: true
    }
  },
  render: () => <PlaneProgressView name="plane-a" sections={data.sections as unknown as PluginSection[]} claim={progressClaim} />
}`,...$.parameters?.docs?.source}}}})))()}Cn();export{I as Basics,L as BasicsWithNoEnvironment,V as ComponentsAndVersionsInKeycloakMode,H as ComponentsAndVersionsInOidcMode,z as EnvironmentsServedWithEveryResult,R as ExternalKeycloak,B as KeycloakModePreview,U as KeycloakVersionWithAWarning,Q as ProgressWithEveryRowPending,$ as ProgressWithTheDatabasesReady,X as ReviewInDirectMode,Z as ReviewInGitMode,K as StorageAndAccessInThePageFrame,Y as StorageAndAccessWithADefaultThatKeepsTheResources,J as StorageAndAccessWithAPickOfASectionThatIsGone,q as StorageAndAccessWithATakenHost,G as StorageAndAccessWithAnAccessOption,W as StorageAndAccessWithNoAccessFromOutside,Sn as __namedExportsOrder,xn as default};