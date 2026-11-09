# CreateApplication

创建平台应用。

- 云服务：SMN（SMN）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/notifications/applications`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    应用名。
    
    最大支持64个字符，只能包含英文字母、下划线和数字。
  --platform
    required    string    body    应用平台。
    
    目前仅支持HMS、APNS、APNS_SANDBOX。
    
    HMS是为开发者提供的消息推送平台。
    
    APNS和APNS_SANDBOX是用于推送iOS消息的服务平台。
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

1. **获取操作参数JSON骨架**

执行 `hcloud SMN CreateApplication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SMN CreateApplication --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "name": "application_name",
    "platform": "HMS",
    "platform_credential": "appSecret",
    "platform_principal": "appId"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SMN CreateApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  request_id
    string    请求的唯一标识ID。
  application_urn
    string    Application的唯一资源标识。
  application_id
    string    Application资源的ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "application_id": "a3a4643dc12b4g77ad6e35a16002558c",
  "application_urn": "urn:smn:regionId:429ffced18074da0938112f2c362b935:app-APNS-application_name002",
  "request_id": "6a63a18b8bab40ffb71ebd9cb80d0085"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
