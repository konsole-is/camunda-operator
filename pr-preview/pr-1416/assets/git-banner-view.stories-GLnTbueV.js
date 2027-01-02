import{n}from"./rolldown-runtime-BFuRBzZv.js";import{t}from"./jsx-runtime-CGaD2xCj.js";import{i,n as a,o,r}from"./fixtures-BnA4wHn-.js";import{n as e,t as s}from"./app-shell-CAlxCR3y.js";import{n as c,t as l}from"./git-waiting-line-DsKlgQ9x.js";import{n as u,t as d}from"./git-banner-LaauMkQt.js";var f,p,m,h,g;function _(){return(_=n((()=>{f=t(),e(),i(),u(),c(),p={title:`fleet/GitBannerView`,component:d,args:{count:1,children:(0,f.jsx)(l,{pushed:a,now:o})}},m={name:`One change waiting`},h={name:`Nothing waiting`,args:{count:0,children:null},render:n=>(0,f.jsx)(s,{pathname:`/fleet`,banner:(0,f.jsx)(d,{...n}),children:r(`Fleet`)})},g=[`OneChangeWaiting`,`NothingWaiting`],m.parameters={...m.parameters,docs:{...m.parameters?.docs,source:{originalSource:`{ name: "One change waiting" }`,...m.parameters?.docs?.source}}},h.parameters={...h.parameters,docs:{...h.parameters?.docs,source:{originalSource:`{
  name: "Nothing waiting",
  args: { count: 0, children: null },
  render: (args) => (
    <AppShell pathname="/fleet" banner={<GitBannerView {...args} />}>
      {heading("Fleet")}
    </AppShell>
  ),
}`,...h.parameters?.docs?.source}}}})))()}_();export{h as NothingWaiting,m as OneChangeWaiting,g as __namedExportsOrder,p as default};