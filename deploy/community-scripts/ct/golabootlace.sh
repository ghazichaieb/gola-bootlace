#!/usr/bin/env bash
_CS_DEFAULT_URL="https://raw.githubusercontent.com/community-scripts/DevScripts/main"
_cs_boot="${COMMUNITY_SCRIPTS_CORE_DIR:-$(dirname "${BASH_SOURCE[0]}")/../../core}/core/build.func"
source "$_cs_boot" 2>/dev/null || source <(curl -fsSL "${COMMUNITY_SCRIPTS_CORE_URL:-https://raw.githubusercontent.com/community-scripts/core/main}/core/build.func")

# Copyright (c) 2021-2026 community-scripts ORG
# Author: ghazichaieb
# License: MIT | https://github.com/community-scripts/ProxmoxVE/raw/main/LICENSE
# Source: https://github.com/gola-services/gola-bootlace

APP="Gola Bootlace"
var_tags="${var_tags:-network;pxe;installer}"
var_cpu="${var_cpu:-1}"
var_ram="${var_ram:-512}"
var_disk="${var_disk:-32}"
var_os="${var_os:-debian}"
var_version="${var_version:-13}"
var_unprivileged="${var_unprivileged:-1}"

header_info "$APP"
variables
color
catch_errors

function update_script() {
  header_info
  check_container_storage
  check_container_resources
  if [[ ! -x /opt/bootlace/bootlace ]]; then
    msg_error "No ${APP} Installation Found!"
    exit
  fi
  if check_for_gh_release "bootlace" "gola-services/gola-bootlace"; then
    msg_info "Stopping Service"
    systemctl stop bootlace
    msg_ok "Stopped Service"

    CLEAN_INSTALL=1 fetch_and_deploy_gh_release "bootlace" "gola-services/gola-bootlace" "prebuild" "latest" "/opt/bootlace" "bootlace-*-linux-$(dpkg --print-architecture).tar.gz"

    msg_info "Starting Service"
    systemctl start bootlace
    msg_ok "Started Service"
    msg_ok "Updated successfully!"
  fi
  exit
}

start
build_container
description

msg_ok "Completed successfully!\n"
echo -e "${CREATING}${GN}${APP} setup has been successfully initialized!${CL}"
echo -e "${INFO}${YW} Access it using the following URL:${CL}"
echo -e "${TAB}${GATEWAY}${BGN}http://${IP}:8080/admin/${CL}"
_pw=$(pct exec "$CTID" -- journalctl -u bootlace --no-pager 2>/dev/null | sed -n 's/.*the password was made up: \([^ ]*\) .*/\1/p' | tail -n 1)
echo -e "${INFO}${YW} Password of the web interface (made up now, shown only once - change it under Account):${CL}"
echo -e "${TAB}${BGN}${_pw:-not found: pct exec ${CTID} -- journalctl -u bootlace | grep -i password}${CL}"
