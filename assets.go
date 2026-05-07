package main

const pageIndex = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Campus-Auth</title>
<style>` + cssContent + `</style>
</head>
<body>
<div id="app">
  <header>
    <h1>Campus-Auth</h1>
    <span class="subtitle">校园网认证</span>
  </header>
  <main>
    <div class="status-card">
      <div class="status-indicator" id="statusLed"></div>
      <div class="status-text">
        <span id="stateLabel">初始化中...</span>
        <span class="state-sub" id="stateDetail"></span>
      </div>
    </div>
    <div class="actions">
      <button id="btnLogin" class="btn btn-primary" onclick="manualLogin()">手动认证</button>
      <button id="btnSettings" class="btn btn-secondary" onclick="location.href='/settings'">设置</button>
      <button id="btnLogs" class="btn btn-secondary" onclick="location.href='/logs'">日志</button>
    </div>
    <div class="info-grid">
      <div class="info-item">
        <span class="info-label">接口</span>
        <span class="info-value" id="infoIface">-</span>
      </div>
      <div class="info-item">
        <span class="info-label">端口</span>
        <span class="info-value" id="infoPort">-</span>
      </div>
      <div class="info-item">
        <span class="info-label">WAN IP</span>
        <span class="info-value" id="infoWanIP">-</span>
      </div>
      <div class="info-item">
        <span class="info-label">在线时长</span>
        <span class="info-value" id="infoUptime">-</span>
      </div>
      <div class="info-item">
        <span class="info-label">最后检测</span>
        <span class="info-value" id="infoLastCheck">-</span>
      </div>
    </div>
    <div class="auth-error" id="authError" style="display:none"></div>
  </main>
</div>
<script>
const stateMap={"init":{label:"初始化中",color:"#f0ad4e"},"probing":{label:"探测中",color:"#f0ad4e"},"auth_required":{label:"需要认证",color:"#d9534f"},"authenticating":{label:"认证中",color:"#f0ad4e"},"connected":{label:"已连接",color:"#5cb85c"},"error":{label:"错误",color:"#d9534f"}};
async function fetchStatus(){try{const r=await fetch("/api/status");const s=await r.json();updateUI(s)}catch(e){document.getElementById("stateLabel").textContent="无法连接"}}
function updateUI(s){const st=stateMap[s.state]||{label:s.state,color:"#999"};document.getElementById("statusLed").style.background=st.color;document.getElementById("stateLabel").textContent=st.label;document.getElementById("infoIface").textContent=s.interface;document.getElementById("infoPort").textContent=s.port;document.getElementById("infoWanIP").textContent=s.wan_ip||"-";if(s.uptime){const h=Math.floor(s.uptime/3600);const m=Math.floor((s.uptime%3600)/60);document.getElementById("infoUptime").textContent=h+"h "+m+"m"}if(s.last_check)document.getElementById("infoLastCheck").textContent=s.last_check;const errEl=document.getElementById("authError");if(s.last_auth_error){errEl.textContent="认证错误: "+s.last_auth_error;errEl.style.display="block"}else errEl.style.display="none";const btn=document.getElementById("btnLogin");btn.disabled=s.state==="authenticating";btn.textContent=s.state==="authenticating"?"认证中...":"手动认证"}
async function manualLogin(){document.getElementById("stateLabel").textContent="认证中...";document.getElementById("authError").style.display="none";const btn=document.getElementById("btnLogin");btn.disabled=true;btn.textContent="认证中...";await fetch("/api/login",{method:"POST"});setTimeout(fetchStatus,2000)}
fetchStatus();setInterval(fetchStatus,5000);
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
    <span class="subtitle">设置</span>
  </header>
  <main>
    <form id="settingsForm" onsubmit="saveSettings(event)">
      <div class="form-group">
        <label for="port">监听端口</label>
        <input type="number" id="port" name="port" min="1024" max="65535" required>
      </div>
      <div class="form-group">
        <label for="interface">认证接口</label>
        <select id="interface" name="interface"></select>
      </div>
      <div class="form-group">
        <label for="portal_url">Portal URL (校园网认证地址)</label>
        <input type="url" id="portal_url" name="portal_url" placeholder="http://rz.cqc.edu.cn:801" required>
        <small style="color:#888;font-size:11px">Dr.COM 认证服务器的地址和端口</small>
      </div>
      <div class="form-group">
        <label for="dns">DNS 服务器 (可选)</label>
        <input type="text" id="dns" name="dns" placeholder="留空使用系统DNS">
        <small style="color:#888;font-size:11px">校园网内网域名无法解析时填写，例如 172.16.8.35</small>
      </div>
      <div class="form-group">
        <label for="user_account">账号</label>
        <input type="text" id="user_account" name="user_account" placeholder="学号">
        <small style="color:#888;font-size:11px">Dr.COM 用户账号（学号）</small>
      </div>
      <div class="form-group">
        <label for="user_password">密码</label>
        <input type="password" id="user_password" name="user_password" placeholder="校园网密码">
      </div>
      <div class="form-group">
        <label for="user_mac">MAC 地址 (可选)</label>
        <input type="text" id="user_mac" name="user_mac" placeholder="000000000000">
        <small style="color:#888;font-size:11px">认证时上报的 MAC 地址，默认 000000000000</small>
      </div>
      <div class="form-group">
        <label for="check_url">连通性检测 URL</label>
        <select id="check_preset" onchange="applyPreset()">
          <option value="">自定义</option>
          <option value="http://connect.rom.miui.com/generate_204">小米 - generate_204</option>
          <option value="http://www.gstatic.com/generate_204">Google - generate_204</option>
          <option value="http://detectportal.firefox.com/success.txt">Firefox - detectportal</option>
        </select>
        <input type="url" id="check_url" name="check_url" style="margin-top:8px" placeholder="http://...">
      </div>
      <div class="form-group">
        <label for="keepalive_interval">保活间隔 (秒, 最小30)</label>
        <input type="number" id="keepalive_interval" name="keepalive_interval" min="30" value="300">
      </div>
      <div class="form-group">
        <label for="user_agent">User-Agent</label>
        <input type="text" id="user_agent" name="user_agent">
      </div>
      <button type="submit" class="btn-save">保存配置</button>
      <p id="saveMsg"></p>
    </form>
    <p style="text-align:center;margin-top:16px">
      <a href="/" style="color:#167ac6;font-size:13px">返回仪表盘</a>
    </p>
  </main>
</div>
<script>
async function loadConfig(){try{const r=await fetch("/api/config");const cfg=await r.json();document.getElementById("port").value=cfg.port||8888;document.getElementById("portal_url").value=cfg.portal_url||"";document.getElementById("dns").value=cfg.dns||"";document.getElementById("user_account").value=cfg.user_account||"";document.getElementById("user_password").value=cfg.user_password||"";document.getElementById("user_mac").value=cfg.user_mac||"000000000000";document.getElementById("check_url").value=cfg.check_url||"";document.getElementById("keepalive_interval").value=cfg.keepalive_interval||300;document.getElementById("user_agent").value=cfg.user_agent||"";document.getElementById("interface").value=cfg.interface||"wan"}catch(e){console.error("load config failed",e)}}
async function loadInterfaces(){try{const r=await fetch("/api/interfaces");const list=await r.json();const sel=document.getElementById("interface");sel.innerHTML="";list.forEach(function(name){const opt=document.createElement("option");opt.value=name;opt.textContent=name;sel.appendChild(opt)})}catch(e){console.error("load interfaces failed",e)}}
function applyPreset(){const sel=document.getElementById("check_preset");if(sel.value)document.getElementById("check_url").value=sel.value}
async function saveSettings(e){e.preventDefault();const form=e.target;const data={port:parseInt(form.port.value)||8888,interface:form.interface.value,portal_url:form.portal_url.value,dns:form.dns.value,user_account:form.user_account.value,user_password:form.user_password.value,user_mac:form.user_mac.value,check_url:form.check_url.value,keepalive_interval:parseInt(form.keepalive_interval.value)||300,user_agent:form.user_agent.value};try{const r=await fetch("/api/config",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(data)});const msg=document.getElementById("saveMsg");if(r.ok){msg.style.color="#5cb85c";msg.textContent="配置已保存";loadConfig()}else{msg.style.color="#d9534f";msg.textContent="保存失败"}setTimeout(function(){msg.textContent=""},3000)}catch(e){document.getElementById("saveMsg").textContent="网络错误"}}
loadInterfaces().then(loadConfig);
</script>
</body>
</html>`

const pageLogs = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>日志 - Campus-Auth</title>
<style>` + cssContent + `</style>
</head>
<body>
<div id="app">
  <header>
    <h1>Campus-Auth</h1>
    <span class="subtitle">日志</span>
  </header>
  <main>
    <div id="logContainer" class="log-container"></div>
    <p style="text-align:center;margin-top:16px">
      <a href="/" style="color:#167ac6;font-size:13px">返回仪表盘</a>
    </p>
  </main>
</div>
<script>
async function fetchLogs(){try{const r=await fetch("/api/logs");const logs=await r.json();const el=document.getElementById("logContainer");el.innerHTML="";logs.forEach(function(l){const div=document.createElement("div");div.className="log-line";div.innerHTML='<span class="time">'+l.time.substring(11,19)+'</span> <span class="'+l.level+'">'+l.message+'</span>';el.appendChild(div)});el.scrollTop=el.scrollHeight}catch(e){}
}fetchLogs();setInterval(fetchLogs,5000);
</script>
</body>
</html>`

const cssContent = `*{margin:0;padding:0;box-sizing:border-box}body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif;background:#f5f5f5;color:#333;line-height:1.6;max-width:600px;margin:0 auto;padding:16px}header{text-align:center;padding:24px 0 16px}header h1{font-size:24px;color:#222;margin-bottom:4px}.subtitle{font-size:14px;color:#888}.status-card{display:flex;align-items:center;gap:16px;background:#fff;border-radius:12px;padding:20px;box-shadow:0 1px 4px rgba(0,0,0,.08);margin-bottom:16px}.status-indicator{width:16px;height:16px;border-radius:50%;background:#999;flex-shrink:0}.status-text{display:flex;flex-direction:column}#stateLabel{font-size:18px;font-weight:600}.state-sub{font-size:13px;color:#999}.actions{display:grid;grid-template-columns:1fr 1fr;gap:8px;margin-bottom:16px}.btn{padding:12px;border:none;border-radius:8px;font-size:14px;cursor:pointer;text-align:center}.btn-primary{background:#167ac6;color:#fff;grid-column:1/-1}.btn-secondary{background:#e8e8e8;color:#333}.btn:hover{opacity:.85}.btn:disabled{opacity:.5;cursor:default}.info-grid{background:#fff;border-radius:12px;padding:16px;box-shadow:0 1px 4px rgba(0,0,0,.08)}.info-item{display:flex;justify-content:space-between;padding:8px 0;border-bottom:1px solid #f0f0f0}.info-item:last-child{border-bottom:none}.info-label{font-size:13px;color:#888}.info-value{font-size:14px;font-weight:500}.form-group{margin-bottom:16px}.form-group label{display:block;font-size:13px;color:#888;margin-bottom:4px}.form-group input,.form-group select{width:100%;padding:10px 12px;border:1px solid #ddd;border-radius:8px;font-size:14px}.form-group input:focus{outline:none;border-color:#167ac6}.form-group input[type="password"]{font-family:monospace;letter-spacing:2px}.btn-save{width:100%;padding:12px;background:#5cb85c;color:#fff;border:none;border-radius:8px;font-size:16px;cursor:pointer}.btn-save:hover{opacity:.85}#saveMsg{text-align:center;margin-top:8px;font-size:13px}.log-container{background:#1a1a2e;color:#0f0;font-family:"Courier New",monospace;font-size:12px;padding:12px;border-radius:8px;height:60vh;overflow-y:auto;white-space:pre-wrap;margin-bottom:12px}.log-line{padding:2px 0}.log-line .time{color:#888}.log-line .info{color:#0f0}.log-line .warn{color:#ff0}.log-line .error{color:#f00}.auth-error{background:#fff3f3;color:#d9534f;padding:12px;margin-top:12px;border-radius:8px;font-size:13px;text-align:center}`
