import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";import{n,t as r}from"./data-table-3tKv6EAu.js";import{n as i,t as a}from"./link-DOLMGIR2.js";import{i as o,n as s,r as c,t as l}from"./not-read-C3y41HUw.js";import{n as u,t as d}from"./condition-badge-CMJmUd3W.js";import{i as f,t as p}from"./class-view-qKRViL_T.js";import{a as m,n as h,o as g,r as _,s as v}from"./claim-tab-x-NZYu50.js";import{i as y,l as b}from"./unread-K7aHi6-q.js";import{a as x,i as S,n as C,o as w,t as T}from"./fixtures-DMDqXCZg.js";var E;function D(){return(D=e((()=>{E=`fleet.camunda.io/read-class-settings`})))()}function O({settings:e,known:t,knownUnread:n=!1,read:r}){return e?(0,M.jsxs)(h,{label:`Settings`,children:[(0,M.jsxs)(g,{children:[(0,M.jsx)(m,{label:`Group`,children:(0,M.jsx)(`span`,{className:`font-mono`,children:e.group})}),(0,M.jsx)(m,{label:`Kind`,children:(0,M.jsx)(`span`,{className:`font-mono`,children:e.kind})}),(0,M.jsx)(m,{label:`Name`,children:(0,M.jsx)(`span`,{className:`font-mono`,children:e.name})}),e.href&&t&&!n&&(0,M.jsxs)(M.Fragment,{children:[(0,M.jsx)(m,{label:`Image repository`,children:t.spec.imageRepository??`Not set`}),(0,M.jsx)(m,{label:`Base backup schedule`,children:t.spec.archive?.baseBackupSchedule??`Not set`}),(0,M.jsx)(m,{label:`PostgreSQL parameters`,children:k(t)})]})]}),e.href&&(t||n)&&(0,M.jsx)(i,{href:e.href,className:`relative self-start text-sm text-info underline hit-area hover:text-text`,children:`Edit the settings`}),e.href?(!t||n)&&(0,M.jsx)(`p`,{className:`text-sm text-muted`,children:n?o([e.kind]):`The ${e.kind} ${e.name} does not exist.`}):(0,M.jsx)(A,{settings:e,read:r})]}):(0,M.jsx)(h,{label:`Settings`,children:(0,M.jsx)(`p`,{className:`text-sm text-muted`,children:`The class names no settings.`})})}function k(e){let t=Object.keys(e.spec.parameters??{}).length;return t===0?`None`:t===1?`1 parameter`:`${t} parameters`}function A({settings:e,read:t}){return!t||t.ref.group!==e.group||t.ref.kind!==e.kind||t.ref.name!==e.name?(0,M.jsx)(`p`,{className:`text-sm text-muted`,children:`The page did not read this object when it opened. Reload the page to read it.`}):t.state===`read`?(0,M.jsxs)(`div`,{className:`flex flex-col gap-2`,children:[(0,M.jsxs)(`p`,{className:`text-sm text-muted`,children:[`The fleet manager read the object when the page opened, at`,` `,(0,M.jsx)(`time`,{dateTime:t.readAt,children:t.readAt}),`.`]}),(0,M.jsx)(_,{yaml:t.yaml,label:`${e.kind} YAML`})]}):(0,M.jsx)(`p`,{className:`text-sm text-warn`,children:j(e,t)})}function j(e,t){switch(t.state){case`refused`:return`${t.reason} ${N}`;case`not-installed`:return`The kind ${e.kind} of ${e.group} is not installed.`;case`namespaced`:return`The reference names a namespaced kind. The settings of a class are cluster-scoped. ${N}`;case`missing`:return`The ${e.kind} ${e.name} does not exist.`;case`forbidden`:return`The fleet manager has no right to read ${e.kind}. A ClusterRole with the label ${E}: "true" gives it that right.`;case`failed`:return`Could not read the ${e.kind} ${e.name}: ${t.message}`}}var M,N;function P(){return(P=e((()=>{M=t(),a(),v(),c(),D(),N=`Correct spec.parametersRef of the class.`,O.__docgenInfo={description:`SettingsReference is the Settings panel of a class page. settings is the
reference of the class, with href for a kind that the fleet manager
edits. For such a kind the panel shows a summary of known, the object
from the live list, but not while knownUnread, which is true while that
list is not read. It links to href unless the read list has no such
object. read is the read of the object of another
kind when the page opened. A read of another reference than settings is
not shown.`,methods:[],displayName:`SettingsReference`,props:{settings:{required:!1,tsType:{name:`intersection`,raw:`SettingsRef & { href?: string }`,elements:[{name:`SettingsRef`},{name:`signature`,type:`object`,raw:`{ href?: string }`,signature:{properties:[{key:`href`,value:{name:`string`,required:!1}}]}}]},description:``},known:{required:!1,tsType:{name:`CloudNativePGSettings`},description:``},knownUnread:{required:!1,tsType:{name:`boolean`},description:``,defaultValue:{value:`false`,computed:!1}},read:{required:!1,tsType:{name:`SettingsRead`},description:``}}}})))()}function F({name:e,sources:t,read:n,errors:r,stale:i=[]}){let a=b({errors:r,stale:i}),o=t.classes.find(t=>t.metadata.name===e),c=o&&p(o,t.servers),u=c?.settings?.href&&t.settings.find(e=>e.metadata.name===c.settings?.name);return(0,z.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[(0,z.jsxs)(`header`,{className:`flex min-w-0 flex-col gap-1`,children:[(0,z.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em] break-all`,children:e}),(0,z.jsx)(`p`,{className:`text-sm text-muted`,children:`Database class, read-only`})]}),r.map(e=>(0,z.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`Could not read `,e.kind,`: `,e.message]},e.kind)),c?(0,z.jsxs)(z.Fragment,{children:[a.includes(`DatabaseServerClass`)&&(0,z.jsx)(s,{noun:`class`}),(0,z.jsx)(I,{detail:c}),(0,z.jsx)(O,{settings:c.settings,known:u||void 0,knownUnread:a.includes(`CloudNativePGSettings`),read:n}),(0,z.jsx)(L,{detail:c}),(0,z.jsx)(R,{detail:c,unread:a.includes(`DatabaseServer`)})]}):a.includes(`DatabaseServerClass`)?(0,z.jsx)(l,{kinds:[`DatabaseServerClass`]}):(0,z.jsx)(`p`,{className:`text-sm`,children:`This class no longer exists.`})]})}function I({detail:e}){let{accepted:t}=e;return(0,z.jsxs)(h,{label:`Controller`,children:[(0,z.jsxs)(g,{children:[(0,z.jsx)(m,{label:`Controller`,children:(0,z.jsx)(`span`,{className:`font-mono`,children:e.controller})}),(0,z.jsx)(m,{label:`State`,children:t?(0,z.jsx)(d,{type:`Accepted`,condition:{type:`Accepted`,...t}}):(0,z.jsx)(`span`,{className:`text-warn`,children:e.state.text})}),t?.message&&(0,z.jsx)(m,{label:`Message`,children:t.message})]}),!t&&(0,z.jsx)(`p`,{className:`text-sm text-muted`,children:`No controller serves the class, so its servers show no Ready condition and do not start.`}),t?.updating&&(0,z.jsx)(`p`,{className:`text-sm text-muted`,children:`The controller did not check the last change of the class yet.`}),e.deleting&&(0,z.jsx)(`p`,{className:`text-sm text-warn`,children:`The class is being deleted. It stays while a server uses it.`})]})}function L({detail:e}){return(0,z.jsx)(h,{label:`Size offers`,children:e.offers.length===0?(0,z.jsx)(`p`,{className:`text-sm text-muted`,children:`The class offers no sizes, so a new server can take any size.`}):(0,z.jsx)(r,{label:`Size offers of the class`,toolbar:!1,columns:[{key:`name`,label:`Name`},{key:`description`,label:`Description`},{key:`cpu`,label:`CPU (request / limit)`},{key:`memory`,label:`Memory (request / limit)`},{key:`instanceClass`,label:`Instance class`}],rows:e.offers.map(e=>({id:e.name,cells:{name:(0,z.jsx)(`span`,{className:`font-mono`,children:e.name}),description:e.description||`-`,cpu:e.cpu,memory:e.memory,instanceClass:e.instanceClass}}))})})}function R({detail:e,unread:t}){return(0,z.jsx)(h,{label:`Servers`,children:t?(0,z.jsx)(l,{kinds:[`DatabaseServer`]}):e.servers.length===0?(0,z.jsx)(`p`,{className:`text-sm text-muted`,children:`No server uses the class.`}):(0,z.jsx)(r,{label:`Servers of the class`,toolbar:!1,columns:[{key:`namespace`,label:`Namespace`},{key:`name`,label:`Name`},{key:`ready`,label:`Ready`},{key:`version`,label:`Version`}],rows:e.servers.map(e=>({id:`${e.namespace}/${e.name}`,cells:{namespace:e.namespace,name:(0,z.jsx)(`span`,{className:`font-mono`,children:e.name}),ready:(0,z.jsx)(d,{type:`Ready`,condition:e.ready}),version:e.version??`Not reported yet`}}))})})}var z;function B(){return(B=e((()=>{z=t(),v(),n(),c(),u(),f(),y(),P(),w(),F.__docgenInfo={description:`ClassDetailPage is the read-only page of the database class called name.
read is the read of a settings object of a kind that the fleet manager
does not edit, made when the page opened. errors holds the error of each
failed watch, and stale the kind of each list that is not current
(staleKinds). While DatabaseServerClass is not read and the page has a
copy of the class, the page shows that copy and says that the copy can
be old. Once a read of DatabaseServerClass has no class of the name, the
page says that it no longer exists.`,methods:[],displayName:`ClassDetailPage`,props:{name:{required:!0,tsType:{name:`string`},description:``},sources:{required:!0,tsType:{name:`signature`,type:`object`,raw:`{
  classes: DatabaseServerClass[];
  servers: DatabaseServer[];
  settings: CloudNativePGSettings[];
}`,signature:{properties:[{key:`classes`,value:{name:`Array`,elements:[{name:`DatabaseServerClass`}],raw:`DatabaseServerClass[]`,required:!0}},{key:`servers`,value:{name:`Array`,elements:[{name:`DatabaseServer`}],raw:`DatabaseServer[]`,required:!0}},{key:`settings`,value:{name:`Array`,elements:[{name:`CloudNativePGSettings`}],raw:`CloudNativePGSettings[]`,required:!0}}]}},description:``},read:{required:!1,tsType:{name:`SettingsRead`},description:``},errors:{required:!0,tsType:{name:`Array`,elements:[{name:`ReadError`}],raw:`ReadError[]`},description:``},stale:{required:!1,tsType:{name:`unknown`},description:``,defaultValue:{value:`[]`,computed:!1}}}}})))()}var V,H,U,W,G,K,q,J,Y,X,Z,Q;function $(){return($=e((()=>{B(),S(),{expect:V,userEvent:H,within:U}=__STORYBOOK_MODULE_TEST__,W={title:`setup/database-classes/ClassDetail`,component:F,args:{name:`cloudnative-pg`,sources:C(),errors:[]}},G={name:`Accepted class with its settings, size offers, and servers`},K={name:`Class that its controller refused`,args:{name:`cloudnative-pg-large`}},q={name:`Class that no controller serves, settings kind not installed`,args:{name:`managed-postgres`,read:{ref:T,state:`not-installed`}}},J={name:`Settings of another kind, read as YAML`,args:{name:`managed-postgres`,read:x},play:async({canvasElement:e})=>{let t=U(e);await H.click(t.getByRole(`button`,{name:`Show YAML`})),await V(t.getByRole(`region`,{name:`ManagedPostgresSettings YAML`})).toHaveTextContent(`region: eu-west-1`)}},Y={name:`Settings of another kind that the fleet manager may not read`,args:{name:`managed-postgres`,read:{ref:T,state:`forbidden`}}},X={name:`Class and settings lists that are not current`,args:{stale:[`DatabaseServerClass`,`CloudNativePGSettings`]}},Z={name:`Class that no longer exists`,args:{name:`removed`}},Q=[`Accepted`,`Refused`,`WithoutController`,`OtherKindRead`,`OtherKindForbidden`,`NotCurrent`,`Gone`],G.parameters={...G.parameters,docs:{...G.parameters?.docs,source:{originalSource:`{
  name: "Accepted class with its settings, size offers, and servers"
}`,...G.parameters?.docs?.source}}},K.parameters={...K.parameters,docs:{...K.parameters?.docs,source:{originalSource:`{
  name: "Class that its controller refused",
  args: {
    name: "cloudnative-pg-large"
  }
}`,...K.parameters?.docs?.source}}},q.parameters={...q.parameters,docs:{...q.parameters?.docs,source:{originalSource:`{
  name: "Class that no controller serves, settings kind not installed",
  args: {
    name: "managed-postgres",
    read: {
      ref: MANAGED_REF,
      state: "not-installed"
    }
  }
}`,...q.parameters?.docs?.source}}},J.parameters={...J.parameters,docs:{...J.parameters?.docs,source:{originalSource:`{
  name: "Settings of another kind, read as YAML",
  args: {
    name: "managed-postgres",
    read: managedRead
  },
  play: async ({
    canvasElement
  }) => {
    const canvas = within(canvasElement);
    await userEvent.click(canvas.getByRole("button", {
      name: "Show YAML"
    }));
    await expect(canvas.getByRole("region", {
      name: "ManagedPostgresSettings YAML"
    })).toHaveTextContent("region: eu-west-1");
  }
}`,...J.parameters?.docs?.source}}},Y.parameters={...Y.parameters,docs:{...Y.parameters?.docs,source:{originalSource:`{
  name: "Settings of another kind that the fleet manager may not read",
  args: {
    name: "managed-postgres",
    read: {
      ref: MANAGED_REF,
      state: "forbidden"
    }
  }
}`,...Y.parameters?.docs?.source}}},X.parameters={...X.parameters,docs:{...X.parameters?.docs,source:{originalSource:`{
  name: "Class and settings lists that are not current",
  args: {
    stale: ["DatabaseServerClass", "CloudNativePGSettings"]
  }
}`,...X.parameters?.docs?.source}}},Z.parameters={...Z.parameters,docs:{...Z.parameters?.docs,source:{originalSource:`{
  name: "Class that no longer exists",
  args: {
    name: "removed"
  }
}`,...Z.parameters?.docs?.source}}}})))()}$();export{G as Accepted,Z as Gone,X as NotCurrent,Y as OtherKindForbidden,J as OtherKindRead,K as Refused,q as WithoutController,Q as __namedExportsOrder,W as default};