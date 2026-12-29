# Running Gola Bootlace in a Proxmox container

Two ways, with the same result: a small Debian container with Bootlace running in it as a service.

## 1. The community-scripts script (not published yet: use the second way today)

The [Proxmox VE Helper-Scripts / community-scripts](https://community-scripts.org/scripts) only take applications that are at least six months old, have 600 GitHub stars and are
maintained, so Bootlace cannot be offered there yet (it is tracked in issue #50). The files are ready, in the layout that project asks for, and tested with its engine; once
it is accepted it will be installed from the Proxmox host's shell with the command shown on the script's page, and updated by typing `update` in the container's console. They are in
[deploy/community-scripts/](../deploy/community-scripts/) (`ct/`, `install/` and `json/`). The container has 1 core, 512 MB and 32 GB
by default; the library (the ISOs) is a folder in the container (`/srv/bootlace/library`) until you add a mount point and choose it under Server in the web interface.

## 2. This repository's own script (works today)

[`tools/proxmox/bootlace-lxc.sh`](../tools/proxmox/bootlace-lxc.sh) makes the container, asks the few questions that matter, and installs the program from the release
files. Run it as root on the Proxmox host, in a terminal:

```
bash -c "$(curl -fsSL https://raw.githubusercontent.com/gola-services/gola-bootlace/main/tools/proxmox/bootlace-lxc.sh)"
```

**The questions** (press Enter to take the answer in brackets): the container's number and name, the network bridge, a fixed address or DHCP, cores, memory, **where the ISOs are kept**,
and the disk (32 GB with the ISOs in the container, else 8):

1. **inside the container** (simplest; the ISOs use the container's disk);
2. **a folder on the Proxmox host**: bound into the container, read and write;
3. **a network share (SMB or NFS)**: mounted on the host and bound into the container.

Nothing is asked when the script is not run in a terminal, or with `BOOTLACE_YES=1`: it takes the defaults and the values given as environment variables
(`CTID`, `CT_HOSTNAME`, `CT_CORES`, `CT_MEMORY`, `CT_DISK`, `BRIDGE`, `CT_IP`, `CT_GW`, `LIB_MODE`, `LIB_HOST_PATH`, `SHARE_KIND`, `SHARE_SERVER`, `SHARE_PATH`, `SHARE_USER`,
`BOOTLACE_VERSION`, `BOOTLACE_ARGS`; the list is at the top of the script).

**What it changes on the host**, so that nothing is a surprise: it creates one container (it never touches another), may download a Debian template, and, for a share,
installs `cifs-utils` or `nfs-common` (after asking), adds two lines to `/etc/fstab` (a copy is kept as `/etc/fstab.bootlace-backup`), makes the folder
`/mnt/bootlace-library-<number>` and, for an SMB share that needs a login, an empty credentials file `/root/.bootlace-share-<number>.cred` (mode 600).

### The library: a folder or a share

The library must be readable **and writable** by the container. An unprivileged container's root is user 100000 on the host, so:

- **A host folder** must be writable for user 100000 (`chown 100000:100000 <folder>` or `setfacl -m u:100000:rwx <folder>`). The script checks this and says so; it never changes the owner of your folder itself.
- **An SMB share** is mounted with `uid=100000,gid=100000` so that its files look like the container's own. If it needs a login, fill in the password in the credentials file the script made (only root can read it). The password is never typed into the script, so it is not in a shell history.
- **An NFS export** has to map every user to one that can write (`all_squash,anonuid=<an owner of the export>`), because the server sees the container's user as 100000.

The share is mounted with `nofail,_netdev,x-systemd.automount`: the host starts without it, and mounts it the first time anything uses it (the container's own check does).
It does not matter whether the NAS starts before or after the container. Measured on Proxmox VE 9.2: a share mounted on the host after the container has started is seen by the
container at once; the host unmounting and mounting it again is followed too; and while the container has a file open the host cannot unmount it ("busy").
While the share is not there Bootlace waits ("the library is not available" in the web interface) and starts by itself when it is; if it goes away while the server runs
(a NAS restarting), the server keeps going for 30 seconds and then stops until it is back.

A wrong password is tried at each access (systemd limits how often): give a NAS that locks accounts after a few failures the right password first.

### Starting small, moving the ISOs later

Keeping the library "inside the container" closes no door. To move to a host folder or a share later:

1. Give the container the folder: in the Proxmox web page, the container's **Resources > Add > Mount Point** (a storage), or on the host `pct set <number> -mp0 /host/folder,mp=/mnt/isos`. For a network share, mount it on the host first (the lines the script writes for a share in `/etc/fstab` show how), then bind its folder the same way. The folder must be writable for user 100000 (see above). A new mount point takes effect when the container restarts.
2. In Bootlace's web interface choose it under **Server > Library > Choose another folder** (`/mnt/isos`). The services restart on the new library (the page asks first if PCs are connected).
3. The ISOs that were in the container stay in `/srv/library`: copy them over (`cp -a /srv/library/. /mnt/isos/` in the container's console) and then delete them from the old place, or upload or import them again.

### Updating

Type `update` in the container's console (on the host: `pct exec <number> -- /usr/local/bin/update`, the full path is needed because `pct exec` does not search `/usr/local/bin`; `pct enter <number>` gives a shell where plain `update` works, and needs no password). It says which version is installed and which is the latest, asks before restarting the
server (PCs that are installing from it are interrupted), checks the download against the release's checksum, replaces the program and starts it. If the new version does
not answer, it goes back to the old one by itself. The old program is kept as `/usr/local/bin/bootlace.previous`. `update --check` only looks, `update -v 0.2.0` goes to a given
version, `update -y` does not ask.

Before it asks, `update` (and `update --check`) lists **what is new**, as one short line for each entry of the changelog: every release after the installed one, up to the one
that is offered. A server that is one release behind sees that release, one that is three behind sees all three (a line starting with `!` is a security note). It compares the
versions, so a test build such as `0.3.0-9-gabc` counts as newer than 0.3.0; nothing is shown when going back to an older version, and a line says so when the changelog cannot be fetched.

The `update` command renews itself: the Linux release archives carry the current copy, and after a successful update it replaces the installed one. A container made by an older
script keeps its old `update` (it has no "what is new" list, and asks "Update now?" straight away) until the script is run once for it, as in the next paragraph; from then on it stays current.

To change how the container is set up (the unit, the library), run the script again with `CTID=<number>`; it recognises its own container, replaces the program and the
`update` command, and leaves the settings, the library and the mount alone. When it updates the program it shows the same list, read from the changelog inside the download,
for the versions between the one installed in the container and the new one.

### Other things

- The web page is `http://<container address>:8080/admin/`; the password was made up at the first start. The script shows it at the end of the installation; it is also in the log (`pct exec <number> -- journalctl -u bootlace | grep -i password`), and written there only once. Change it under Account. If it is lost, add a line `BOOTLACE_ADMIN_PASSWORD=<new password>` to `/etc/default/bootlace` in the container (`/etc/bootlace.env` if it was made by the community-scripts script) and run `systemctl restart bootlace`.
- The container must be on the same network (bridge) as the PCs to install. Bootlace answers PCs that ask to network-boot (proxy DHCP) and leaves the network's own DHCP server alone; it answers the local network only.
- Remove: `pct stop <number> && pct destroy <number>` (and, for a share, the two lines of `/etc/fstab`).
- Secure Boot: a PC with it on refuses plain iPXE (`Security Violation`). Windows and Ubuntu have their own way; for other Linux ISOs use the Secure Boot route: the iPXE project's signed shim and iPXE are built into the program, so a new container has it on already, for every 64-bit UEFI PC, with nothing to download or enrol (the container's default proxy-DHCP mode is what it was tested with); a container that was updated from an older version stays off until you turn it on in the **Server** page of the web interface (the banner there). That page also switches to your own key and shows which files are served: [secure-boot.md](secure-boot.md).
- What the container needs: [requirements.md](requirements.md).
- Until a release exists the program cannot be downloaded: give the script `BOOTLACE_FILE=/path/to/bootlace-<version>-linux-amd64.tar.gz` (made by `tools/release.sh --snapshot`).

Bootlace is made by [Gola Services](https://gola.tn).
