# UpdateRecordCallbackConfig

修改录制回调配置接口

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/record/callbacks/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud Live UpdateRecordCallbackConfig/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Live UpdateRecordCallbackConfig/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "app": "value",
    "key": "value",
    "notify_callback_url": "value",
    "notify_event_subscription": [
      {}
    ],
    "publish_domain": "value",
    "sign_type": "value"
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud Live UpdateRecordCallbackConfig/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
