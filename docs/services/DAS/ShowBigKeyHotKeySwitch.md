# ShowBigKeyHotKeySwitch

查询GeminiDB Redis实例的大key、热key历史数据采集开关状态、数据保留时长及是否可开启等信息。仅支持GeminiDB Redis引擎，内核版本需≥5.0.7.20。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/big-key-hot-key/switch`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。en-us：英文。zh-cn：中文。
  --instance_id
    required    string    path    实例ID
```

## 请求示例

```bash
hcloud DAS ShowBigKeyHotKeySwitch --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    请求是否成功
  error_code
    string    错误码，请求成功时为空
  error_msg
    string    错误描述，请求成功时为空
  data.open_status
    integer    开关状态。0-关闭，1-开启
  data.retention_hours
    integer    数据保留小时数
  data.can_open
    boolean    是否可以开启
  data.cant_open_msg
    string    无法开启的原因（如内核版本不满足等）
  data.last_open_time
    integer    最后开启时间（毫秒时间戳）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "can_open": true,
    "cant_open_msg": null,
    "last_open_time": 1726284772135,
    "open_status": 1,
    "retention_hours": 168
  },
  "error_code": null,
  "error_msg": null,
  "success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
