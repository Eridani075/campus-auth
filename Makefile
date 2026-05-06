include $(TOPDIR)/rules.mk

PKG_NAME:=campus-auth
PKG_VERSION:=1.0
PKG_RELEASE:=1

PKG_BUILD_DIR:=$(BUILD_DIR)/$(PKG_NAME)-$(PKG_VERSION)
PKG_BUILD_DEPENDS:=golang/host
PKG_BUILD_PARALLEL:=

GO_PKG:=github.com/eridani/campus-auth
GO_PKG_BUILD_DIR:=$(PKG_BUILD_DIR)

include $(INCLUDE_DIR)/package.mk
include $(GOLANG)/golang-package.mk

define Package/campus-auth
  SECTION:=net
  CATEGORY:=Network
  TITLE:=Campus Network Web Portal Auth Proxy
  URL:=https://github.com/eridani/campus-auth
  DEPENDS:=
endef

define Package/campus-auth/description
  Campus network web portal authentication proxy for OpenWrt.
  Uses reverse proxy with URL rewriting to handle captive portal
  login. Supports configurable network interfaces for wired
  and wireless authentication scenarios.
endef

define Package/campus-auth/conffiles
/etc/config/campus-auth
endef

define Build/Prepare
	mkdir -p $(PKG_BUILD_DIR)
	$(CP) ./go.mod ./go.sum $(PKG_BUILD_DIR)/
	$(CP) ./*.go $(PKG_BUILD_DIR)/
	cp -r ./web $(PKG_BUILD_DIR)/
endef

define Package/campus-auth/install
	$(call GoPackage/Package/Install/Bin,$(PKG_INSTALL_DIR))

	$(INSTALL_DIR) $(1)/usr/sbin
	$(INSTALL_BIN) $(PKG_INSTALL_DIR)/usr/bin/campus-auth $(1)/usr/sbin/

	$(INSTALL_DIR) $(1)/etc/config
	$(INSTALL_CONF) ./files/etc/config/campus-auth $(1)/etc/config/

	$(INSTALL_DIR) $(1)/etc/init.d
	$(INSTALL_BIN) ./files/etc/init.d/campus-auth $(1)/etc/init.d/

	$(INSTALL_DIR) $(1)/etc/uci-defaults
	$(INSTALL_DATA) ./files/etc/uci-defaults/campus-auth $(1)/etc/uci-defaults/
endef

$(eval $(call BuildPackage,campus-auth))
