# ListIncidents

ListIncidents 查询事件单列表

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v2/incidents/list`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --condition
    optional    string    body    表达式，对复杂表达式进行组装，可以用英文括号()、与&、或|。示例：( filterName1 & filterName2) | filterName3。filterName*：取自string_filters ObjectFilter.name。如果为空，string_filters中的条件默认是与的关系
  --contain_all
    optional    boolean    body    是否返回所有数据
  --contain_sub_ticket
    optional    boolean    body    是否包含子单
  --contain_total
    optional    boolean    body    是否返回总数
  --count_filters.[N].filters.[N].field
    optional    string    body    字段名称
  --count_filters.[N].filters.[N].group
    optional    string    body    分组
  --count_filters.[N].filters.[N].match_type
    optional    string    body    匹配方式
  --count_filters.[N].filters.[N].name
    optional    string    body    条件名称
  --count_filters.[N].filters.[N].operator
    optional    string    body    操作符 in/like/startwith/endwith/=/!=/>/<等
  --count_filters.[N].filters.[N].priority_type
    optional    string    body    优先级处理方式
  --count_filters.[N].filters.[N].values.[N]
    optional    array<object>    body    搜索值
  --count_filters.[N].name
    optional    string    body    过滤名称
  --fields.[N]
    optional    array<string>    body    返回字段
  --group_by_filter.field
    optional    string    body    字段名称
  --group_by_filter.group
    optional    string    body    分组
  --group_by_filter.match_type
    optional    string    body    匹配方式
  --group_by_filter.name
    optional    string    body    条件名称
  --group_by_filter.operator
    optional    string    body    操作符 in/like/startwith/endwith/=/!=/>/<等
  --group_by_filter.priority_type
    optional    string    body    优先级处理方式
  --group_by_filter.values.[N]
    optional    array<object>    body    搜索值
  --int_filters.[N].field
    optional    string    body    字段名称
  --int_filters.[N].group
    optional    string    body    分组
  --int_filters.[N].match_type
    optional    string    body    匹配方式
  --int_filters.[N].name
    optional    string    body    条件名称
  --int_filters.[N].operator
    optional    string    body    操作符 in/like/startwith/endwith/=/!=/>/<等
  --int_filters.[N].priority_type
    optional    string    body    优先级处理方式
  --int_filters.[N].values.[N]
    optional    array<object>    body    搜索值
  --page
    optional    integer    body    当前页
  --per_page
    optional    integer    body    每页数量
  --sort_filter.field
    optional    string    body    字段名称
  --sort_filter.group
    optional    string    body    分组
  --sort_filter.match_type
    optional    string    body    匹配方式
  --sort_filter.name
    optional    string    body    条件名称
  --sort_filter.operator
    optional    string    body    操作符 in/like/startwith/endwith/=/!=/>/<等
  --sort_filter.priority_type
    optional    string    body    优先级处理方式
  --sort_filter.values.[N]
    optional    array<object>    body    搜索值
  --string_filters.[N].field
    optional    string    body    字段名称
  --string_filters.[N].group
    optional    string    body    分组
  --string_filters.[N].match_type
    optional    string    body    匹配方式
  --string_filters.[N].name
    optional    string    body    条件名称
  --string_filters.[N].operator
    optional    string    body    操作符 in/like/startwith/endwith/=/!=/>/<等
  --string_filters.[N].priority_type
    optional    string    body    优先级处理方式
  --string_filters.[N].values.[N]
    optional    array<object>    body    搜索值
  --ticket_types.[N]
    optional    array<string>    body    搜索的工单类型
```

## 请求示例

1. 执行 `hcloud COC ListIncidents --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListIncidents --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "condition": "value",
    "contain_all": true,
    "contain_sub_ticket": true,
    "contain_total": true,
    "count_filters": [
      {
        "filters": [
          {
            "field": "value",
            "group": "value",
            "match_type": "value",
            "name": "value",
            "operator": "value",
            "priority_type": "value",
            "values": [
              {}
            ]
          }
        ],
        "name": "value"
      }
    ],
    "fields": [
      {}
    ],
    "group_by_filter": {
      "field": "value",
      "group": "value",
      "match_type": "value",
      "name": "value",
      "operator": "value",
      "priority_type": "value",
      "values": [
        {}
      ]
    },
    "int_filters": [
      {
        "field": "value",
        "group": "value",
        "match_type": "value",
        "name": "value",
        "operator": "value",
        "priority_type": "value",
        "values": [
          {}
        ]
      }
    ],
    "page": 1,
    "per_page": 1,
    "sort_filter": {
      "field": "value",
      "group": "value",
      "match_type": "value",
      "name": "value",
      "operator": "value",
      "priority_type": "value",
      "values": [
        {}
      ]
    },
    "string_filters": [
      {
        "field": "value",
        "group": "value",
        "match_type": "value",
        "name": "value",
        "operator": "value",
        "priority_type": "value",
        "values": [
          {}
        ]
      }
    ],
    "ticket_types": [
      {}
    ]
  }
}
```

```bash
hcloud COC ListIncidents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  provider_code
    string    服务标识
  error_code
    string    请求响应代码，范围：0000~9999，正常时取值：0
  error_msg
    string    请求响应描述
  data.total
    integer    总数
  data.tickets.[N].current_cloud_service_id
    string    云服务
  data.tickets.[N].level_id
    string    事件等级
  data.tickets.[N].mtm_region
    string    区域Region
  data.tickets.[N].source_id
    string    事件来源
  data.tickets.[N].forward_rule_id
    string    转发规则
  data.tickets.[N].enterprise_project_id
    string    企业应用
  data.tickets.[N].mtm_type
    string    事件类别
  data.tickets.[N].title
    string    事件标题
  data.tickets.[N].description
    string    事件描述
  data.tickets.[N].ticket_id
    string    事件单号
  data.tickets.[N].is_service_interrupt
    string    服务是否中断
  data.tickets.[N].work_flow_status
    string    流程状态
  data.tickets.[N].phase
    string    阶段
  data.tickets.[N].assignee
    string    责任人
  data.tickets.[N].creator
    string    创建人
  data.tickets.[N].operator
    string    创建人
  data.tickets.[N].update_time
    string    更新时间
  data.tickets.[N].create_time
    string    创建时间
  data.tickets.[N].start_time
    string    故障开始时间
  data.tickets.[N].handle_time
    string    最近一次处理时间
  data.tickets.[N].incident_ownership
    string    事件归属
  data.tickets.[N].enum_data_list.[N].prop_id
    string    字段KEY 标识哪个字段
  data.tickets.[N].enum_data_list.[N].biz_id
    string    枚举KEY
  data.tickets.[N].enum_data_list.[N].name_zh
    string    中文名称
  data.tickets.[N].enum_data_list.[N].name_en
    string    英文名称
  data.count_results.[N]
    array<integer>    统计结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "string",
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
