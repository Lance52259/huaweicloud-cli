# ShowMonitorItemDetail

获取一个监控项的详情。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`GET /v1/apm2/openapi/apm-service/monitor-item-mgr/get-monitor-item-detail`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    -
  --env_id
    required    integer    query    环境ID
  --monitor_item_id
    required    integer    query    监控项ID
```

## 请求示例

```bash
hcloud APM ShowMonitorItemDetail --cli-profile=profileName --x-business-id=1 --env_id=1 --monitor_item_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  interval
    integer    采集间隔
  collector_id
    integer    采集器ID
  config_item_list.[N].config_name
    string    配置项名字
  config_item_list.[N].display_name
    string    显示名称
  config_item_list.[N].config_data_type
    string    数据类型
  config_item_list.[N].max_length
    integer    最大长度
  config_item_list.[N].min_value
    number    最小值
  config_item_list.[N].max_value
    number    最大值
  config_item_list.[N].option_values.[N].value
    string    可选值
  config_item_list.[N].option_values.[N].hint
    string    提示信息
  config_item_list.[N].default_value
    string    默认值
  config_item_list.[N].since_version
    string    开始版本
  config_item_list.[N].dead_version
    string    截至版本
  config_item_list.[N].value
    string    值
  config_item_list.[N].object_array_patterns.[N].key
    string    键
  config_item_list.[N].object_array_patterns.[N].type
    string    对象类型
  config_item_list.[N].object_array_patterns.[N].max_length
    integer    最大长度
  config_item_list.[N].object_array_patterns.[N].max_value
    number    最大值
  config_item_list.[N].object_array_patterns.[N].min_value
    number    最小值
  config_item_list.[N].object_array_patterns.[N].nullable
    boolean    是否可以为空值
  config_item_list.[N].object_array_patterns.[N].hint
    string    提示信息
  config_item_list.[N].override_list.[N].env_tag_id
    integer    环境标签ID
  config_item_list.[N].override_list.[N].env_tag_name
    string    环境标签名
  config_item_list.[N].override_list.[N].key
    string    键
  config_item_list.[N].override_list.[N].value
    string    值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "collector_id": 0,
  "config_item_list": [
    {
      "config_data_type": "string",
      "config_name": "string",
      "dead_version": "string",
      "default_value": "string",
      "display_name": "string",
      "max_length": 0,
      "max_value": 0,
      "min_value": 0,
      "object_array_patterns": [
        {
          "hint": "string",
          "key": "string",
          "max_length": 0,
          "max_value": 0,
          "min_value": 0,
          "nullable": true,
          "type": "string"
        }
      ],
      "option_values": [
        {
          "hint": "string",
          "value": "string"
        }
      ],
      "override_list": [
        {
          "env_tag_id": 0,
          "env_tag_name": "string",
          "key": "string",
          "value": "string"
        }
      ],
      "since_version": "string",
      "value": "string"
    }
  ],
  "interval": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
