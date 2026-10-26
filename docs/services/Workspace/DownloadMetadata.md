# DownloadMetadata

下载SAML 2.0元数据信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/auth-config/saml2/metadata`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --auth_config_id
    required    string    query    认证配置id。
  --type
    required    string    query    元数据类型。
    - IDP：身份认证提供方
    - SP：服务提供方
```

## 请求示例

```bash
hcloud Workspace DownloadMetadata --cli-profile=profileName --project_id=value --auth_config_id=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
