# ShowEnvMonitorItems

获取监控项信息。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`GET /v1/apm2/openapi/view/mainview/get-env-monitor-item-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --env_id
    required    integer    query    环境id。
```

## 请求示例

```bash
hcloud APM ShowEnvMonitorItems --cli-profile=profileName --x-business-id=1 --env_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  category_info_list.[N].category_id
    integer    采集器类别id。
  category_info_list.[N].category_name
    string    采集器类别名称。
  category_info_list.[N].display_name
    string    采集器类别展示名称。
  category_info_list.[N].sequence
    integer    序列号。
  monitor_item_info_list.[N].category_id
    integer    采集器类别id。
  monitor_item_info_list.[N].collector_name
    string    采集器名称。
  monitor_item_info_list.[N].display_name
    string    采集器类别展示名称。
  monitor_item_info_list.[N].show_in_total
    boolean    是否展示标题。
  monitor_item_info_list.[N].monitor_item_id
    integer    监控项id。
  monitor_item_info_list.[N].disabled
    boolean    是否禁用。
  monitor_item_info_list.[N].collector_id
    integer    采集器id。
  monitor_item_info_list.[N].sequence
    integer    序列号。
  monitor_item_info_list.[N].collect_interval
    integer    默认数据采集间隔。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "category_info_list": [
    {
      "category_id": 7,
      "category_name": "Url",
      "display_name": "接口调用",
      "sequence": 1
    },
    {
      "category_id": 5,
      "category_name": "Base",
      "display_name": "基础监控",
      "sequence": 20
    },
    {
      "category_id": 4,
      "category_name": "Exception",
      "display_name": "异常",
      "sequence": 30
    },
    {
      "category_id": 11,
      "category_name": "Web",
      "display_name": "Web容器",
      "sequence": 80
    },
    {
      "category_id": 10,
      "category_name": "ProbeInfo",
      "display_name": "探针监控",
      "sequence": 90
    }
  ],
  "monitor_item_info_list": [
    {
      "category_id": 7,
      "collect_interval": 60,
      "collector_id": 50,
      "collector_name": "Url",
      "disabled": false,
      "display_name": "URL监控",
      "monitor_item_id": 37,
      "sequence": 1,
      "show_in_total": true
    },
    {
      "category_id": 5,
      "collect_interval": 60,
      "collector_id": 36,
      "collector_name": "JVMInfo",
      "disabled": false,
      "display_name": "JVM信息",
      "monitor_item_id": 16,
      "sequence": 5,
      "show_in_total": true
    },
    {
      "category_id": 5,
      "collect_interval": 60,
      "collector_id": 28,
      "collector_name": "JVM",
      "disabled": false,
      "display_name": "JVM监控",
      "monitor_item_id": 14,
      "sequence": 10,
      "show_in_total": true
    },
    {
      "category_id": 5,
      "collect_interval": 60,
      "collector_id": 38,
      "collector_name": "GC",
      "disabled": false,
      "display_name": "GC监控",
      "monitor_item_id": 18,
      "sequence": 10,
      "show_in_total": true
    },
    {
      "category_id": 5,
      "collect_interval": 60,
      "collector_id": 48,
      "collector_name": "Thread",
      "disabled": false,
      "display_name": "线程",
      "monitor_item_id": 20,
      "sequence": 10,
      "show_in_total": true
    },
    {
      "category_id": 5,
      "collect_interval": 60,
      "collector_id": 20,
      "collector_name": "JavaMethod",
      "disabled": false,
      "display_name": "JAVA方法",
      "monitor_item_id": 13,
      "sequence": 15,
      "show_in_total": true
    },
    {
      "category_id": 4,
      "collect_interval": 60,
      "collector_id": 18,
      "collector_name": "Exception",
      "disabled": false,
      "display_name": "异常日志",
      "monitor_item_id": 12,
      "sequence": 20,
      "show_in_total": true
    },
    {
      "category_id": 11,
      "collect_interval": 60,
      "collector_id": 24,
      "collector_name": "Tomcat",
      "disabled": false,
      "display_name": "Tomcat监控",
      "monitor_item_id": 41,
      "sequence": 55,
      "show_in_total": true
    },
    {
      "category_id": 10,
      "collect_interval": 60,
      "collector_id": 16,
      "collector_name": "ProbeInfo",
      "disabled": false,
      "display_name": "探针监控",
      "monitor_item_id": 11,
      "sequence": 60,
      "show_in_total": true
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
