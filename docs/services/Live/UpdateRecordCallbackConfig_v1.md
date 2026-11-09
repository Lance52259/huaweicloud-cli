# UpdateRecordCallbackConfig

修改录制回调配置接口

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/record/callbacks/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    配置ID，在创建配置成功后返回
  --app
    required    string    body    app名称。如果需要匹配任意应用则需填写*。录制规则匹配的时候，优先精确app匹配，如果匹配不到，则匹配*
  --publish_domain
    required    string    body    直播推流域名
  --key
    optional    string    body    回调秘钥，主要用于鉴权。为了保护用户数据信息安全，建议填写。
  --notify_callback_url
    optional    string    body    录制回调通知url地址
  --notify_event_subscription.[N]
    optional    array<string>    body    订阅录制通知消息。消息类型。RECORD_NEW_FILE_START开始创建新的录制文件。RECORD_FILE_COMPLETE录制文件生成完成。RECORD_OVER录制结束。RECORD_FAILED表示录制失败。如果不填写,默认订阅RECORD_FILE_COMPLETE
  --sign_type
    optional    string    body    加密类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Live UpdateRecordCallbackConfig/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live UpdateRecordCallbackConfig/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "app": "string",
    "key": "string",
    "notify_callback_url": "string",
    "notify_event_subscription": [
      {}
    ],
    "publish_domain": "string",
    "sign_type": "MD5"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Live UpdateRecordCallbackConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    配置id，由服务端返回。创建或修改的时候不携带
  publish_domain
    string    直播推流域名
  app
    string    app名称。如果匹配任意需填写为*。录制规则匹配的时候，优先精确app匹配，如果匹配不到，则匹配*
  notify_callback_url
    string    录制回调通知url地址
  notify_event_subscription.[N]
    array<string>    订阅录制通知消息。消息类型。RECORD_NEW_FILE_START开始创建新的录制文件。RECORD_FILE_COMPLETE录制文件生成完成。RECORD_OVER录制结束。RECORD_FAILED表示录制失败。如果不填写,默认订阅RECORD_FILE_COMPLETE
  sign_type
    string    加密类型
  create_time
    string    创建时间，格式：yyyy-mm-ddThh:mm:ssZ，UTC时间。 在查询的时候返回
  update_time
    string    修改时间，格式：yyyy-mm-ddThh:mm:ssZ，UTC时间。 在查询的时候返回
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
