# SetCertStatus

启用或禁用ca证书。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/certmanager/private-certificate-authorities/{{cert_id}}/status/{{status}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cert_id
    required    string    path    证书id。
  --status
    required    string    path    证书状态, enable启用, disable禁用。
```

## 请求示例

```bash
hcloud Workspace SetCertStatus --cli-profile=profileName --project_id=value --cert_id=value --status=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
