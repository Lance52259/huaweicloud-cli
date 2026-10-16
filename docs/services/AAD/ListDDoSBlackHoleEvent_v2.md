# ListDDoSBlackHoleEvent

黑洞事件列表

- 云服务：AAD（AAD）
- 接口版本：v2
- 请求方式：`GET /v2/aad/instances/ddos-info/attack/blackhole-event`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --end_time
    required    string    query    结束时间（毫秒时间戳）
  --start_time
    required    string    query    开始时间（毫秒时间戳）
  --ip
    optional    string    query    高防IP
```

## 请求示例

```bash
hcloud AAD ListDDoSBlackHoleEvent/v2 --cli-profile=profileName --end_time=value --start_time=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].project_id
    string    项目id
  items.[N].tenant_name
    string    租户名
  items.[N].vip
    string    高防ip
  items.[N].vip_id
    string    ip id
  items.[N].instance_id
    string    实例id
  items.[N].event_type
    string    事件类型 block-黑洞中，unblock-黑洞结束
  items.[N].start_time
    integer    封堵开始时间
  items.[N].end_time
    integer    封堵结束时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "end_time": 65,
      "event_type": "test_ded3f0d99e55",
      "instance_id": "test_2c2dca43b10a",
      "project_id": "test_2adc3c9e0c29",
      "start_time": 99,
      "tenant_name": "test_e43e6e995e07",
      "vip": "test_25fa236eacbb",
      "vip_id": "test_7f384ae20fd6"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_description": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
