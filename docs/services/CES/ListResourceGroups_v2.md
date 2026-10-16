# ListResourceGroups

查询资源分组列表

- 云服务：CES（CES）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/resource-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    **参数解释**:
    归属企业项目ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能包含小写字母、数字、“-”、“_”，长度为36个字符。或者为0（代表默认企业项目ID），或者为all_granted_eps（代表所有企业项目ID）。
    **默认取值**:
    不涉及。
  --group_id
    optional    string    query    **参数解释**
    资源分组ID。
    **约束限制**
    不涉及。
    **取值范围**
    以"rg"开头，后跟22位由字母或数字组成的字符串。
    **默认取值**
    不涉及。
  --group_name
    optional    string    query    **参数解释**
    资源分组名称，支持模糊查询。
    **约束限制**
    不涉及。
    **取值范围**
    包含字母、数字、_、-或汉字，长度为[1,128]个字符。
    **默认取值**
    不涉及。
  --limit
    optional    integer    query    **参数解释**
    分页查询时每页的条目数。
    **约束限制**
    不涉及。
    **取值范围**
    在[1,100]区间内。
    **默认取值**
    100
  --offset
    optional    integer    query    **参数解释**
    分页起始值。
    **约束限制**
    不涉及。
    **取值范围**
    在[0,10000]区间内。
    **默认取值**
    0
  --status
    optional    string    query    **参数解释**
    资源分组健康状态。
    **约束限制**
    不涉及。
    **取值范围**
    - health: 表示无告警
    - unhealthy: 表示告警中
    - no_alarm_rule: 表示未设置告警规则
    **默认取值**
    不涉及。
  --type
    optional    string    query    **参数解释**
    资源分组添加资源方式，不传代表查询所有资源分组类型。
    **约束限制**
    不涉及。
    **取值范围**
    - EPS: 表示匹配企业项目
    - TAG: 表示匹配标签
    - Manual: 表示手动添加
    - COMB: 表示组合匹配
    - NAME: 表示匹配实例名称
    **默认取值**
    不涉及。
```

## 请求示例

1. 执行 `hcloud CES ListResourceGroups/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CES ListResourceGroups/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "group_id": "value",
    "group_name": "value",
    "limit": 1,
    "offset": 1,
    "status": "value",
    "type": "value"
  }
}
```

```bash
hcloud CES ListResourceGroups/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    **参数解释**
    资源分组总数。
    **取值范围**
    在[0,1000]区间内。
  resource_groups.[N].group_name
    string    **参数解释**
    资源分组的名称。
    **取值范围**
    只能为字母、数字、汉字、-或_，长度为[1,128]个字符。
  resource_groups.[N].group_id
    string    **参数解释**
    资源分组ID。
    **取值范围**
    以rg开头，后跟22位由字母或数字组成的字符串。
  resource_groups.[N].create_time
    string    **参数解释**
    资源分组的创建时间，UNIX时间戳，单位毫秒；如：1603819753000。
  resource_groups.[N].update_time
    string    **参数解释**
    资源分组的修改时间，UNIX时间戳，单位毫秒；如：1603819753000。
  resource_groups.[N].enterprise_project_id
    string    **参数解释**
    资源分组归属企业项目ID。
    **取值范围**
    只能包含小写字母、数字或-，长度为36个字符。或者为0，代表默认企业项目ID。
  resource_groups.[N].type
    string    **参数解释**
    资源分组添加资源方式。
    **取值范围**
    - EPS: 表示匹配企业项目
    - TAG: 表示匹配标签
    - Manual: 表示手动添加
    - COMB: 表示组合匹配
    - NAME: 表示匹配实例名称
  resource_groups.[N].status
    string    **参数解释**
    资源分组指标告警状态。
    **取值范围**
    - health: 表示无告警
    - unhealthy: 表示告警中
    - no_alarm_rule: 表示未设置告警规则
  resource_groups.[N].event_status
    string    **参数解释**
    资源分组事件告警状态。
    **取值范围**
    - health: 表示无告警
    - unhealthy: 表示告警中
    - no_alarm_rule: 表示未设置告警规则
  resource_groups.[N].resource_statistics.unhealthy
    integer    **参数解释**
    该资源分组中当前处在告警状态的资源个数。 
    **取值范围**
    在[0,9999999]区间内。
  resource_groups.[N].resource_statistics.total
    integer    **参数解释**
    该资源分组中资源的总个数。 
    **取值范围**
    在[0,9999999]区间内。
  resource_groups.[N].resource_statistics.event_unhealthy
    integer    **参数解释**
    该资源分组中已触发的资源个数。 
    **取值范围**
    在[0,9999999]区间内。
  resource_groups.[N].resource_statistics.namespaces
    integer    **参数解释**
    该资源分组中选择的资源类型个数，如资源分组添加了弹性云服务、弹性公网IP和带宽则值为2。
    **取值范围**
    在[0,9999999]区间内。
  resource_groups.[N].related_ep_ids.[N]
    array<string>    **参数解释**
    企业项目ID。
    **取值范围**
    由数字、字母和-组成，或者为0（默认企业项目ID）。
  resource_groups.[N].association_alarm_templates.[N].template_id
    string    **参数解释**
    告警模板ID。
    **取值范围**
    以at开头，后跟字母、数字，长度在[2,64]区间内。
  resource_groups.[N].association_alarm_templates.[N].template_name
    string    **参数解释**
    告警模板名称。
    **取值范围**
    以字母或汉字开头，可包含字母、数字、汉字、_、-，长度在[1,128]区间内。
  resource_groups.[N].resource_level
    string    **参数解释**
    资源层级，资源生效范围。
    **取值范围**
    - product: 云产品
    - dimension: 子维度
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 3,
  "resource_groups": [
    {
      "association_alarm_templates": [],
      "create_time": "2006-01-02T15:04:05.000Z",
      "enterprise_project_id": "0",
      "event_status": "no_alarm_rule",
      "group_id": "rg0123456789xxxx",
      "group_name": "group1",
      "related_ep_ids": [],
      "resource_level": "product",
      "resource_statistics": {
        "event_unhealthy": 0,
        "namespaces": 1,
        "total": 14,
        "unhealthy": 0
      },
      "status": "health",
      "type": "Manual",
      "update_time": "2006-01-02T15:04:05.000Z"
    },
    {
      "association_alarm_templates": [],
      "create_time": "2006-01-02T15:04:05.000Z",
      "enterprise_project_id": "d61d4705-5658-42f5-8e0c-70eb34d17b02",
      "event_status": "no_alarm_rule",
      "group_id": "rg0123456789xxxx",
      "group_name": "band",
      "related_ep_ids": [
        "0"
      ],
      "resource_level": "product",
      "resource_statistics": {
        "event_unhealthy": 0,
        "namespaces": 0,
        "total": 0,
        "unhealthy": 0
      },
      "status": "health",
      "type": "EPS",
      "update_time": "2006-01-02T15:04:05.000Z"
    },
    {
      "association_alarm_templates": [
        {
          "template_id": "at12321321",
          "template_name": "templatexxx"
        }
      ],
      "create_time": "2006-01-02T15:04:05.000Z",
      "enterprise_project_id": "0",
      "event_status": "no_alarm_rule",
      "group_id": "rg0123456789xxxx",
      "group_name": "group2",
      "related_ep_ids": [],
      "resource_level": "dimension",
      "resource_statistics": {
        "event_unhealthy": 0,
        "namespaces": 1,
        "total": 14,
        "unhealthy": 1
      },
      "status": "unhealthy",
      "type": "TAG",
      "update_time": "2006-01-02T15:04:05.000Z"
    }
  ]
}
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
### 错误响应示例（HTTP 403）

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
