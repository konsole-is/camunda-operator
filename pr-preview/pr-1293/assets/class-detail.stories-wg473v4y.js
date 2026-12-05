import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";import{n,t as r}from"./data-table-K95g_p43.js";import{n as i,t as a}from"./link-DOLMGIR2.js";import{n as o,r as s,t as c}from"./not-read-RuqQXk-B.js";import{n as l,t as u}from"./condition-badge-xmo_pHKw.js";import{i as d,t as f}from"./class-view-BJoDMgnP.js";import{a as p,n as m,o as h,r as g,s as _}from"./claim-tab-uNnttbtu.js";import{o as v}from"./unread-Do34-4tt.js";import{a as y,i as b,n as x,o as S,t as C}from"./fixtures-icEJFMtc.js";var w;function T(){return(T=e((()=>{w=`fleet.camunda.io/read-class-settings`})))()}function E({settings:e,known:t,knownUnread:n=!1,read:r}){return e?(0,A.jsxs)(m,{label:`Settings`,children:[(0,A.jsxs)(h,{children:[(0,A.jsx)(p,{label:`Group`,children:(0,A.jsx)(`span`,{className:`font-mono`,children:e.group})}),(0,A.jsx)(p,{label:`Kind`,children:(0,A.jsx)(`span`,{className:`font-mono`,children:e.kind})}),(0,A.jsx)(p,{label:`Name`,children:(0,A.jsx)(`span`,{className:`font-mono`,children:e.name})}),e.href&&t&&!n&&(0,A.jsxs)(A.Fragment,{children:[(0,A.jsx)(p,{label:`Image repository`,children:t.spec.imageRepository??`Not set`}),(0,A.jsx)(p,{label:`Base backup schedule`,children:t.spec.archive?.baseBackupSchedule??`Not set`}),(0,A.jsx)(p,{label:`PostgreSQL parameters`,children:D(t)})]})]}),e.href&&(t||n)&&(0,A.jsx)(i,{href:e.href,className:`relative self-start text-sm text-info underline hit-area hover:text-text`,children:`Edit the settings`}),e.href?(!t||n)&&(0,A.jsx)(`p`,{className:`text-sm text-muted`,children:n?s([e.kind]):`The ${e.kind} ${e.name} does not exist.`}):(0,A.jsx)(O,{settings:e,read:r})]}):(0,A.jsx)(m,{label:`Settings`,children:(0,A.jsx)(`p`,{className:`text-sm text-muted`,children:`The class names no settings.`})})}function D(e){let t=Object.keys(e.spec.parameters??{}).length;return t===0?`None`:t===1?`1 parameter`:`${t} parameters`}function O({settings:e,read:t}){return!t||t.ref.group!==e.group||t.ref.kind!==e.kind||t.ref.name!==e.name?(0,A.jsx)(`p`,{className:`text-sm text-muted`,children:`The page did not read this object when it opened. Reload the page to read it.`}):t.state===`read`?(0,A.jsxs)(`div`,{className:`flex flex-col gap-2`,children:[(0,A.jsxs)(`p`,{className:`text-sm text-muted`,children:[`The fleet manager read the object when the page opened, at`,` `,(0,A.jsx)(`time`,{dateTime:t.readAt,children:t.readAt}),`.`]}),(0,A.jsx)(g,{yaml:t.yaml,label:`${e.kind} YAML`})]}):(0,A.jsx)(`p`,{className:`text-sm text-warn`,children:k(e,t)})}function k(e,t){switch(t.state){case`refused`:return`${t.reason} ${j}`;case`not-installed`:return`The kind ${e.kind} of ${e.group} is not installed.`;case`namespaced`:return`The reference names a namespaced kind. The settings of a class are cluster-scoped. ${j}`;case`missing`:return`The ${e.kind} ${e.name} does not exist.`;case`forbidden`:return`The fleet manager has no right to read ${e.kind}. A ClusterRole with the label ${w}: "true" gives it that right.`;case`failed`:return`Could not read the ${e.kind} ${e.name}: ${t.message}`}}var A,j;function M(){return(M=e((()=>{A=t(),a(),_(),o(),T(),j=`Correct spec.parametersRef of the class.`,E.__docgenInfo={description:`SettingsReference is the Settings panel of a class page. settings is the
reference of the class, with href for a kind that the fleet manager
edits. For such a kind the panel shows a summary of known, the object
from the live list, but not while knownUnread, which is true while that
list is not read. It links to href unless the read list has no such
object. read is the read of the object of another
kind when the page opened. A read of another reference than settings is
not shown.`,methods:[],displayName:`SettingsReference`,props:{settings:{required:!1,tsType:{name:`intersection`,raw:`SettingsRef & { href?: string }`,elements:[{name:`SettingsRef`},{name:`signature`,type:`object`,raw:`{ href?: string }`,signature:{properties:[{key:`href`,value:{name:`string`,required:!1}}]}}]},description:``},known:{required:!1,tsType:{name:`CloudNativePGSettings`},description:``},knownUnread:{required:!1,tsType:{name:`boolean`},description:``,defaultValue:{value:`false`,computed:!1}},read:{required:!1,tsType:{name:`SettingsRead`},description:``}}}})))()}function N({name:e,sources:t,read:n,errors:r,stale:i=[]}){let a=v({errors:r,stale:i}),o=t.classes.find(t=>t.metadata.name===e),s=o&&f(o,t.servers),l=s?.settings?.href&&t.settings.find(e=>e.metadata.name===s.settings?.name);return(0,L.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[(0,L.jsxs)(`header`,{className:`flex min-w-0 flex-col gap-1`,children:[(0,L.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em] break-all`,children:e}),(0,L.jsx)(`p`,{className:`text-sm text-muted`,children:`Database class, read-only`})]}),r.map(e=>(0,L.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`Could not read `,e.kind,`: `,e.message]},e.kind)),s?(0,L.jsxs)(L.Fragment,{children:[a.includes(`DatabaseServerClass`)&&(0,L.jsx)(`p`,{className:`text-sm text-muted`,children:`This is the class as the page last read it. It can be old.`}),(0,L.jsx)(P,{detail:s}),(0,L.jsx)(E,{settings:s.settings,known:l||void 0,knownUnread:a.includes(`CloudNativePGSettings`),read:n}),(0,L.jsx)(F,{detail:s}),(0,L.jsx)(I,{detail:s,unread:a.includes(`DatabaseServer`)})]}):a.includes(`DatabaseServerClass`)?(0,L.jsx)(c,{kinds:[`DatabaseServerClass`]}):(0,L.jsx)(`p`,{className:`text-sm`,children:`This class no longer exists.`})]})}function P({detail:e}){let{accepted:t}=e;return(0,L.jsxs)(m,{label:`Controller`,children:[(0,L.jsxs)(h,{children:[(0,L.jsx)(p,{label:`Controller`,children:(0,L.jsx)(`span`,{className:`font-mono`,children:e.controller})}),(0,L.jsx)(p,{label:`State`,children:t?(0,L.jsx)(u,{type:`Accepted`,condition:{type:`Accepted`,...t}}):(0,L.jsx)(`span`,{className:`text-warn`,children:e.state.text})}),t?.message&&(0,L.jsx)(p,{label:`Message`,children:t.message})]}),!t&&(0,L.jsx)(`p`,{className:`text-sm text-muted`,children:`No controller serves the class, so its servers show no Ready condition and do not start.`}),t?.updating&&(0,L.jsx)(`p`,{className:`text-sm text-muted`,children:`The controller did not check the last change of the class yet.`}),e.deleting&&(0,L.jsx)(`p`,{className:`text-sm text-warn`,children:`The class is being deleted. It stays while a server uses it.`})]})}function F({detail:e}){return(0,L.jsx)(m,{label:`Size offers`,children:e.offers.length===0?(0,L.jsx)(`p`,{className:`text-sm text-muted`,children:`The class offers no sizes, so a new server can take any size.`}):(0,L.jsx)(r,{label:`Size offers of the class`,toolbar:!1,columns:[{key:`name`,label:`Name`},{key:`description`,label:`Description`},{key:`cpu`,label:`CPU (request / limit)`},{key:`memory`,label:`Memory (request / limit)`},{key:`instanceClass`,label:`Instance class`}],rows:e.offers.map(e=>({id:e.name,cells:{name:(0,L.jsx)(`span`,{className:`font-mono`,children:e.name}),description:e.description||`-`,cpu:e.cpu,memory:e.memory,instanceClass:e.instanceClass}}))})})}function I({detail:e,unread:t}){return(0,L.jsx)(m,{label:`Servers`,children:t?(0,L.jsx)(c,{kinds:[`DatabaseServer`]}):e.servers.length===0?(0,L.jsx)(`p`,{className:`text-sm text-muted`,children:`No server uses the class.`}):(0,L.jsx)(r,{label:`Servers of the class`,toolbar:!1,columns:[{key:`namespace`,label:`Namespace`},{key:`name`,label:`Name`},{key:`ready`,label:`Ready`},{key:`version`,label:`Version`}],rows:e.servers.map(e=>({id:`${e.namespace}/${e.name}`,cells:{namespace:e.namespace,name:(0,L.jsx)(`span`,{className:`font-mono`,children:e.name}),ready:(0,L.jsx)(u,{type:`Ready`,condition:e.ready}),version:e.version??`Not reported yet`}}))})})}var L;function R(){return(R=e((()=>{L=t(),_(),n(),o(),l(),d(),M(),S(),N.__docgenInfo={description:`ClassDetailPage is the read-only page of the database class called name.
read is the read of a settings object of a kind that the fleet manager
does not edit, made when the page opened. errors holds the error of each
failed watch, and stale the kind of each list whose watch is not fresh
(freshKey). While DatabaseServerClass is not read and the page has a copy
of the class, the page shows that copy and says that the copy can be old.
Once a read of DatabaseServerClass has no class of the name, the page says
that it no longer exists.`,methods:[],displayName:`ClassDetailPage`,props:{name:{required:!0,tsType:{name:`string`},description:``},sources:{required:!0,tsType:{name:`signature`,type:`object`,raw:`{
  classes: DatabaseServerClass[];
  servers: DatabaseServer[];
  settings: CloudNativePGSettings[];
}`,signature:{properties:[{key:`classes`,value:{name:`Array`,elements:[{name:`DatabaseServerClass`}],raw:`DatabaseServerClass[]`,required:!0}},{key:`servers`,value:{name:`Array`,elements:[{name:`DatabaseServer`}],raw:`DatabaseServer[]`,required:!0}},{key:`settings`,value:{name:`Array`,elements:[{name:`CloudNativePGSettings`}],raw:`CloudNativePGSettings[]`,required:!0}}]}},description:``},read:{required:!1,tsType:{name:`SettingsRead`},description:``},errors:{required:!0,tsType:{name:`Array`,elements:[{name:`ReadError`}],raw:`ReadError[]`},description:``},stale:{required:!1,tsType:{name:`unknown`},description:``,defaultValue:{value:`[]`,computed:!1}}}}})))()}var z,B,V,H,U,W,G,K,q,J,Y,X;function Z(){return(Z=e((()=>{R(),b(),{expect:z,userEvent:B,within:V}=__STORYBOOK_MODULE_TEST__,H={title:`setup/database-classes/ClassDetail`,component:N,args:{name:`cloudnative-pg`,sources:x(),errors:[]}},U={name:`Accepted class with its settings, size offers, and servers`},W={name:`Class that its controller refused`,args:{name:`cloudnative-pg-large`}},G={name:`Class that no controller serves, settings kind not installed`,args:{name:`managed-postgres`,read:{ref:C,state:`not-installed`}}},K={name:`Settings of another kind, read as YAML`,args:{name:`managed-postgres`,read:y},play:async({canvasElement:e})=>{let t=V(e);await B.click(t.getByRole(`button`,{name:`Show YAML`})),await z(t.getByRole(`region`,{name:`ManagedPostgresSettings YAML`})).toHaveTextContent(`region: eu-west-1`)}},q={name:`Settings of another kind that the fleet manager may not read`,args:{name:`managed-postgres`,read:{ref:C,state:`forbidden`}}},J={name:`Class and settings lists that are not current`,args:{stale:[`DatabaseServerClass`,`CloudNativePGSettings`]}},Y={name:`Class that no longer exists`,args:{name:`removed`}},X=[`Accepted`,`Refused`,`WithoutController`,`OtherKindRead`,`OtherKindForbidden`,`NotCurrent`,`Gone`],U.parameters={...U.parameters,docs:{...U.parameters?.docs,source:{originalSource:`{
  name: "Accepted class with its settings, size offers, and servers"
}`,...U.parameters?.docs?.source}}},W.parameters={...W.parameters,docs:{...W.parameters?.docs,source:{originalSource:`{
  name: "Class that its controller refused",
  args: {
    name: "cloudnative-pg-large"
  }
}`,...W.parameters?.docs?.source}}},G.parameters={...G.parameters,docs:{...G.parameters?.docs,source:{originalSource:`{
  name: "Class that no controller serves, settings kind not installed",
  args: {
    name: "managed-postgres",
    read: {
      ref: MANAGED_REF,
      state: "not-installed"
    }
  }
}`,...G.parameters?.docs?.source}}},K.parameters={...K.parameters,docs:{...K.parameters?.docs,source:{originalSource:`{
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
}`,...K.parameters?.docs?.source}}},q.parameters={...q.parameters,docs:{...q.parameters?.docs,source:{originalSource:`{
  name: "Settings of another kind that the fleet manager may not read",
  args: {
    name: "managed-postgres",
    read: {
      ref: MANAGED_REF,
      state: "forbidden"
    }
  }
}`,...q.parameters?.docs?.source}}},J.parameters={...J.parameters,docs:{...J.parameters?.docs,source:{originalSource:`{
  name: "Class and settings lists that are not current",
  args: {
    stale: ["DatabaseServerClass", "CloudNativePGSettings"]
  }
}`,...J.parameters?.docs?.source}}},Y.parameters={...Y.parameters,docs:{...Y.parameters?.docs,source:{originalSource:`{
  name: "Class that no longer exists",
  args: {
    name: "removed"
  }
}`,...Y.parameters?.docs?.source}}}})))()}Z();export{U as Accepted,Y as Gone,J as NotCurrent,q as OtherKindForbidden,K as OtherKindRead,W as Refused,G as WithoutController,X as __namedExportsOrder,H as default};