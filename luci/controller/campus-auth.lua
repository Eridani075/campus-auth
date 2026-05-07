module("luci.controller.campus-auth", package.seeall)

function index()
	local page = entry({"admin", "services", "campus-auth"}, call("action_redirect"), _("Campus-Auth 校园网认证"), 60)
	page.dependent = false
	page.acl = "luci-app-campus-auth"
end

function action_redirect()
	local port = tonumber(luci.sys.exec("uci get campus-auth.general.port 2>/dev/null") or "8888")
	if not port or port < 1 then port = 8888 end

	local host = luci.http.getenv("HTTP_HOST")
	if host then
		host = host:match("([^:]+)")
	end
	if not host then
		host = luci.sys.hostname() or "192.168.1.1"
	end

	luci.http.redirect("http://" .. host .. ":" .. port .. "/")
end
