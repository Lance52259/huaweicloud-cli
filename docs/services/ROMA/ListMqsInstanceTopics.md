# ListMqsInstanceTopics

查询Topic列表。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/mqs/instances/{{instance_id}}/topics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --access_policy
    optional    string    query    权限类型。
    - all：发布+订阅
    - pub：发布
    - sub：订阅
  --app_name
    optional    string    query    应用名称。
  --limit
    optional    string    query    分页查询大小。默认查询所有的topic。
  --name
    optional    string    query    Topic名称。
  --offset
    optional    string    query    分页查询的偏移量。默认值是0。
```

## 请求示例

1. 执行 `hcloud ROMA ListMqsInstanceTopics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListMqsInstanceTopics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "access_policy": "value",
    "app_name": "value",
    "limit": "value",
    "name": "value",
    "offset": "value"
  }
}
```

```bash
hcloud ROMA ListMqsInstanceTopics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    topic的总数。
  size
    integer    当前查询的topic数量。
  permissions.[N]
    array<string>    允许操作的权限。
  topics.[N].policiesOnly
    boolean    是否只更新策略。
  topics.[N].name
    string    topic名称。
  topics.[N].replication
    integer    副本数，配置数据的可靠性。
  topics.[N].partition
    integer    topic分区数，设置消费的并发数。
  topics.[N].retention_time
    integer    消息老化时间。
  topics.[N].sync_message_flush
    boolean    是否使用同步落盘。默认值为false。同步落盘会导致性能降低。
  topics.[N].sync_replication
    boolean    是否开启同步复制，开启后，客户端生产消息时相应的也要设置acks=-1，否则不生效,默认关闭。
  topics.[N].app_id
    string    应用ID。
  topics.[N].app_name
    string    应用名称。
  topics.[N].permissions.[N]
    array<string>    允许操作的权限。
  topics.[N].external_configs
    object    其他配置。
  topics.[N].description
    string    描述。
  topics.[N].sensitive_word
    string    敏感字段。
  topics.[N].topic_type
    integer    topic类型。
  remain_partitions
    integer    剩余分区数。
  max_partitions
    integer    分区总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "max_partitions": 300,
  "permissions": [
    "modify"
  ],
  "remain_partitions": 37,
  "size": 1,
  "topics": [
    {
      "app_id": "ba1408c8-xxxx-xxxx-xxxx-21a218f4xxxx",
      "app_name": "app-test",
      "description": "",
      "external_configs": {},
      "name": "topic-test",
      "partition": 3,
      "permissions": [
        "read",
        "access",
        "delete",
        "modify"
      ],
      "policiesOnly": false,
      "replication": 3,
      "retention_time": 72,
      "sensitive_word": "",
      "sync_message_flush": false,
      "sync_replication": false,
      "topic_type": 0
    }
  ],
  "total": 91
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": 400,
  "error_msg": "Bad Request"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": 403,
  "error_msg": "Forbidden"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
