#!/bin/bash

set -e

# 1. 创建工作目录
WORKDIR=/tmp/mini-container
BUSYBOX_IMAGE=busybox:latest
ROOTFS_DIR=$WORKDIR/busybox-rootfs

# 清理旧数据
sudo rm -rf "$WORKDIR"
mkdir -p "$WORKDIR"

# 2. 使用 Docker 导出 busybox rootfs
echo "[+] Exporting busybox rootfs via Docker..."
CONTAINER_ID=$(docker create "$BUSYBOX_IMAGE")
mkdir -p "$ROOTFS_DIR"
docker export "$CONTAINER_ID" | tar -C "$ROOTFS_DIR" -xvf -
docker rm "$CONTAINER_ID"

# 3. 准备 overlayfs 目录结构
echo "[+] Preparing overlayfs structure..."
OVERLAY_LOWERDIR="$WORKDIR/lower"
OVERLAY_UPPERDIR="$WORKDIR/upper"
OVERLAY_WORKDIR="$WORKDIR/work"
OVERLAY_MERGED="$WORKDIR/merged"

mkdir -p "$OVERLAY_LOWERDIR" "$OVERLAY_UPPERDIR" "$OVERLAY_WORKDIR" "$OVERLAY_MERGED"

# 将 busybox 的 rootfs 拷贝为 lowerdir（只读层）
cp -a "$ROOTFS_DIR/." "$OVERLAY_LOWERDIR/"

echo "[+] Done. You now have:"
echo "  - Lowerdir (只读层): $OVERLAY_LOWERDIR"
echo "  - Upperdir (读写层): $OVERLAY_UPPERDIR"
echo "  - Workdir : $OVERLAY_WORKDIR"
echo "  - Merged mount point: $OVERLAY_MERGED"

echo ""
echo "[*] To mount overlayfs manually:"
echo "sudo mount -t overlay overlay -o lowerdir=$OVERLAY_LOWERDIR,upperdir=$OVERLAY_UPPERDIR,workdir=$OVERLAY_WORKDIR $OVERLAY_MERGED"
