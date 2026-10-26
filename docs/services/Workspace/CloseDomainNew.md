# CloseDomainNew

关闭域控的配置信息。暂不支持关闭AD域控。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`DELETE /v3/{{project_id}}/domains`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --auth_type
    required    string    body    域类型
    KERBEROS：对接AD
    OPEN_API：使用OPEN_API的方式对接统信域控
  --domain_id
    required    string    body    域id。
```

## 请求示例

```bash
hcloud Workspace CloseDomainNew --cli-profile=profileName --project_id=value --auth_type=value --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
