import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";import{n,t as r}from"./data-table-baSvulQy.js";import{i,n as a,r as o,t as s}from"./not-read-C3y41HUw.js";import{n as c,t as l}from"./condition-badge-xIhUDmZN.js";import{i as u,t as d}from"./class-view-VxohVQGJ.js";import{a as f,n as p,o as m,r as h,s as g}from"./claim-tab--Tufdfjb.js";import{i as _,l as v}from"./unread-K7aHi6-q.js";import{a as y,i as b,n as x,r as S,t as C}from"./fixtures-BeBz2Dhh.js";var w;function T(){return(T=e((()=>{w=`fleet.camunda.io/read-class-settings`})))()}function E({settings:e,known:t,knownUnread:n=!1,read:r}){return e?(0,k.jsxs)(p,{label:`Settings`,children:[(0,k.jsxs)(m,{children:[(0,k.jsx)(f,{label:`Group`,children:(0,k.jsx)(`span`,{className:`font-mono`,children:e.group})}),(0,k.jsx)(f,{label:`Kind`,children:(0,k.jsx)(`span`,{className:`font-mono`,children:e.kind})}),(0,k.jsx)(f,{label:`Name`,children:(0,k.jsx)(`span`,{className:`font-mono`,children:e.name})}),e.href&&t&&!n&&(0,k.jsxs)(k.Fragment,{children:[(0,k.jsx)(f,{label:`Image repository`,children:t.spec.imageRepository??`Not set`}),(0,k.jsx)(f,{label:`Base backup schedule`,children:t.spec.archive?.baseBackupSchedule??`Not set`})]})]}),e.href?(!t||n)&&(0,k.jsx)(`p`,{className:`text-sm text-muted`,children:n?i([e.kind]):`The ${e.kind} ${e.name} does not exist.`}):(0,k.jsx)(D,{settings:e,read:r})]}):(0,k.jsx)(p,{label:`Settings`,children:(0,k.jsx)(`p`,{className:`text-sm text-muted`,children:`The class names no settings.`})})}function D({settings:e,read:t}){return!t||t.ref.group!==e.group||t.ref.kind!==e.kind||t.ref.name!==e.name?(0,k.jsx)(`p`,{className:`text-sm text-muted`,children:`The page did not read this object when it opened. Reload the page to read it.`}):t.state===`read`?(0,k.jsxs)(`div`,{className:`flex flex-col gap-2`,children:[(0,k.jsxs)(`p`,{className:`text-sm text-muted`,children:[`The fleet manager read the object when the page opened, at`,` `,(0,k.jsx)(`time`,{dateTime:t.readAt,children:t.readAt}),`.`]}),(0,k.jsx)(h,{yaml:t.yaml,label:`${e.kind} YAML`})]}):(0,k.jsx)(`p`,{className:`text-sm text-warn`,children:O(e,t)})}function O(e,t){switch(t.state){case`refused`:return`${t.reason} ${A}`;case`not-installed`:return`The kind ${e.kind} of ${e.group} is not installed.`;case`namespaced`:return`The reference names a namespaced kind. The settings of a class are cluster-scoped. ${A}`;case`missing`:return`The ${e.kind} ${e.name} does not exist.`;case`forbidden`:return`The fleet manager has no right to read ${e.kind}. A ClusterRole with the label ${w}: "true" gives it that right.`;case`failed`:return`Could not read the ${e.kind} ${e.name}: ${t.message}`}}var k,A;function j(){return(j=e((()=>{k=t(),g(),o(),T(),A=`Correct spec.parametersRef of the class.`,E.__docgenInfo={description:`SettingsReference is the Settings panel of a class page, read-only.
settings is the reference of the class, with href for a kind that the
fleet manager edits. For such a kind the panel shows a summary of known,
the object from the live list, but not while knownUnread, which is true
while that list is not read. read is the read of the object of another
kind when the page opened. A read of another reference than settings is
not shown.`,methods:[],displayName:`SettingsReference`,props:{settings:{required:!1,tsType:{name:`intersection`,raw:`SettingsRef & { href?: string }`,elements:[{name:`SettingsRef`},{name:`signature`,type:`object`,raw:`{ href?: string }`,signature:{properties:[{key:`href`,value:{name:`string`,required:!1}}]}}]},description:``},known:{required:!1,tsType:{name:`CloudNativePGSettings`},description:``},knownUnread:{required:!1,tsType:{name:`boolean`},description:``,defaultValue:{value:`false`,computed:!1}},read:{required:!1,tsType:{name:`SettingsRead`},description:``}}}})))()}function M({name:e,sources:t,read:n,errors:r,stale:i=[]}){let o=v({errors:r,stale:i}),c=t.classes.find(t=>t.metadata.name===e),l=c&&d(c,t.servers),u=l?.settings?.href&&t.settings.find(e=>e.metadata.name===l.settings?.name);return(0,I.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[(0,I.jsxs)(`header`,{className:`flex min-w-0 flex-col gap-1`,children:[(0,I.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em] break-all`,children:e}),(0,I.jsx)(`p`,{className:`text-sm text-muted`,children:`Database class, read-only`})]}),r.map(e=>(0,I.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`Could not read `,e.kind,`: `,e.message]},e.kind)),l?(0,I.jsxs)(I.Fragment,{children:[o.includes(`DatabaseServerClass`)&&(0,I.jsx)(a,{noun:`class`}),(0,I.jsx)(N,{detail:l}),(0,I.jsx)(E,{settings:l.settings,known:u||void 0,knownUnread:o.includes(`CloudNativePGSettings`),read:n}),(0,I.jsx)(P,{detail:l}),(0,I.jsx)(F,{detail:l,unread:o.includes(`DatabaseServer`)})]}):o.includes(`DatabaseServerClass`)?(0,I.jsx)(s,{kinds:[`DatabaseServerClass`]}):(0,I.jsx)(`p`,{className:`text-sm`,children:`This class no longer exists.`})]})}function N({detail:e}){let{accepted:t}=e;return(0,I.jsxs)(p,{label:`Controller`,children:[(0,I.jsxs)(m,{children:[(0,I.jsx)(f,{label:`Controller`,children:(0,I.jsx)(`span`,{className:`font-mono`,children:e.controller})}),(0,I.jsx)(f,{label:`State`,children:t?(0,I.jsx)(l,{type:`Accepted`,condition:{type:`Accepted`,...t}}):(0,I.jsx)(`span`,{className:`text-warn`,children:e.state.text})}),t?.message&&(0,I.jsx)(f,{label:`Message`,children:t.message})]}),!t&&(0,I.jsx)(`p`,{className:`text-sm text-muted`,children:`No controller serves the class, so its servers show no Ready condition and do not start.`}),t?.updating&&(0,I.jsx)(`p`,{className:`text-sm text-muted`,children:`The controller did not check the last change of the class yet.`}),e.deleting&&(0,I.jsx)(`p`,{className:`text-sm text-warn`,children:`The class is being deleted. It stays while a server uses it.`})]})}function P({detail:e}){return(0,I.jsx)(p,{label:`Size offers`,children:e.offers.length===0?(0,I.jsx)(`p`,{className:`text-sm text-muted`,children:`The class offers no sizes, so a new server can take any size.`}):(0,I.jsx)(r,{label:`Size offers of the class`,toolbar:!1,columns:[{key:`name`,label:`Name`},{key:`description`,label:`Description`},{key:`cpu`,label:`CPU (request / limit)`},{key:`memory`,label:`Memory (request / limit)`},{key:`instanceClass`,label:`Instance class`}],rows:e.offers.map(e=>({id:e.name,cells:{name:(0,I.jsx)(`span`,{className:`font-mono`,children:e.name}),description:e.description||`-`,cpu:e.cpu,memory:e.memory,instanceClass:e.instanceClass}}))})})}function F({detail:e,unread:t}){return(0,I.jsx)(p,{label:`Servers`,children:t?(0,I.jsx)(s,{kinds:[`DatabaseServer`]}):e.servers.length===0?(0,I.jsx)(`p`,{className:`text-sm text-muted`,children:`No server uses the class.`}):(0,I.jsx)(r,{label:`Servers of the class`,toolbar:!1,columns:[{key:`namespace`,label:`Namespace`},{key:`name`,label:`Name`},{key:`ready`,label:`Ready`},{key:`version`,label:`Version`}],rows:e.servers.map(e=>({id:`${e.namespace}/${e.name}`,cells:{namespace:e.namespace,name:(0,I.jsx)(`span`,{className:`font-mono`,children:e.name}),ready:(0,I.jsx)(l,{type:`Ready`,condition:e.ready}),version:e.version??`Not reported yet`}}))})})}var I;function L(){return(L=e((()=>{I=t(),g(),n(),o(),c(),u(),_(),j(),y(),M.__docgenInfo={description:`ClassDetailPage is the read-only page of the database class called name.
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
}`,signature:{properties:[{key:`classes`,value:{name:`Array`,elements:[{name:`DatabaseServerClass`}],raw:`DatabaseServerClass[]`,required:!0}},{key:`servers`,value:{name:`Array`,elements:[{name:`DatabaseServer`}],raw:`DatabaseServer[]`,required:!0}},{key:`settings`,value:{name:`Array`,elements:[{name:`CloudNativePGSettings`}],raw:`CloudNativePGSettings[]`,required:!0}}]}},description:``},read:{required:!1,tsType:{name:`SettingsRead`},description:``},errors:{required:!0,tsType:{name:`Array`,elements:[{name:`ReadError`}],raw:`ReadError[]`},description:``},stale:{required:!1,tsType:{name:`unknown`},description:``,defaultValue:{value:`[]`,computed:!1}}}}})))()}var R,z,B,V,H,U,W,G,K,q,J,Y;function X(){return(X=e((()=>{L(),S(),{expect:R,userEvent:z,within:B}=__STORYBOOK_MODULE_TEST__,V={title:`setup/database-classes/ClassDetail`,component:M,args:{name:`cloudnative-pg`,sources:x(),errors:[]}},H={name:`Accepted class with its settings, size offers, and servers`},U={name:`Class that its controller refused`,args:{name:`cloudnative-pg-large`}},W={name:`Class that no controller serves, settings kind not installed`,args:{name:`managed-postgres`,read:{ref:C,state:`not-installed`}}},G={name:`Settings of another kind, read as YAML`,args:{name:`managed-postgres`,read:b},play:async({canvasElement:e})=>{let t=B(e);await z.click(t.getByRole(`button`,{name:`Show YAML`})),await R(t.getByRole(`region`,{name:`ManagedPostgresSettings YAML`})).toHaveTextContent(`region: eu-west-1`)}},K={name:`Settings of another kind that the fleet manager may not read`,args:{name:`managed-postgres`,read:{ref:C,state:`forbidden`}}},q={name:`Class and settings lists that are not current`,args:{stale:[`DatabaseServerClass`,`CloudNativePGSettings`]}},J={name:`Class that no longer exists`,args:{name:`removed`}},Y=[`Accepted`,`Refused`,`WithoutController`,`OtherKindRead`,`OtherKindForbidden`,`NotCurrent`,`Gone`],H.parameters={...H.parameters,docs:{...H.parameters?.docs,source:{originalSource:`{
  name: "Accepted class with its settings, size offers, and servers"
}`,...H.parameters?.docs?.source}}},U.parameters={...U.parameters,docs:{...U.parameters?.docs,source:{originalSource:`{
  name: "Class that its controller refused",
  args: {
    name: "cloudnative-pg-large"
  }
}`,...U.parameters?.docs?.source}}},W.parameters={...W.parameters,docs:{...W.parameters?.docs,source:{originalSource:`{
  name: "Class that no controller serves, settings kind not installed",
  args: {
    name: "managed-postgres",
    read: {
      ref: MANAGED_REF,
      state: "not-installed"
    }
  }
}`,...W.parameters?.docs?.source}}},G.parameters={...G.parameters,docs:{...G.parameters?.docs,source:{originalSource:`{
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
}`,...G.parameters?.docs?.source}}},K.parameters={...K.parameters,docs:{...K.parameters?.docs,source:{originalSource:`{
  name: "Settings of another kind that the fleet manager may not read",
  args: {
    name: "managed-postgres",
    read: {
      ref: MANAGED_REF,
      state: "forbidden"
    }
  }
}`,...K.parameters?.docs?.source}}},q.parameters={...q.parameters,docs:{...q.parameters?.docs,source:{originalSource:`{
  name: "Class and settings lists that are not current",
  args: {
    stale: ["DatabaseServerClass", "CloudNativePGSettings"]
  }
}`,...q.parameters?.docs?.source}}},J.parameters={...J.parameters,docs:{...J.parameters?.docs,source:{originalSource:`{
  name: "Class that no longer exists",
  args: {
    name: "removed"
  }
}`,...J.parameters?.docs?.source}}}})))()}X();export{H as Accepted,J as Gone,q as NotCurrent,K as OtherKindForbidden,G as OtherKindRead,U as Refused,W as WithoutController,Y as __namedExportsOrder,V as default};