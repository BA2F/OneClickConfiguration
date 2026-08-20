# Niri + DMS 使用提示

安装完成后请注销，在显示管理器中选择 **Niri** 会话重新登录。DMS 只绑定到 `niri.service`，进入 KDE/GNOME 时不应启动。

- `Mod+Enter`：Ghostty
- `Mod+Z`：DMS 启动器
- `Mod+F2`：DMS 设置
- `Mod+B`：浏览器
- `Mod+E`：文件管理器

验证：

```sh
niri validate
systemctl --user status niri.service dms.service
journalctl --user -u dms -n 80
fcitx5-diagnose
```

若 Chromium 原生 Wayland 无法输入，阅读 `~/.config/oneclick/input-method/chromium-compatibility.txt`，不要给所有桌面统一写死启动参数。
