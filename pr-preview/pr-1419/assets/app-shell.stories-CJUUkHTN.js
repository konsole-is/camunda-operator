import{n}from"./rolldown-runtime-BFuRBzZv.js";import{n as e,t}from"./runtime-C8xLgfVL.js";import{t as p}from"./jsx-runtime-CGaD2xCj.js";import{n as d,r,t as g}from"./people-ChKcY1s7.js";import{n as s,t as c}from"./person-context-Dio-dYT9.js";import{n as l,r as u}from"./session-ended-banner-Cc-dWKkM.js";import{i,n as f}from"./resources-editor-DTUPkTpy.js";import{a,i as m,n as h,o,r as _}from"./fixtures-CZomCqiA.js";import{n as v,t as y}from"./change-bar-CNycUXgW.js";import{n as b,t as x}from"./app-shell-DERIH8O_.js";import{n as S,t as C}from"./git-waiting-line-DsKlgQ9x.js";import{n as w,t as T}from"./git-banner-oQSmtdyR.js";import{n as E,t as D}from"./setup-breadcrumb-BVk3SHYD.js";import{n as O,t as k}from"./setup-nav-sibxFuit.js";var A,j,M,N,P,F,I,L,R,z,B,V,H;function U(){return(U=n((()=>{t(),A=p(),s(),u(),r(),b(),v(),m(),w(),S(),i(),E(),O(),e(),{fn:j}=__STORYBOOK_MODULE_TEST__,M=`/setup/releases/camunda-8-9-long-term-support-with-extended-security-patches-eu-north-1`,N={title:`fleet/AppShell`,component:x,args:{pathname:`/fleet`,children:_(`Fleet`)}},P=n=>[e=>(0,A.jsx)(c,{person:n,children:(0,A.jsx)(e,{})})],F={name:`Fleet page`},I={name:`Fleet page as admin`,decorators:P(g)},L={name:`Fleet page as cluster manager`,decorators:P(d)},R={name:`Session ended during an edit`,decorators:P(d),args:{banner:(0,A.jsx)(l,{}),children:(0,A.jsxs)(`div`,{className:`flex flex-col gap-6`,children:[_(`orders`),(0,A.jsx)(f,{label:`Zeebe resources`,onChange:j(),defaultValue:{requests:{cpu:`1`,memory:`4Gi`},limits:{cpu:`2`,memory:`4Gi`}}}),(0,A.jsx)(y,{count:2,blocked:`Sign in before you review.`})]})}},z={name:`Setup detail page`,args:{pathname:`/setup/presets/gold`,sideNav:(0,A.jsx)(k,{pathname:`/setup/presets/gold`}),children:(0,A.jsxs)(A.Fragment,{children:[(0,A.jsx)(D,{pathname:`/setup/presets/gold`}),_(`gold`)]})}},B={name:`Setup detail with a long name`,args:{pathname:`/setup/releases/x`,sideNav:(0,A.jsx)(k,{pathname:`/setup/releases/x`}),children:(0,A.jsxs)(A.Fragment,{children:[(0,A.jsx)(D,{pathname:M}),_(`Release`)]})}},V={name:`With Git waiting banner`,args:{banner:(0,A.jsxs)(T,{count:2,children:[(0,A.jsx)(C,{pushed:h,now:o}),(0,A.jsx)(C,{pushed:a,now:o})]})}},H=[`FleetPage`,`FleetPageAsAdmin`,`FleetPageAsClusterManager`,`SessionEndedDuringAnEdit`,`SetupDetailPage`,`SetupDetailWithALongName`,`WithGitWaitingBanner`],F.parameters={...F.parameters,docs:{...F.parameters?.docs,source:{originalSource:`{ name: "Fleet page" }`,...F.parameters?.docs?.source}}},I.parameters={...I.parameters,docs:{...I.parameters?.docs,source:{originalSource:`{
  name: "Fleet page as admin",
  decorators: signedIn(ada),
}`,...I.parameters?.docs?.source}}},L.parameters={...L.parameters,docs:{...L.parameters?.docs,source:{originalSource:`{
  name: "Fleet page as cluster manager",
  decorators: signedIn(carl),
}`,...L.parameters?.docs?.source}}},R.parameters={...R.parameters,docs:{...R.parameters?.docs,source:{originalSource:`{
  name: "Session ended during an edit",
  decorators: signedIn(carl),
  args: {
    banner: <SessionEndedBannerView />,
    children: (
      <div className="flex flex-col gap-6">
        {heading("orders")}
        <ResourcesEditor
          label="Zeebe resources"
          onChange={fn()}
          defaultValue={{
            requests: { cpu: "1", memory: "4Gi" },
            limits: { cpu: "2", memory: "4Gi" },
          }}
        />
        <ChangeBar count={2} blocked="Sign in before you review." />
      </div>
    ),
  },
}`,...R.parameters?.docs?.source}}},z.parameters={...z.parameters,docs:{...z.parameters?.docs,source:{originalSource:`{
  name: "Setup detail page",
  args: {
    pathname: "/setup/presets/gold",
    sideNav: <SetupNav pathname="/setup/presets/gold" />,
    children: (
      <>
        <SetupBreadcrumb pathname="/setup/presets/gold" />
        {heading("gold")}
      </>
    ),
  },
}`,...z.parameters?.docs?.source}}},B.parameters={...B.parameters,docs:{...B.parameters?.docs,source:{originalSource:`{
  name: "Setup detail with a long name",
  args: {
    pathname: "/setup/releases/x",
    sideNav: <SetupNav pathname="/setup/releases/x" />,
    children: (
      <>
        <SetupBreadcrumb pathname={longRelease} />
        {heading("Release")}
      </>
    ),
  },
}`,...B.parameters?.docs?.source}}},V.parameters={...V.parameters,docs:{...V.parameters?.docs,source:{originalSource:`{
  name: "With Git waiting banner",
  args: {
    banner: (
      <GitBannerView count={2}>
        <GitWaitingLine pushed={claimPush} now={now} />
        <GitWaitingLine pushed={namespacePush} now={now} />
      </GitBannerView>
    ),
  },
}`,...V.parameters?.docs?.source}}}})))()}U();export{F as FleetPage,I as FleetPageAsAdmin,L as FleetPageAsClusterManager,R as SessionEndedDuringAnEdit,z as SetupDetailPage,B as SetupDetailWithALongName,V as WithGitWaitingBanner,H as __namedExportsOrder,N as default};