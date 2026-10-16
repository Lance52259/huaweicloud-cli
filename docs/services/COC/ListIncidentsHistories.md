# ListIncidentsHistories

ListIncidentsHistories 获取事件单历史。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v2/incidents/{{incident_id}}/histories`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --incident_id
    required    string    path    事件单ID
  --condition
    optional    string    body    表达式，对复杂表达式进行组装，可以用英文括号()、与&、或|。示例：( filterName1 & filterName2) | filterName3。filterName*：取自string_filters ObjectFilter.name。如果为空，string_filters中的条件默认是与的关系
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
```

## 请求示例

1. 执行 `hcloud COC ListIncidentsHistories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListIncidentsHistories --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "condition": "value",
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
    ]
  },
  "path": {
    "incident_id": "value"
  }
}
```

```bash
hcloud COC ListIncidentsHistories --cli-profile=profileName --cli-jsonInput=request.json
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
  data.info.[N].action
    string    action
  data.info.[N].action_name_zh
    string    action中文名称
  data.info.[N].action_name_en
    string    action英文名称
  data.info.[N].operator
    string    操作人ID
  data.info.[N].status
    string    当前状态
  data.info.[N].start_time
    string    操作开始时间
  data.info.[N].stop_time
    string    操作结束时间
  data.info.[N].comment
    string    备注信息
  data.info.[N].enum_data_list.[N].prop_id
    string    匹配属性字段
  data.info.[N].enum_data_list.[N].biz_id
    string    字段值
  data.info.[N].enum_data_list.[N].name_zh
    string    中文名称
  data.info.[N].enum_data_list.[N].name_en
    string    英文名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "info": 1000,
    "total": 100
  },
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
