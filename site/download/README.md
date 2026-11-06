# 安装包目录

把 **release 签名包**放在这里，文件名与 `site/config.js` 的 `apk.url` 保持一致，例如：

```
kidlock-tv-release.apk
```

生成校验值并填回 `config.js`：

```bash
sha256sum kidlock-tv-release.apk
stat -c '%s' kidlock-tv-release.apk   # 字节数，用于填写 size
```

要求：

- 必须是 release 签名包，仓库里的 `tv/app/build/outputs/apk/debug/app-debug.apk` 仅供开发调试，**不得对外发布**；
- 文件名不带版本号时，每次覆盖发布都要同步更新 `config.js` 的 `version`、`size`、`sha256`；
- 页面会显示 SHA256，供用户在手机/电视上核对文件完整性；
- `*.apk` 已被 `site/.gitignore` 忽略，不进 Git，部署时单独同步到服务器 `/var/www/tvlock-site/download/`。
