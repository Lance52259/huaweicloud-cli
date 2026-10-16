# ShowRecordCallbackConfig

查询录制回调配置接口

- 云服务：Live（Live）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/record/callbacks/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    配置ID
```

## 请求示例

```bash
hcloud Live ShowRecordCallbackConfig/v1 --cli-profile=profileName --project_id=value --id=value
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
{
  "app": "*",
  "create_time": "2020-03-02T08:59:45Z",
  "id": "e2fe84def7e476651034ec4b9e92bc30",
  "key": "ca3e25e5dc17a6f9909a9ae7281e300d",
  "notify_callback_url": "http://100.95.129.234:8456/base_record_notify",
  "notify_event_subscription": [
    "RECORD_FILE_COMPLETE",
    "RECORD_NEW_FILE_START"
  ],
  "on_demand_callback_url": "http://100.95.129.234:8456/record_auth",
  "publish_domain": "publish.xxx.com",
  "sign_type": "MD5",
  "update_time": "2020-03-09T08:59:45Z"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "LIVE.100011001",
  "error_msg": "Request Illegal"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
