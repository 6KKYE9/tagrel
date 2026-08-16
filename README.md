# tagrel

每次发版要手敲 `git tag v1.2.4` 还得先想清楚上一个版本号是多少。tagrel 看最新的语义化 tag，bump 一下直接打好：

```bash
tagrel next patch    # 基于最新 tag 升一版并打 tag（不推送）
tagrel list          # 列出所有 tag
```

支持 major/minor/patch。打的是轻量 tag，打完会提示推送命令——推送这步故意不自动做，免得误推。纯标准库（`os/exec` 调 git）。

## License

MIT
