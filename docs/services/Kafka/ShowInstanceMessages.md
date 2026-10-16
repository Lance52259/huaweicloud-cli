# ShowInstanceMessages

Kafka实例支持两种消息查询方式，具体查询范围及结果如下：
- 按创建时间查询：若已知消息的创建时间段，可通过该方式查询，将返回消息列表及对应偏移量，但不包含消息具体内容。
- 按偏移量查询：若已知目标消息所属Topic的分区及具体偏移量，可通过该方式查询，将返回消息列表及完整的消息内容。

- 云服务：Kafka（Kafka）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/messages`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释**：
    实例ID。获取方法如下：调用“查询所有实例列表”接口，从响应体中获取实例ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --topic
    required    string    query    **参数解释**：
    Topic名称。
    **约束限制**：
    Topic名称必须以字母开头且只支持大小写字母、中横线、下划线以及数字。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --asc
    optional    boolean    query    **参数解释**：
    是否按照时间排序。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：按照时间排序。
    - false：不按照时间排序。
    **默认取值**：
    不涉及。
  --download
    optional    boolean    query    **参数解释**：
    是否下载消息到本地。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：下载。
    - false：不下载。
    **默认取值**：
    不涉及。
  --end_time
    optional    string    query    **参数解释**：
    结束时间。
    
    Unix毫秒时间戳。
    
    **约束限制**：
    按创建时间查询时，为必选参数。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --exclude
    optional    string    query    **参数解释**：
    设置消息正文中需要排除的关键词，查询结果为不包含此关键词的消息。
    **约束限制**：
    多个关键字用%2C隔开，%2C是“,”的URL编码形式。
    **取值范围**：
    include与exclude的关键词总数不得超过20个。
    **默认取值**：
    不涉及。
  --include
    optional    string    query    **参数解释**：
    设置消息正文中包含的关键词，查询结果为包含此关键词的消息。
    **约束限制**：
    多个关键字用%2C隔开，%2C是“,”的URL编码形式。
    **取值范围**：
    include与exclude的关键词总数不得超过20个。
    **默认取值**：
    不涉及。
  --key
    optional    string    query    **参数解释**：
    设置消息的KEY，查询结果为包含KEY的所有消息。
    **约束限制**：
    由于查询资源和性能限制，最大搜索10000条消息且所有消息总大小不超过200MB，最多返回包含KEY的前10条消息。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --keyword
    optional    string    query    **参数解释**：
    设置查询消息的关键词。
    **约束限制**：
    不涉及。
    **取值范围**：
    0~50字符。
    **默认取值**：
    不涉及。
  --limit
    optional    string    query    **参数解释**：
    每一页显示的消息数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --message_offset
    optional    string    query    **参数解释**：
    消息偏移量。
    **约束限制**：
    按偏移量查询时，为必选参数。
    
    若start_time、end_time参数不为空，该参数无效。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --offset
    optional    string    query    **参数解释**：
    页数。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --partition
    optional    string    query    **参数解释**：
    分区。
    **约束限制**：
    按偏移量查询时，为必选参数。
    
    若start_time、end_time参数不为空，该参数无效。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --start_time
    optional    string    query    **参数解释**：
    开始时间。
    
    Unix毫秒时间戳。
    
    **约束限制**：
    按创建时间查询时，为必选参数。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud Kafka ShowInstanceMessages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Kafka ShowInstanceMessages --skeleton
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
    "exclude": "value",
    "include": "value",
    "key": "value",
    "keyword": "value",
    "limit": "value",
    "message_offset": "value",
    "offset": "value",
    "partition": "value",
    "start_time": "value",
    "topic": "value"
  }
}
```

```bash
hcloud Kafka ShowInstanceMessages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  messages.[N].topic
    string    **参数解释**：
    Topic名称。
    **取值范围**：
    不涉及。
  messages.[N].partition
    integer    **参数解释**：
    消息所在的分区。
    **取值范围**：
    不涉及。
  messages.[N].key
    string    **参数解释**：
    消息key。
    **取值范围**：
    不涉及。
  messages.[N].value
    string    **参数解释**：
    消息内容。
    **取值范围**：
    不涉及。
  messages.[N].size
    integer    **参数解释**：
    消息大小。
    **取值范围**：
    不涉及。
  messages.[N].timestamp
    integer    **参数解释**：
    生产消息的时间。 格式为Unix时间戳。单位为毫秒。
    **取值范围**：
    不涉及。
  messages.[N].huge_message
    boolean    **参数解释**：
    大数据标识。
    **取值范围**：
    不涉及。
  messages.[N].message_offset
    integer    **参数解释**：
    消息偏移量。
    **取值范围**：
    不涉及。
  messages.[N].message_id
    string    **参数解释**：
    消息ID。
    **取值范围**：
    不涉及。
  messages.[N].app_id
    string    **参数解释**：
    应用ID。
    **取值范围**：
    不涉及。
  messages.[N].tag
    string    **参数解释**：
    消息标签。
    **取值范围**：
    不涉及。
  total
    integer    **参数解释**：
    消息总条数。
    **取值范围**：
    不涉及。
  size
    integer    **参数解释**：
    每页消息条数。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "messages": [
    {
      "app_id": "",
      "huge_message": false,
      "key": "test",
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
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
