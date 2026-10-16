# ListCocTicketOperationHistories

ListCocTicketOperationHistories 获取事件单历史。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/external/{{ticket_type}}/list-histories`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ticket_type
    required    string    path    需要查询的工单类型，事件单传值为incident，问题单传值为issues_mgmt。
  --sort_filter.field
    optional    string    body    字段名称
  --sort_filter.name
    optional    string    body    条件名称
  --sort_filter.operator
    optional    string    body    操作符 in/like/startwith/endwith/=/!=/>/<等
  --sort_filter.values.[N]
    optional    array<string>    body    搜索值
  --string_filters.[N].field
    optional    string    body    字段名称
  --string_filters.[N].name
    optional    string    body    条件名称
  --string_filters.[N].operator
    optional    string    body    操作符 in/like/startwith/endwith/=/!=/>/<等
  --string_filters.[N].values.[N]
    optional    array<string>    body    搜索值
```

## 请求示例

1. 执行 `hcloud COC ListCocTicketOperationHistories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListCocTicketOperationHistories --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "sort_filter": {
      "field": "value",
      "name": "value",
      "operator": "value",
      "values": [
        {}
      ]
    },
    "string_filters": [
      {
        "field": "value",
        "name": "value",
        "operator": "value",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "ticket_type": "value"
  }
}
```

```bash
hcloud COC ListCocTicketOperationHistories --cli-profile=profileName --cli-jsonInput=request.json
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
  data.info.[N]
    array<string>    搜索结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "info": [
      {
        "action": "update_level",
        "action_id": "op000001",
        "action_name_en": "update level",
        "action_name_zh": "升降级",
        "action_template_en": "update to P4 from P3",
        "action_template_zh": "由P4升级为P3",
        "comment": "ok",
        "enum_data_list": [
          {
            "biz_id": "xx",
            "is_deleted": "xx",
            "match_type": "xx",
            "model_id": "xx",
            "name_en": "xx",
            "name_zh": "xx",
            "prop_id": "xx",
            "real_ticket_id": "xx",
            "ticket_id": "xx",
            "user_name": "xx"
          }
        ],
        "final_sub_action": "reject",
        "id": "111",
        "is_deteted": true,
        "operator": "xxxxxx01",
        "start_time": "167000000",
        "status": "solving",
        "stop_time": "167000000",
        "sub_action": "reject",
        "target_type": "GOMSC000001",
        "target_value": "GOMSC000001",
        "ticket_id": "GOMSC000001",
        "update_time": "167000000"
      }
    ],
    "total": 0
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
