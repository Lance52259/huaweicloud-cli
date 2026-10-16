# ListWorkitemStatusRecordsV4

分页查询看板项目下工作项的状态历史记录

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v4/projects/{{project_id}}/work-items/status-records`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页数量 最小1,最大100
  --offset
    optional    integer    query    偏移量 从0开始
```

## 请求示例

```bash
hcloud ProjectMan ListWorkitemStatusRecordsV4 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  records.[N].work_item_record_id
    string    工作项的记录id，一个工作项对应一条记录
  records.[N].work_item_id
    string    工作项id
  records.[N].project_id
    string    devcloud项目的32位id
  records.[N].work_item_statuses.[N].id
    string    工作项状态变更记录的id,每次变更产生一条新的记录id
  records.[N].work_item_statuses.[N].status.id
    string    工作项的状态id
  records.[N].work_item_statuses.[N].status.name
    string    状态名称
  records.[N].work_item_statuses.[N].status.type
    string    工作项状态的类型，
    BACKLOG( "初始化"),
    READY("待启动"),
    IN_PROGRESS("进行中"),
    COMPLETE("已完成"),
    DONE("已结束"),
  records.[N].work_item_statuses.[N].status.description
    string    工作项状态的描述
  records.[N].work_item_statuses.[N].status.parent_status_id
    string    工作项状态的父状态id
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"records\": [\n    {\n      \"work_item_record_id\": \"7401906a85de466c81fd90e22824eb19\",\n      \"work_item_id\": \"4633454879781163008\",\n      \"project_id\": \"526cefde62004de2b62b5e8dd2c2b3af\",\n      \"work_item_statuses\": [\n        {\n          \"id\": \"7401906a85de466c81fd90e22824eb19\",\n          \"status\": {\n            \"id\": \"d25fe91f7f6b489db5f804e66ac3b360\",\n            \"name\": \"7401906a85de466c81fd90e22824eb19\",\n            \"type\": \"BACKLOG\",\n            \"description\": \"demo\",\n            \"parent_status_id\": \"7401906a85de466c81fd90e22824aaaa\"\n          }\n        }\n      ]\n    }\n  ],\n  \"total\": 1\n}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.00000001",
  "error_msg": "参数错误"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "认证信息过期"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
