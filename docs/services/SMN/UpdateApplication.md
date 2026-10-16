# UpdateApplication

更新应用平台。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/notifications/applications/{{application_urn}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_urn
    required    string    path    Application的唯一资源标识，可通过[查询Application](smn_api_57004.xml)获取该标识。
  --platform_credential
    required    string    body    对于HMS平台是APP SECRET，
    只能包含英文字母和数字，32到64个字符。
    
    对于苹果APNS、APNS_SandBox平台是推送证书的私钥（private key），
    大小不超过8K，且是Base64编码。
  --platform_principal
    required    string    body    对于HMS平台是APP ID，只能包含英文字母和数字，最大20个字符。
    
    对于苹果APNS、APNS_SandBox平台是推送证书，大小不超过8K，且是Base64编码。
```

## 请求示例

```bash
hcloud SMN UpdateApplication --cli-profile=profileName --project_id=value --application_urn=value --platform_credential=value --platform_principal=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
