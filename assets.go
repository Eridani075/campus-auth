package main

const pageIndex = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Campus-Auth 仪表盘</title>
<style>` + cssContent + `</style>
</head>
<body>
<div id="app">
  <header>
    <h1>Campus-Auth</h1>
    <span class="subtitle">校园网认证状态</span>
  </header>
  <main>
    <div class="status-card">
      <div class="status-indicator" id="statusLed"></div>
      <div class="status-text">
        <span id="stateLabel">初始化中...</span>
        <span class="state-sub" id="stateDetail">系统正在自检网络连接</span>
      </div>
    </div>
    <div class="actions">
      <button id="btnLogin" class="btn btn-primary" onclick="manualLogin()">
        <svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"><path d="M15 3h4a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2h-4"></path><polyline points="10 17 15 12 10 7"></polyline><line x1="15" y1="12" x2="3" y2="12"></line></svg>
        <span id="btnLoginText">手动认证</span>
      </button>
      <button id="btnSettings" class="btn btn-secondary" onclick="location.href='/settings'">
        <svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"></circle><path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-4 0v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1 0-4h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 4 0v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 0 4h-.09a1.65 1.65 0 0 0-1.51 1z"></path></svg>
        设置
      </button>
      <button id="btnLogs" class="btn btn-secondary" onclick="location.href='/logs'">
        <svg class="icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"></path><polyline points="14 2 14 8 20 8"></polyline><line x1="16" y1="13" x2="8" y2="13"></line><line x1="16" y1="17" x2="8" y2="17"></line><polyline points="10 9 9 9 8 9"></polyline></svg>
        日志
      </button>
    </div>
    <div class="info-grid">
      <div class="info-item">
        <span class="info-label">物理网口 / 接口</span>
        <span class="info-value" id="infoIface">-</span>
      </div>
      <div class="info-item">
        <span class="info-label">后台服务端口</span>
        <span class="info-value" id="infoPort">-</span>
      </div>
      <div class="info-item">
        <span class="info-label">路由器 WAN IP</span>
        <span class="info-value" id="infoWanIP">-</span>
      </div>
      <div class="info-item">
        <span class="info-label">本次守护在线时长</span>
        <span class="info-value" id="infoUptime">-</span>
      </div>
      <div class="info-item">
        <span class="info-label">最后一次保活检测</span>
        <span class="info-value" id="infoLastCheck">-</span>
      </div>
    </div>
    <div class="auth-error" id="authError" style="display:none"></div>
  </main>
</div>
<script>
const stateMap={
  "init":{label:"初始化中",color:"#ef4444",desc:"系统正在进行首次自检与网络握手"},
  "probing":{label:"正在探测连接",color:"#f59e0b",desc:"正在测试互联网出口连通性"},
  "auth_required":{label:"需要认证",color:"#ef4444",desc:"未通过校园网认证，准备自动发起登录"},
  "authenticating":{label:"正在认证登录",color:"#f59e0b",desc:"正在向校园网认证网关投递凭证"},
  "connected":{label:"已连接互联网",color:"#10b981",desc:"校园网认证成功，网络运行状况良好"},
  "error":{label:"运行错误",color:"#ef4444",desc:"状态机发生不可恢复的错误，准备重启"}
};
async function fetchStatus(){
  try{
    const r=await fetch("/api/status");
    const s=await r.json();
    updateUI(s);
  }catch(e){
    document.getElementById("stateLabel").textContent="后台服务不可用";
    document.getElementById("stateDetail").textContent="无法与 campus-auth 守护进程通信";
    document.getElementById("statusLed").style.setProperty("--led-glow", "#ef4444");
    document.getElementById("statusLed").style.background="#ef4444";
  }
}
function updateUI(s){
  const st=stateMap[s.state]||{label:s.state,color:"#9ca3af",desc:"未知运行状态"};
  const led = document.getElementById("statusLed");
  led.style.setProperty("--led-glow", st.color);
  led.style.background=st.color;
  
  document.getElementById("stateLabel").textContent=st.label;
  document.getElementById("stateDetail").textContent=s.last_auth_error ? "发生认证异常" : st.desc;
  document.getElementById("infoIface").textContent=s.interface;
  document.getElementById("infoPort").textContent=s.port;
  document.getElementById("infoWanIP").textContent=s.wan_ip||"未获取到IP";
  
  if(s.uptime){
    const h=Math.floor(s.uptime/3600);
    const m=Math.floor((s.uptime%3600)/60);
    document.getElementById("infoUptime").textContent=h+" 小时 "+m+" 分钟";
  }
  if(s.last_check) {
    document.getElementById("infoLastCheck").textContent=s.last_check;
  }
  
  const errEl=document.getElementById("authError");
  if(s.last_auth_error){
    errEl.textContent="认证错误详情: "+s.last_auth_error;
    errEl.style.display="block";
  }else {
    errEl.style.display="none";
  }
  
  const btn=document.getElementById("btnLogin");
  const btnText=document.getElementById("btnLoginText");
  const isAuth = s.state==="authenticating";
  btn.disabled=isAuth;
  if(btnText) btnText.textContent = isAuth ? "认证中..." : "手动认证";
}
async function manualLogin(){
  document.getElementById("stateLabel").textContent="正在提交认证...";
  document.getElementById("authError").style.display="none";
  const btn=document.getElementById("btnLogin");
  const btnText=document.getElementById("btnLoginText");
  btn.disabled=true;
  if(btnText) btnText.textContent="正在请求...";
  await fetch("/api/login",{method:"POST"});
  setTimeout(fetchStatus,2000);
}
fetchStatus();
setInterval(fetchStatus,4000);
</script>
</body>
</html>`

const pageSettings = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>设置 - Campus-Auth</title>
<style>` + cssContent + `</style>
</head>
<body>
<div id="app">
  <header>
    <h1>Campus-Auth</h1>
    <span class="subtitle">服务配置中心</span>
  </header>
  <main>
    <form id="settingsForm" onsubmit="saveSettings(event)">
      <div class="form-group">
        <label for="port">后台管理端口</label>
        <input type="number" id="port" name="port" min="1024" max="65535" required>
      </div>
      <div class="form-group">
        <label for="interface">认证网络接口 (WAN)</label>
        <select id="interface" name="interface"></select>
      </div>
      <div class="form-group">
        <label for="portal_url">Dr.COM Portal URL 地址</label>
        <input type="url" id="portal_url" name="portal_url" placeholder="http://rz.cqc.edu.cn:801" required>
        <small>输入校园网登录重定向到的后台服务器地址与端口（以 http 开头）</small>
      </div>
      <div class="form-group">
        <label for="dns">内网解析 DNS 服务器 (可选)</label>
        <input type="text" id="dns" name="dns" placeholder="留空则使用默认网关DNS">
        <small>在未完成认证前，如果需要解析校园网内网域名，请在此填入内网 DNS (例如 172.16.8.35)</small>
      </div>
      <div class="form-group">
        <label for="user_account">学号 / 账号</label>
        <input type="text" id="user_account" name="user_account" placeholder="请输入您的学号" required>
        <small>校园网认证绑定的上网账号（学号）</small>
      </div>
      <div class="form-group">
        <label for="user_password">认证密码</label>
        <input type="password" id="user_password" name="user_password" placeholder="请输入上网登录密码" required>
      </div>
      <div class="form-group">
        <label for="user_mac">绑定 MAC 地址 (可选)</label>
        <input type="text" id="user_mac" name="user_mac" placeholder="000000000000">
        <small>如果学校网关校验物理 MAC 地址则填写，默认填 12 个零即可</small>
      </div>
      <div class="form-group">
        <label for="check_url">连通性探测地址</label>
        <select id="check_preset" onchange="applyPreset()">
          <option value="">自定义检测 URL</option>
          <option value="http://connect.rom.miui.com/generate_204">小米网关 (生成 204)</option>
          <option value="http://www.gstatic.com/generate_204">Google 网关 (生成 204)</option>
          <option value="http://detectportal.firefox.com/success.txt">火狐网关 (Firefox success.txt)</option>
        </select>
        <input type="url" id="check_url" name="check_url" style="margin-top:8px" placeholder="http://...">
      </div>
      <div class="form-group">
        <label for="keepalive_interval">在线保活心跳检测间隔 (秒, 最小 30)</label>
        <input type="number" id="keepalive_interval" name="keepalive_interval" min="30" value="300">
      </div>
      <div class="form-group">
        <label for="user_agent">客户端伪装 User-Agent</label>
        <input type="text" id="user_agent" name="user_agent">
      </div>
      <button type="submit" class="btn-save">保存更改并重载</button>
      <p id="saveMsg"></p>
    </form>
    <p style="text-align:center;margin-top:20px">
      <a href="/" style="color:#06b6d4;font-size:13px;text-decoration:none;font-weight:600;display:inline-flex;align-items:center;">
        <svg class="icon" style="margin-right:4px;" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><line x1="19" y1="12" x2="5" y2="12"></line><polyline points="12 19 5 12 12 5"></polyline></svg>
        返回仪表盘
      </a>
    </p>
  </main>
</div>
<script>
async function loadConfig(){
  try{
    const r=await fetch("/api/config");
    const cfg=await r.json();
    document.getElementById("port").value=cfg.port||8888;
    document.getElementById("portal_url").value=cfg.portal_url||"";
    document.getElementById("dns").value=cfg.dns||"";
    document.getElementById("user_account").value=cfg.user_account||"";
    document.getElementById("user_password").value=cfg.user_password||"";
    document.getElementById("user_mac").value=cfg.user_mac||"000000000000";
    document.getElementById("check_url").value=cfg.check_url||"";
    document.getElementById("keepalive_interval").value=cfg.keepalive_interval||300;
    document.getElementById("user_agent").value=cfg.user_agent||"";
    document.getElementById("interface").value=cfg.interface||"wan";
  }catch(e){
    console.error("load config failed",e);
  }
}
async function loadInterfaces(){
  try{
    const r=await fetch("/api/interfaces");
    const list=await r.json();
    const sel=document.getElementById("interface");
    sel.innerHTML="";
    list.forEach(function(name){
      const opt=document.createElement("option");
      opt.value=name;
      opt.textContent=name;
      sel.appendChild(opt);
    });
  }catch(e){
    console.error("load interfaces failed",e);
  }
}
function applyPreset(){
  const sel=document.getElementById("check_preset");
  if(sel.value) document.getElementById("check_url").value=sel.value;
}
async function saveSettings(e){
  e.preventDefault();
  const form=e.target;
  const data={
    port:parseInt(form.port.value)||8888,
    interface:form.interface.value,
    portal_url:form.portal_url.value,
    dns:form.dns.value,
    user_account:form.user_account.value,
    user_password:form.user_password.value,
    user_mac:form.user_mac.value,
    check_url:form.check_url.value,
    keepalive_interval:parseInt(form.keepalive_interval.value)||300,
    user_agent:form.user_agent.value
  };
  try{
    const r=await fetch("/api/config",{
      method:"POST",
      headers:{"Content-Type":"application/json"},
      body:JSON.stringify(data)
    });
    const msg=document.getElementById("saveMsg");
    if(r.ok){
      msg.style.color="#10b981";
      msg.textContent="✓ 更改配置已成功保存并下发服务";
      loadConfig();
    }else{
      msg.style.color="#ef4444";
      msg.textContent="✗ 保存失败，请检查填写内容";
    }
    setTimeout(function(){msg.textContent=""},3500);
  }catch(e){
    document.getElementById("saveMsg").textContent="网络异常，保存超时";
  }
}
loadInterfaces().then(loadConfig);
</script>
</body>
</html>`

const pageLogs = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>运行日志 - Campus-Auth</title>
<style>` + cssContent + `</style>
</head>
<body>
<div id="app">
  <header>
    <h1>Campus-Auth</h1>
    <span class="subtitle">程序运行日志</span>
  </header>
  <main>
    <div id="logContainer" class="log-container"></div>
    <p style="text-align:center;margin-top:20px">
      <a href="/" style="color:#06b6d4;font-size:13px;text-decoration:none;font-weight:600;display:inline-flex;align-items:center;">
        <svg class="icon" style="margin-right:4px;" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5"><line x1="19" y1="12" x2="5" y2="12"></line><polyline points="12 19 5 12 12 5"></polyline></svg>
        返回仪表盘
      </a>
    </p>
  </main>
</div>
<script>
async function fetchLogs(){
  try{
    const r=await fetch("/api/logs");
    const logs=await r.json();
    const el=document.getElementById("logContainer");
    el.innerHTML="";
    logs.forEach(function(l){
      const div=document.createElement("div");
      div.className="log-line";
      div.innerHTML='<span class="time">'+l.time.substring(11,19)+'</span><span class="'+l.level+'">['+l.level.toUpperCase()+'] '+l.message+'</span>';
      el.appendChild(div);
    });
    el.scrollTop=el.scrollHeight;
  }catch(e){}
}
fetchLogs();
setInterval(fetchLogs,4000);
</script>
</body>
</html>`

const cssContent = `
:root {
  --bg-color: #080810;
  --panel-bg: rgba(20, 20, 38, 0.7);
  --panel-border: rgba(255, 255, 255, 0.08);
  --text-primary: #f3f4f6;
  --text-secondary: #9ca3af;
  --text-muted: #5e6473;
  --accent-gradient: linear-gradient(135deg, #6366f1 0%, #06b6d4 100%);
  --btn-hover: linear-gradient(135deg, #4f46e5 0%, #0891b2 100%);
  --led-glow: #9ca3af;
}
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}
body {
  font-family: -apple-system, BlinkMacSystemFont, "SF Pro Text", "SF Pro Icons", "Helvetica Neue", Helvetica, Arial, sans-serif;
  background: var(--bg-color);
  background-image: radial-gradient(circle at 50% 0%, #17153a 0%, #080810 65%);
  color: var(--text-primary);
  line-height: 1.5;
  max-width: 620px;
  margin: 0 auto;
  padding: 32px 16px;
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  justify-content: center;
}
#app {
  background: var(--panel-bg);
  backdrop-filter: blur(20px);
  -webkit-backdrop-filter: blur(20px);
  border: 1px solid var(--panel-border);
  border-radius: 24px;
  padding: 32px 28px;
  box-shadow: 0 25px 50px -12px rgba(0, 0, 0, 0.5), inset 0 1px 0 rgba(255, 255, 255, 0.05);
}
header {
  text-align: center;
  padding-bottom: 20px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.06);
  margin-bottom: 24px;
}
header h1 {
  font-size: 26px;
  font-weight: 850;
  letter-spacing: -0.8px;
  background: var(--accent-gradient);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  margin-bottom: 4px;
}
.subtitle {
  font-size: 11px;
  color: var(--text-secondary);
  text-transform: uppercase;
  letter-spacing: 2px;
  font-weight: 700;
}
.status-card {
  display: flex;
  align-items: center;
  gap: 18px;
  background: rgba(0, 0, 0, 0.2);
  border: 1px solid rgba(255, 255, 255, 0.04);
  border-radius: 16px;
  padding: 20px;
  margin-bottom: 20px;
  box-shadow: inset 0 2px 4px rgba(0, 0, 0, 0.3);
}
.status-indicator {
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background: var(--led-glow);
  flex-shrink: 0;
  box-shadow: 0 0 16px var(--led-glow);
  transition: all 0.5s ease;
  animation: led-pulse 2s infinite ease-in-out;
}
@keyframes led-pulse {
  0% { transform: scale(1); opacity: 0.85; }
  50% { transform: scale(1.08); opacity: 1; box-shadow: 0 0 20px var(--led-glow); }
  100% { transform: scale(1); opacity: 0.85; }
}
.status-text {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
#stateLabel {
  font-size: 18px;
  font-weight: 750;
  letter-spacing: -0.2px;
}
.state-sub {
  font-size: 12px;
  color: var(--text-secondary);
}
.actions {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  margin-bottom: 20px;
}
.btn {
  padding: 12px 18px;
  border: none;
  border-radius: 12px;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
}
.btn-primary {
  background: var(--accent-gradient);
  color: #fff;
  grid-column: 1/-1;
  box-shadow: 0 4px 18px rgba(99, 102, 241, 0.3);
}
.btn-primary:hover:not(:disabled) {
  background: var(--btn-hover);
  transform: translateY(-1.5px);
  box-shadow: 0 6px 20px rgba(99, 102, 241, 0.4);
}
.btn-secondary {
  background: rgba(255, 255, 255, 0.04);
  color: var(--text-primary);
  border: 1px solid rgba(255, 255, 255, 0.06);
}
.btn-secondary:hover {
  background: rgba(255, 255, 255, 0.08);
  border-color: rgba(255, 255, 255, 0.12);
  transform: translateY(-1px);
}
.btn:disabled {
  opacity: 0.4;
  cursor: not-allowed;
  transform: none !important;
  box-shadow: none !important;
}
.info-grid {
  background: rgba(255, 255, 255, 0.01);
  border: 1px solid rgba(255, 255, 255, 0.03);
  border-radius: 16px;
  padding: 18px;
  display: grid;
  gap: 12px;
}
.info-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding-bottom: 10px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.04);
}
.info-item:last-child {
  border-bottom: none;
  padding-bottom: 0;
}
.info-label {
  font-size: 13px;
  color: var(--text-secondary);
}
.info-value {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary);
}
.form-group {
  margin-bottom: 18px;
}
.form-group label {
  display: block;
  font-size: 13px;
  font-weight: 600;
  color: var(--text-secondary);
  margin-bottom: 6px;
}
.form-group input, .form-group select {
  width: 100%;
  padding: 10px 14px;
  background: rgba(0, 0, 0, 0.25);
  border: 1px solid rgba(255, 255, 255, 0.08);
  border-radius: 10px;
  color: var(--text-primary);
  font-size: 13px;
  transition: all 0.2s;
}
.form-group input:focus, .form-group select:focus {
  outline: none;
  border-color: #06b6d4;
  box-shadow: 0 0 0 3px rgba(6, 182, 212, 0.15);
  background: rgba(0, 0, 0, 0.35);
}
.form-group input[type="password"] {
  font-family: monospace;
  letter-spacing: 2px;
}
.form-group small {
  display: block;
  margin-top: 4px;
  color: var(--text-muted);
  font-size: 11px;
}
.btn-save {
  width: 100%;
  padding: 12px;
  background: linear-gradient(135deg, #10b981 0%, #059669 100%);
  color: #fff;
  border: none;
  border-radius: 10px;
  font-size: 14px;
  font-weight: 600;
  cursor: pointer;
  box-shadow: 0 4px 14px rgba(16, 185, 129, 0.25);
  transition: all 0.2s;
}
.btn-save:hover {
  background: linear-gradient(135deg, #059669 0%, #047857 100%);
  transform: translateY(-1.5px);
  box-shadow: 0 6px 18px rgba(16, 185, 129, 0.35);
}
#saveMsg {
  text-align: center;
  margin-top: 10px;
  font-size: 13px;
  font-weight: 600;
}
.log-container {
  background: #030308;
  color: #10b981;
  font-family: Consolas, Monaco, "Andale Mono", monospace;
  font-size: 11px;
  padding: 14px;
  border-radius: 10px;
  height: 55vh;
  overflow-y: auto;
  white-space: pre-wrap;
  margin-bottom: 16px;
  border: 1px solid rgba(255, 255, 255, 0.04);
  box-shadow: inset 0 3px 8px rgba(0, 0, 0, 0.8);
}
.log-line {
  padding: 3px 0;
  border-bottom: 1px solid rgba(255, 255, 255, 0.01);
}
.log-line .time {
  color: var(--text-muted);
  margin-right: 8px;
}
.log-line .info { color: #10b981; }
.log-line .warn { color: #f59e0b; }
.log-line .error { color: #ef4444; }
.auth-error {
  background: rgba(239, 68, 68, 0.08);
  border: 1px solid rgba(239, 68, 68, 0.15);
  color: #f87171;
  padding: 12px;
  margin-top: 14px;
  border-radius: 10px;
  font-size: 12px;
  text-align: center;
  font-weight: 600;
}
.icon {
  width: 14px;
  height: 14px;
  stroke: currentColor;
  stroke-width: 2px;
  fill: none;
  stroke-linecap: round;
  stroke-linejoin: round;
  vertical-align: middle;
}
`
