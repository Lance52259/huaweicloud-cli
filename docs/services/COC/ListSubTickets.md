# ListSubTickets

搜索变更工单子单。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/{{ticket_type}}/tickets/{{ticket_id}}/list-sub-tickets`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --ticket_id
    required    string    path    变更单工单id
  --ticket_type
    required    string    path    工单类型，此处传固定值change。
  --type
    required    string    query    资源类型
  --limit
    optional    integer    query    每页显示的条数
  --marker
    optional    string    query    上一页数据的最后一条记录的id
```

## 请求示例

1. 执行 `hcloud COC ListSubTickets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListSubTickets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "ticket_id": "value",
    "ticket_type": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "type": "value"
  }
}
```

```bash
hcloud COC ListSubTickets --cli-profile=profileName --cli-jsonInput=request.json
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
  data.tickets.[N]
    array<string>    搜索结果
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "tickets": [
      {
        "create_time": 1677674295413,
        "creator": "25819b46251b46218bf6ad238ddd860c",
        "domain_id": "xxx",
        "ep_id": 0,
        "hosting_id": "67ba03743cc5fe35782b8436",
        "id": "8d16c32b6f594f1fb18f977809a7ada3",
        "is_deleted": false,
        "main_ticket_id": "73763727-55c4-42cd-922c-0dd6db3ea236",
        "name": "cmdb-autoTest-0001",
        "operator": "25819b46251b46218bf6ad238ddd860c",
        "parent_ticket_id": "73763727-55c4-42cd-922c-0dd6db3ea236",
        "properties_json": "string",
        "provider": "ecs",
        "real_ticket_id": "ISU20250701162147017853726001",
        "region_id": "xxx",
        "resource_id": "07bb5906-abe7-452f-9666-5a99dab1aded",
        "tags_json": [
          {
            "\\\"key\\\":\\\"autotest_key\\\"": null,
            "\\\"value\\\":\\\"autotest_value\\\"": null
          }
        ],
        "target_type": "regions",
        "target_value": "xxx",
        "ticket_id": "12bcb0eb-971b-44a0-a74c-f7f9d6533aa9",
        "ticket_path": "73763727-55c4-42cd-922c-0dd6db3ea236:regions:xxx",
        "type": "cloudservers",
        "update_time": 1677674295413
      }
    ],
    "total": 0
  },
  "error_code": "string",
  "error_msg": "string",
  "provider_code": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
