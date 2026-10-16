# ShowMqsInstanceMessages

查询消息的偏移量和消息内容。
先根据时间戳查询消息的偏移量，再根据偏移量查询消息内容。

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/mqs/instances/{{instance_id}}/messages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --end_time
    required    string    query    结束时间。Unix毫秒时间戳。
    查询消息偏移量时，为必选参数。
  --start_time
    required    string    query    开始时间。Unix毫秒时间戳。
    查询消息偏移量时，为必选参数。
  --topic
    required    string    query    topic名称。
  --asc
    optional    boolean    query    是否按照时间排序。
  --download
    optional    boolean    query    是否下载。
  --key
    optional    string    query    消息key。
  --limit
    optional    string    query    查询消息的数量。
  --message_id
    optional    string    query    消息ID。
  --message_offset
    optional    string    query    消息偏移量。
    查询消息内容时，为必选参数。
    若start_time、end_time参数不为空，该参数无效。
  --offset
    optional    string    query    查询的偏移量。
  --partition
    optional    string    query    分区。
    查询消息内容时，为必选参数。
    若start_time、end_time参数不为空，该参数无效。
  --tag
    optional    string    query    消息标签。
```

## 请求示例

1. 执行 `hcloud ROMA ShowMqsInstanceMessages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ShowMqsInstanceMessages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "asc": true,
    "download": true,
    "end_time": "value",
    "key": "value",
    "limit": "value",
    "message_id": "value",
    "message_offset": "value",
    "offset": "value",
    "partition": "value",
    "start_time": "value",
    "tag": "value",
    "topic": "value"
  }
}
```

```bash
hcloud ROMA ShowMqsInstanceMessages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  messages.[N].topic
    string    topic名称。
  messages.[N].partition
    integer    消息所在的分区。
  messages.[N].key
    string    消息key。
  messages.[N].value
    string    消息内容。
  messages.[N].size
    integer    消息大小。
  messages.[N].timestamp
    integer    topic名称。
  messages.[N].huge_message
    boolean    大数据标识。
  messages.[N].message_offset
    integer    消息偏移量。
  messages.[N].message_id
    string    消息ID。
  messages.[N].app_id
    string    应用ID。
  messages.[N].tag
    string    消息标签。
  total
    number    消息总数。
  size
    number    返回总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "messages": [
    {
      "app_id": "",
      "huge_message": false,
      "message_id": "",
      "message_offset": 4,
      "partition": 0,
      "size": 21,
      "tag": "",
      "timestamp": 1607598463502,
      "topic": "topic-test",
      "value": "hello world"
    }
  ],
  "size": 1,
  "total": 1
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
