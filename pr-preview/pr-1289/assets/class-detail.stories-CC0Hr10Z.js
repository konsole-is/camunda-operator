import{n as e}from"./rolldown-runtime-Bjp52BOI.js";import{t}from"./jsx-runtime-CndCZlyt.js";import{n,t as r}from"./data-table-DjBwxXVF.js";import{n as i,t as a}from"./not-read-RuqQXk-B.js";import{n as o,t as s}from"./condition-badge-7KWxwjxT.js";import{i as c,t as l}from"./class-view-VxohVQGJ.js";import{a as u,n as d,o as f,r as p,s as m}from"./claim-tab-BZwJ1Q_B.js";import{o as h}from"./unread-Do34-4tt.js";import{a as g,i as _,n as v,r as y,t as b}from"./fixtures-OkzFFT4d.js";var x;function S(){return(S=e((()=>{x=`fleet.camunda.io/read-class-settings`})))()}function C({settings:e,known:t,knownUnread:n=!1,read:r}){return e?(0,E.jsxs)(d,{label:`Settings`,children:[(0,E.jsxs)(f,{children:[(0,E.jsx)(u,{label:`Group`,children:(0,E.jsx)(`span`,{className:`font-mono`,children:e.group})}),(0,E.jsx)(u,{label:`Kind`,children:(0,E.jsx)(`span`,{className:`font-mono`,children:e.kind})}),(0,E.jsx)(u,{label:`Name`,children:(0,E.jsx)(`span`,{className:`font-mono`,children:e.name})}),e.href&&t&&(0,E.jsxs)(E.Fragment,{children:[(0,E.jsx)(u,{label:`Image repository`,children:t.spec.imageRepository??`Not set`}),(0,E.jsx)(u,{label:`Base backup schedule`,children:t.spec.archive?.baseBackupSchedule??`Not set`})]})]}),e.href?!t&&(0,E.jsx)(`p`,{className:`text-sm text-muted`,children:n?`Not known: the fleet manager has no current list of ${e.kind}.`:`The ${e.kind} ${e.name} does not exist.`}):(0,E.jsx)(w,{settings:e,read:r})]}):(0,E.jsx)(d,{label:`Settings`,children:(0,E.jsx)(`p`,{className:`text-sm text-muted`,children:`The class names no settings.`})})}function w({settings:e,read:t}){return!t||t.ref.group!==e.group||t.ref.kind!==e.kind||t.ref.name!==e.name?(0,E.jsx)(`p`,{className:`text-sm text-muted`,children:`The settings reference changed. Reload the page to read the new object.`}):t.state===`read`?(0,E.jsxs)(`div`,{className:`flex flex-col gap-2`,children:[(0,E.jsxs)(`p`,{className:`text-sm text-muted`,children:[`The fleet manager read the object when the page opened, at`,` `,(0,E.jsx)(`time`,{dateTime:t.readAt,children:t.readAt}),`.`]}),(0,E.jsx)(p,{yaml:t.yaml,label:`${e.kind} YAML`})]}):(0,E.jsx)(`p`,{className:`text-sm text-warn`,children:T(e,t)})}function T(e,t){switch(t.state){case`refused`:return`${t.reason} ${D}`;case`not-installed`:return`The kind ${e.kind} of ${e.group} is not installed.`;case`namespaced`:return`The reference names a namespaced kind. The settings of a class are cluster-scoped. ${D}`;case`missing`:return`The ${e.kind} ${e.name} does not exist.`;case`forbidden`:return`The fleet manager has no right to read ${e.kind}. A ClusterRole with the label ${x}: "true" gives it that right.`;case`failed`:return`Could not read the ${e.kind} ${e.name}: ${t.message}`}}var E,D;function O(){return(O=e((()=>{E=t(),m(),S(),D=`Correct spec.parametersRef of the class.`,C.__docgenInfo={description:`SettingsReference is the Settings panel of a class page, read-only.
settings is the reference of the class, with href for a kind that the
fleet manager edits. For such a kind the panel shows a summary of known,
the object from the live list, and knownUnread is true while that list
is not read. read is the read of the object of another kind when the page
opened. A read of another reference than settings is not shown.`,methods:[],displayName:`SettingsReference`,props:{settings:{required:!1,tsType:{name:`intersection`,raw:`SettingsRef & { href?: string }`,elements:[{name:`SettingsRef`},{name:`signature`,type:`object`,raw:`{ href?: string }`,signature:{properties:[{key:`href`,value:{name:`string`,required:!1}}]}}]},description:``},known:{required:!1,tsType:{name:`CloudNativePGSettings`},description:``},knownUnread:{required:!1,tsType:{name:`boolean`},description:``,defaultValue:{value:`false`,computed:!1}},read:{required:!1,tsType:{name:`SettingsRead`},description:``}}}})))()}function k({name:e,sources:t,read:n,errors:r,stale:i=[]}){let o=h({errors:r,stale:i}),s=t.classes.find(t=>t.metadata.name===e),c=s&&l(s,t.servers),u=c?.settings?.href&&t.settings.find(e=>e.metadata.name===c.settings?.name);return(0,N.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[(0,N.jsxs)(`header`,{className:`flex min-w-0 flex-col gap-1`,children:[(0,N.jsx)(`h1`,{className:`font-heading text-3xl font-bold tracking-[-0.02em] break-all`,children:e}),(0,N.jsx)(`p`,{className:`text-sm text-muted`,children:`Database class, read-only`})]}),r.map(e=>(0,N.jsxs)(`p`,{role:`alert`,className:`text-sm text-bad`,children:[`Could not read `,e.kind,`: `,e.message]},e.kind)),c?(0,N.jsxs)(N.Fragment,{children:[(0,N.jsx)(A,{detail:c}),(0,N.jsx)(C,{settings:c.settings,known:u||void 0,knownUnread:o.includes(`CloudNativePGSettings`),read:n}),(0,N.jsx)(j,{detail:c}),(0,N.jsx)(M,{detail:c,unread:o.includes(`DatabaseServer`)})]}):o.includes(`DatabaseServerClass`)?(0,N.jsx)(a,{kinds:[`DatabaseServerClass`]}):(0,N.jsx)(`p`,{className:`text-sm`,children:`This class no longer exists.`})]})}function A({detail:e}){let{accepted:t}=e;return(0,N.jsxs)(d,{label:`Controller`,children:[(0,N.jsxs)(f,{children:[(0,N.jsx)(u,{label:`Controller`,children:(0,N.jsx)(`span`,{className:`font-mono`,children:e.controller})}),(0,N.jsx)(u,{label:`State`,children:t?(0,N.jsx)(s,{type:`Accepted`,condition:{type:`Accepted`,...t}}):(0,N.jsx)(`span`,{className:`text-warn`,children:e.state.text})}),t?.message&&(0,N.jsx)(u,{label:`Message`,children:t.message})]}),!t&&(0,N.jsx)(`p`,{className:`text-sm text-muted`,children:`No controller serves the class, so its servers show no Ready condition and do not start.`}),t?.updating&&(0,N.jsx)(`p`,{className:`text-sm text-muted`,children:`The controller did not check the last change of the class yet.`}),e.deleting&&(0,N.jsx)(`p`,{className:`text-sm text-warn`,children:`The class is being deleted. It stays while a server uses it.`})]})}function j({detail:e}){return(0,N.jsx)(d,{label:`Size offers`,children:e.offers.length===0?(0,N.jsx)(`p`,{className:`text-sm text-muted`,children:`The class offers no sizes, so a new server can take any size.`}):(0,N.jsx)(r,{label:`Size offers of the class`,toolbar:!1,columns:[{key:`name`,label:`Name`},{key:`description`,label:`Description`},{key:`cpu`,label:`CPU (request / limit)`},{key:`memory`,label:`Memory (request / limit)`},{key:`instanceClass`,label:`Instance class`}],rows:e.offers.map(e=>({id:e.name,cells:{name:(0,N.jsx)(`span`,{className:`font-mono`,children:e.name}),description:e.description||`-`,cpu:e.cpu,memory:e.memory,instanceClass:e.instanceClass}}))})})}function M({detail:e,unread:t}){return(0,N.jsx)(d,{label:`Servers`,children:t?(0,N.jsx)(a,{kinds:[`DatabaseServer`]}):e.servers.length===0?(0,N.jsx)(`p`,{className:`text-sm text-muted`,children:`No server uses the class.`}):(0,N.jsx)(r,{label:`Servers of the class`,toolbar:!1,columns:[{key:`namespace`,label:`Namespace`},{key:`name`,label:`Name`},{key:`ready`,label:`Ready`},{key:`version`,label:`Version`}],rows:e.servers.map(e=>({id:`${e.namespace}/${e.name}`,cells:{namespace:e.namespace,name:(0,N.jsx)(`span`,{className:`font-mono`,children:e.name}),ready:(0,N.jsx)(s,{type:`Ready`,condition:e.ready}),version:e.version??`Not reported yet`}}))})})}var N;function P(){return(P=e((()=>{N=t(),m(),n(),i(),o(),c(),O(),g(),k.__docgenInfo={description:`ClassDetailPage is the read-only page of the database class called name.
read is the read of a settings object of a kind that the fleet manager
does not edit, made when the page opened. errors holds the error of each
failed watch, and stale the kind of each list whose watch is not fresh
(freshKey). Once a read of DatabaseServerClass has no class of the name,
the page says that it no longer exists.`,methods:[],displayName:`ClassDetailPage`,props:{name:{required:!0,tsType:{name:`string`},description:``},sources:{required:!0,tsType:{name:`signature`,type:`object`,raw:`{
  classes: DatabaseServerClass[];
  servers: DatabaseServer[];
  settings: CloudNativePGSettings[];
}`,signature:{properties:[{key:`classes`,value:{name:`Array`,elements:[{name:`DatabaseServerClass`}],raw:`DatabaseServerClass[]`,required:!0}},{key:`servers`,value:{name:`Array`,elements:[{name:`DatabaseServer`}],raw:`DatabaseServer[]`,required:!0}},{key:`settings`,value:{name:`Array`,elements:[{name:`CloudNativePGSettings`}],raw:`CloudNativePGSettings[]`,required:!0}}]}},description:``},read:{required:!1,tsType:{name:`SettingsRead`},description:``},errors:{required:!0,tsType:{name:`Array`,elements:[{name:`ReadError`}],raw:`ReadError[]`},description:``},stale:{required:!1,tsType:{name:`unknown`},description:``,defaultValue:{value:`[]`,computed:!1}}}}})))()}var F,I,L,R,z,B,V,H,U,W,G;function K(){return(K=e((()=>{P(),y(),{expect:F,userEvent:I,within:L}=__STORYBOOK_MODULE_TEST__,R={title:`setup/database-classes/ClassDetail`,component:k,args:{name:`cloudnative-pg`,sources:v(),errors:[]}},z={name:`Accepted class with its settings, size offers, and servers`},B={name:`Class that its controller refused`,args:{name:`cloudnative-pg-large`}},V={name:`Class that no controller serves, settings kind not installed`,args:{name:`managed-postgres`,read:{ref:b,state:`not-installed`}}},H={name:`Settings of another kind, read as YAML`,args:{name:`managed-postgres`,read:_},play:async({canvasElement:e})=>{let t=L(e);await I.click(t.getByRole(`button`,{name:`Show YAML`})),await F(t.getByRole(`region`,{name:`ManagedPostgresSettings YAML`})).toHaveTextContent(`region: eu-west-1`)}},U={name:`Settings of another kind that the fleet manager may not read`,args:{name:`managed-postgres`,read:{ref:b,state:`forbidden`}}},W={name:`Class that no longer exists`,args:{name:`removed`}},G=[`Accepted`,`Refused`,`WithoutController`,`OtherKindRead`,`OtherKindForbidden`,`Gone`],z.parameters={...z.parameters,docs:{...z.parameters?.docs,source:{originalSource:`{
  name: "Accepted class with its settings, size offers, and servers"
}`,...z.parameters?.docs?.source}}},B.parameters={...B.parameters,docs:{...B.parameters?.docs,source:{originalSource:`{
  name: "Class that its controller refused",
  args: {
    name: "cloudnative-pg-large"
  }
}`,...B.parameters?.docs?.source}}},V.parameters={...V.parameters,docs:{...V.parameters?.docs,source:{originalSource:`{
  name: "Class that no controller serves, settings kind not installed",
  args: {
    name: "managed-postgres",
    read: {
      ref: MANAGED_REF,
      state: "not-installed"
    }
  }
}`,...V.parameters?.docs?.source}}},H.parameters={...H.parameters,docs:{...H.parameters?.docs,source:{originalSource:`{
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
}`,...H.parameters?.docs?.source}}},U.parameters={...U.parameters,docs:{...U.parameters?.docs,source:{originalSource:`{
  name: "Settings of another kind that the fleet manager may not read",
  args: {
    name: "managed-postgres",
    read: {
      ref: MANAGED_REF,
      state: "forbidden"
    }
  }
}`,...U.parameters?.docs?.source}}},W.parameters={...W.parameters,docs:{...W.parameters?.docs,source:{originalSource:`{
  name: "Class that no longer exists",
  args: {
    name: "removed"
  }
}`,...W.parameters?.docs?.source}}}})))()}K();export{z as Accepted,W as Gone,U as OtherKindForbidden,H as OtherKindRead,B as Refused,V as WithoutController,G as __namedExportsOrder,R as default};