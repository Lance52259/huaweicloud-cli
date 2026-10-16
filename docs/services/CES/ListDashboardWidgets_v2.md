# ListDashboardWidgets

查询指定监控看板下的监控视图列表

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/dashboards/{{dashboard_id}}/widgets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --dashboard_id
    required    string    path    **参数解释**:
    监控看板id
    **约束限制**:
    不涉及。
    **取值范围**:
    以db开头，包含22个字母和数字，长度为24个字符
    **默认取值**:
    不涉及。
  --group_id
    optional    string    query    **参数解释**:
    视图所在的分组id
    **约束限制**:
    不涉及。
    **取值范围**:
    字符串必须以dg开头，后跟22个字母和数字，总长度为24个字符或者为default，default代表不分组
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud CES ListDashboardWidgets/v2 --cli-profile=profileName --project_id=value --dashboard_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  widgets.[N]
    array<string>    **参数解释**
    监控视图列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "create_time": 1111111111111,
    "location": {
      "height": 3,
      "left": 0,
      "top": 0,
      "width": 4
    },
    "metric_display_mode": "single",
    "metrics": [
      {
        "alias": [
          "cpuutilalias"
        ],
        "dimensions": {
          "filter_type": "specific_instances",
          "name": "instance_id",
          "values": [
            "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
          ]
        },
        "extra_info": {
          "custom_proc_name": "app.sh",
          "metric_prefix": "cpu",
          "metric_type": "type",
          "origin_metric_name": "cpu_util"
        },
        "metric_name": "cpu_util",
        "namespace": "SYS.ECS"
      }
    ],
    "properties": {
      "filter": "topN",
      "order": "desc",
      "topN": 100
    },
    "threshold": 0.7,
    "threshold_enabled": true,
    "title": "widget_title",
    "unit": "%",
    "view": "bar",
    "widget_id": "wg1234567890123456789012"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "ces.0001",
  "error_msg": "the request format is invalid",
  "request_id": "txnEntry-DESKTOP-4LPFH08.txnId-466541d0-f1a6-429b-b747-98d4991671c1.ts-1637909316688.c-95"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
