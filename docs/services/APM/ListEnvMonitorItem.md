# ListEnvMonitorItem

查询监控项列表。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/apm-service/monitor-item-mgr/get-env-monitor-item-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --env_id
    required    integer    body    环境id。
  --page
    required    integer    body    页码。
  --page_size
    optional    integer    body    每页数量。
```

## 请求示例

1. 执行 `hcloud APM ListEnvMonitorItem --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM ListEnvMonitorItem --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "env_id": 1,
    "page": 1,
    "page_size": 1
  }
}
```

```bash
hcloud APM ListEnvMonitorItem --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  monitor_item_list.[N].id
    integer    监控项id。
  monitor_item_list.[N].env_id
    integer    环境id。
  monitor_item_list.[N].collector_id
    integer    采集器id。
  monitor_item_list.[N].collector_name
    string    采集器名称。
  monitor_item_list.[N].display_name
    string    采集器展示名称。
  monitor_item_list.[N].collect_interval
    integer    采集间隔。
  monitor_item_list.[N].disabled
    boolean    是否禁用。
  monitor_item_list.[N].status_change_user_id
    string    修改采集状态用户id。
  monitor_item_list.[N].status_change_user_name
    string    修改采集状态用户名称。
  monitor_item_list.[N].status_change_time
    string    修改采集状态时间。
  monitor_item_list.[N].config_change_user_id
    string    修改采集配置用户id。
  monitor_item_list.[N].config_change_user_name
    string    修改采集配置用户名称。
  monitor_item_list.[N].config_change_time
    string    修改采集配置时间。
  total_count
    integer    总数。
  totalPage
    integer    总页数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "monitor_item_list": [
    {
      "collect_interval": 60,
      "collector_id": 61,
      "collector_name": "Thread",
      "config_change_time": "2022-05-28 20:35:13",
      "config_change_user_id": null,
      "config_change_user_name": null,
      "disabled": false,
      "display_name": "线程",
      "env_id": 913,
      "id": 55150,
      "status_change_time": null,
      "status_change_user_id": null,
      "status_change_user_name": null
    },
    {
      "collect_interval": 60,
      "collector_id": 19,
      "collector_name": "KafkaConsumer",
      "config_change_time": "2021-10-20 15:06:51",
      "config_change_user_id": null,
      "config_change_user_name": null,
      "disabled": false,
      "display_name": "KafkaConsumer监控",
      "env_id": 913,
      "id": 10509,
      "status_change_time": null,
      "status_change_user_id": null,
      "status_change_user_name": null
    }
  ],
  "total_count": 2,
  "total_page": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
