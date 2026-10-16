# ListReservedInstanceConfigs

获取函数预留实例配置列表

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/functions/reservedinstanceconfigs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --function_urn
    optional    string    query    函数的URN，详细解释见FunctionGraph函数模型的描述。
  --limit
    optional    string    query    本次查询最大返回的数据条数，最大值500，默认值100
  --marker
    optional    string    query    本次查询起始位置，默认值0
```

## 请求示例

```bash
hcloud FunctionGraph ListReservedInstanceConfigs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  reserved_instances.[N].function_urn
    string    函数URN
  reserved_instances.[N].qualifier_type
    string    限定类型, 支持version和alias
  reserved_instances.[N].qualifier_name
    string    限定类型对应的取值
  reserved_instances.[N].min_count
    integer    预留实例个数
  reserved_instances.[N].idle_mode
    boolean    是否开启闲置模式配置
  reserved_instances.[N].tactics_config.cron_configs.[N].name
    string    定时配置名称
  reserved_instances.[N].tactics_config.cron_configs.[N].cron
    string    定时表达式
  reserved_instances.[N].tactics_config.cron_configs.[N].count
    integer    拉起预留实例个数
  reserved_instances.[N].tactics_config.cron_configs.[N].start_time
    integer    开始时间戳
  reserved_instances.[N].tactics_config.cron_configs.[N].expired_time
    integer    失效时间戳
  reserved_instances.[N].tactics_config.metric_configs.[N].name
    string    流量配置名称
  reserved_instances.[N].tactics_config.metric_configs.[N].type
    string    流量配置类型，当前只支持预留实例使用率一种类型
  reserved_instances.[N].tactics_config.metric_configs.[N].threshold
    integer    流量阈值
  reserved_instances.[N].tactics_config.metric_configs.[N].min
    integer    流量最小值
  page_info.next_marker
    integer    下一次读取位置
  page_info.previous_marker
    integer    上一次读取位置
  page_info.current_count
    integer    当前页总数
  count
    integer    函数个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "page_info": {
    "current_count": 1,
    "next_marker": 1,
    "previous_marker": 0
  },
  "reserved_instances": [
    {
      "function_urn": "urn:fss:{region}:46b6f338fc3445b8846c71dfb1fbxxxx:function:default:xxxxx:latest",
      "idle_mode": false,
      "min_count": 10,
      "qualifier_name": "latest",
      "qualifier_type": "version",
      "tactics_config": {
        "cron_configs": [
          {
            "count": 15,
            "cron": "0 1 * * * *",
            "expired_time": 1658160000,
            "name": "cronConfig",
            "start_time": 1658073600
          }
        ],
        "metric_configs": [
          {
            "min": 12,
            "name": "metricConfig",
            "threshold": 90,
            "type": "Concurrency"
          }
        ]
      }
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
