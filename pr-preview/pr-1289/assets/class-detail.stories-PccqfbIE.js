import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";import{n,t as r}from"./data-table-CcZqGefg.js";import{n as i,r as a,t as o}from"./not-read-RuqQXk-B.js";import{n as s,t as c}from"./condition-badge-mZIgyEVT.js";import{i as l,t as u}from"./class-view-VxohVQGJ.js";import{a as d,n as f,o as p,r as m,s as h}from"./claim-tab-BETpJ_nZ.js";import{o as g}from"./unread-Do34-4tt.js";import{a as _,i as v,n as y,r as b,t as x}from"./fixtures-OkzFFT4d.js";var S;function C(){return(C=e((()=>{S=`fleet.camunda.io/read-class-settings`})))()}function w({settings:e,known:t,knownUnread:n=!1,read:r}){return e?(0,D.jsxs)(f,{label:`Settings`,children:[(0,D.jsxs)(p,{children:[(0,D.jsx)(d,{label:`Group`,children:(0,D.jsx)(`span`,{className:`font-mono`,children:e.group})}),(0,D.jsx)(d,{label:`Kind`,children:(0,D.jsx)(`span`,{className:`font-mono`,children:e.kind})}),(0,D.jsx)(d,{label:`Name`,children:(0,D.jsx)(`span`,{className:`font-mono`,children:e.name})}),e.href&&t&&!n&&(0,D.jsxs)(D.Fragment,{children:[(0,D.jsx)(d,{label:`Image repository`,children:t.spec.imageRepository??`Not set`}),(0,D.jsx)(d,{label:`Base backup schedule`,children:t.spec.archive?.baseBackupSchedule??`Not set`})]})]}),e.href?(!t||n)&&(0,D.jsx)(`p`,{className:`text-sm text-muted`,children:n?a([e.kind]):`The ${e.kind} ${e.name} does not exist.`}):(0,D.jsx)(T,{settings:e,read:r})]}):(0,D.jsx)(f,{label:`Settings`,children:(0,D.jsx)(`p`,{className:`text-sm text-muted`,children:`The class names no settings.`})})}function T({settings:e,read:t}){return!t||t.ref.group!==e.group||t.ref.kind!==e.kind||t.ref.name!==e.name?(0,D.jsx)(`p`,{className:`text-sm text-muted`,children:`The page did not read this object when it opened. Reload the page to read it.`}):t.state===`read`?(0,D.jsxs)(`div`,{className:`flex flex-col gap-2`,children:[(0,D.jsxs)(`p`,{className:`text-sm text-muted`,children:[`The fleet manager read the object when the page opened, at`,` `,(0,D.jsx)(`time`,{dateTime:t.readAt,children:t.readAt}),`.`]}),(0,D.jsx)(m,{yaml:t.yaml,label:`${e.kind} YAML`})]}):(0,D.jsx)(`p`,{className:`text-sm text-warn`,children:E(e,t)})}function E(e,t){switch(t.state){case`refused`:return`${t.reason} ${O}`;case`not-installed`:return`The kind ${e.kind} of ${e.group} is not installed.`;case`namespaced`:return`The reference names a namespaced kind. The settings of a class are cluster-scoped. ${O}`;case`missing`:return`The ${e.kind} ${e.name} does not exist.`;case`forbidden`:return`The fleet manager has no right to read ${e.kind}. A ClusterRole with the label ${S}: "true" gives it that right.`;case`failed`:return`Could not read the ${e.kind} ${e.name}: ${t.message}`}}var D,O;function k(){return(k=e((()=>{D=t(),h(),i(),C(),O=`Correct spec.parametersRef of the class.`,w.__docgenInfo={description:`SettingsReference is the Settings panel of a class page, read-only.
settings is the reference of the class, with href for a kind that the
fleet manager edits. For such a kind the panel shows a summary of known,
the object from the live list, but not while knownUnread, which is true
while that list is not read. read is the read of the object of another
kind when the page opened. A read of another reference than settings is
not shown.`,methods:[],displayName:`SettingsReference`,props:{settings:{required:!1,tsType:{name:`intersection`,raw:`SettingsRef & { href?: string }`,elements:[{name:`SettingsRef`},{name:`signature`,type:`object`,raw:`{ href?: string }`,signature:{properties:[{key:`href`,value:{name:`string`,required:!1}}]}}]},description:``},known:{required:!1,tsType:{name:`CloudNativePGSettings`},description:``},knownUnread:{required:!1,tsType:{name:`boolean`},description:``,defaultValue:{value:`false`,computed:!1}},read:{required:!1,tsType:{name:`SettingsRead`},description:``}}}})))()}function A({name:e,sources:t,read:n,errors:r,stale:i=[]}){let a=g({errors:r,stale:i}),s=t.classes.find(t=>t.metadata.name===e),c=s&&u(s,t.servers),l=c?.settings?.href&&t.settings.find(e=>e.metadata.name===c.settings?.name);return(0,P.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[(0,P.jsxs)(`header`,{className:`flex min-w-0 flex-col gap-1`,children:[(0,P.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em] break-all`,children:e}),(0,P.jsx)(`p`,{className:`text-sm text-muted`,children:`Database class, read-only`})]}),r.map(e=>(0,P.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`Could not read `,e.kind,`: `,e.message]},e.kind)),c?(0,P.jsxs)(P.Fragment,{children:[a.includes(`DatabaseServerClass`)&&(0,P.jsx)(`p`,{className:`text-sm text-muted`,children:`This is the class as the page last read it. It can be old.`}),(0,P.jsx)(j,{detail:c}),(0,P.jsx)(w,{settings:c.settings,known:l||void 0,knownUnread:a.includes(`CloudNativePGSettings`),read:n}),(0,P.jsx)(M,{detail:c}),(0,P.jsx)(N,{detail:c,unread:a.includes(`DatabaseServer`)})]}):a.includes(`DatabaseServerClass`)?(0,P.jsx)(o,{kinds:[`DatabaseServerClass`]}):(0,P.jsx)(`p`,{className:`text-sm`,children:`This class no longer exists.`})]})}function j({detail:e}){let{accepted:t}=e;return(0,P.jsxs)(f,{label:`Controller`,children:[(0,P.jsxs)(p,{children:[(0,P.jsx)(d,{label:`Controller`,children:(0,P.jsx)(`span`,{className:`font-mono`,children:e.controller})}),(0,P.jsx)(d,{label:`State`,children:t?(0,P.jsx)(c,{type:`Accepted`,condition:{type:`Accepted`,...t}}):(0,P.jsx)(`span`,{className:`text-warn`,children:e.state.text})}),t?.message&&(0,P.jsx)(d,{label:`Message`,children:t.message})]}),!t&&(0,P.jsx)(`p`,{className:`text-sm text-muted`,children:`No controller serves the class, so its servers show no Ready condition and do not start.`}),t?.updating&&(0,P.jsx)(`p`,{className:`text-sm text-muted`,children:`The controller did not check the last change of the class yet.`}),e.deleting&&(0,P.jsx)(`p`,{className:`text-sm text-warn`,children:`The class is being deleted. It stays while a server uses it.`})]})}function M({detail:e}){return(0,P.jsx)(f,{label:`Size offers`,children:e.offers.length===0?(0,P.jsx)(`p`,{className:`text-sm text-muted`,children:`The class offers no sizes, so a new server can take any size.`}):(0,P.jsx)(r,{label:`Size offers of the class`,toolbar:!1,columns:[{key:`name`,label:`Name`},{key:`description`,label:`Description`},{key:`cpu`,label:`CPU (request / limit)`},{key:`memory`,label:`Memory (request / limit)`},{key:`instanceClass`,label:`Instance class`}],rows:e.offers.map(e=>({id:e.name,cells:{name:(0,P.jsx)(`span`,{className:`font-mono`,children:e.name}),description:e.description||`-`,cpu:e.cpu,memory:e.memory,instanceClass:e.instanceClass}}))})})}function N({detail:e,unread:t}){return(0,P.jsx)(f,{label:`Servers`,children:t?(0,P.jsx)(o,{kinds:[`DatabaseServer`]}):e.servers.length===0?(0,P.jsx)(`p`,{className:`text-sm text-muted`,children:`No server uses the class.`}):(0,P.jsx)(r,{label:`Servers of the class`,toolbar:!1,columns:[{key:`namespace`,label:`Namespace`},{key:`name`,label:`Name`},{key:`ready`,label:`Ready`},{key:`version`,label:`Version`}],rows:e.servers.map(e=>({id:`${e.namespace}/${e.name}`,cells:{namespace:e.namespace,name:(0,P.jsx)(`span`,{className:`font-mono`,children:e.name}),ready:(0,P.jsx)(c,{type:`Ready`,condition:e.ready}),version:e.version??`Not reported yet`}}))})})}var P;function F(){return(F=e((()=>{P=t(),h(),n(),i(),s(),l(),k(),_(),A.__docgenInfo={description:`ClassDetailPage is the read-only page of the database class called name.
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
}`,signature:{properties:[{key:`classes`,value:{name:`Array`,elements:[{name:`DatabaseServerClass`}],raw:`DatabaseServerClass[]`,required:!0}},{key:`servers`,value:{name:`Array`,elements:[{name:`DatabaseServer`}],raw:`DatabaseServer[]`,required:!0}},{key:`settings`,value:{name:`Array`,elements:[{name:`CloudNativePGSettings`}],raw:`CloudNativePGSettings[]`,required:!0}}]}},description:``},read:{required:!1,tsType:{name:`SettingsRead`},description:``},errors:{required:!0,tsType:{name:`Array`,elements:[{name:`ReadError`}],raw:`ReadError[]`},description:``},stale:{required:!1,tsType:{name:`unknown`},description:``,defaultValue:{value:`[]`,computed:!1}}}}})))()}var I,L,R,z,B,V,H,U,W,G,K,q;function J(){return(J=e((()=>{F(),b(),{expect:I,userEvent:L,within:R}=__STORYBOOK_MODULE_TEST__,z={title:`setup/database-classes/ClassDetail`,component:A,args:{name:`cloudnative-pg`,sources:y(),errors:[]}},B={name:`Accepted class with its settings, size offers, and servers`},V={name:`Class that its controller refused`,args:{name:`cloudnative-pg-large`}},H={name:`Class that no controller serves, settings kind not installed`,args:{name:`managed-postgres`,read:{ref:x,state:`not-installed`}}},U={name:`Settings of another kind, read as YAML`,args:{name:`managed-postgres`,read:v},play:async({canvasElement:e})=>{let t=R(e);await L.click(t.getByRole(`button`,{name:`Show YAML`})),await I(t.getByRole(`region`,{name:`ManagedPostgresSettings YAML`})).toHaveTextContent(`region: eu-west-1`)}},W={name:`Settings of another kind that the fleet manager may not read`,args:{name:`managed-postgres`,read:{ref:x,state:`forbidden`}}},G={name:`Class and settings lists that are not current`,args:{stale:[`DatabaseServerClass`,`CloudNativePGSettings`]}},K={name:`Class that no longer exists`,args:{name:`removed`}},q=[`Accepted`,`Refused`,`WithoutController`,`OtherKindRead`,`OtherKindForbidden`,`NotCurrent`,`Gone`],B.parameters={...B.parameters,docs:{...B.parameters?.docs,source:{originalSource:`{
  name: "Accepted class with its settings, size offers, and servers"
}`,...B.parameters?.docs?.source}}},V.parameters={...V.parameters,docs:{...V.parameters?.docs,source:{originalSource:`{
  name: "Class that its controller refused",
  args: {
    name: "cloudnative-pg-large"
  }
}`,...V.parameters?.docs?.source}}},H.parameters={...H.parameters,docs:{...H.parameters?.docs,source:{originalSource:`{
  name: "Class that no controller serves, settings kind not installed",
  args: {
    name: "managed-postgres",
    read: {
      ref: MANAGED_REF,
      state: "not-installed"
    }
  }
}`,...H.parameters?.docs?.source}}},U.parameters={...U.parameters,docs:{...U.parameters?.docs,source:{originalSource:`{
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
}`,...U.parameters?.docs?.source}}},W.parameters={...W.parameters,docs:{...W.parameters?.docs,source:{originalSource:`{
  name: "Settings of another kind that the fleet manager may not read",
  args: {
    name: "managed-postgres",
    read: {
      ref: MANAGED_REF,
      state: "forbidden"
    }
  }
}`,...W.parameters?.docs?.source}}},G.parameters={...G.parameters,docs:{...G.parameters?.docs,source:{originalSource:`{
  name: "Class and settings lists that are not current",
  args: {
    stale: ["DatabaseServerClass", "CloudNativePGSettings"]
  }
}`,...G.parameters?.docs?.source}}},K.parameters={...K.parameters,docs:{...K.parameters?.docs,source:{originalSource:`{
  name: "Class that no longer exists",
  args: {
    name: "removed"
  }
}`,...K.parameters?.docs?.source}}}})))()}J();export{B as Accepted,K as Gone,G as NotCurrent,W as OtherKindForbidden,U as OtherKindRead,V as Refused,H as WithoutController,q as __namedExportsOrder,z as default};