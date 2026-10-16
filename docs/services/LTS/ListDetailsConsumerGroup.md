# ListDetailsConsumerGroup

查询消费组详情

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`GET /v1.0/{{project_id}}/groups/{{group_id}}/streams/{{stream_id}}/consumer-groups/{{consumer_group_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --consumer_group_name
    required    string    path    消费组名称
  --group_id
    required    string    path    日志组ID，获取方式请参见：获取项目ID，获取账号ID，日志组ID、日志流ID。
    缺省值：None
    最小长度：36
    最大长度：36
  --stream_id
    required    string    path    日志流ID，获取方式请参见：获取项目ID，获取账号ID，日志组ID、日志流ID
    缺省值：None
    最小长度：36
    最大长度：36
```

## 请求示例

```bash
hcloud LTS ListDetailsConsumerGroup --cli-profile=profileName --project_id=value --consumer_group_name=value --group_id=value --stream_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "checkpoint": 1718863200000000500,
    "consumer_group_name": "test-1",
    "consumer_name": "51b9edf9-8854-490d-bbbf-2f9f3815d0cd",
    "project_id": "2a473356cca5487f8373be891bffc1cf",
    "shard_id": "lts-1",
    "update_time": 1718866370187
  }
]
```
### 错误响应示例（HTTP 404）

```json
{
  "message": {
    "code": "LTS.2452",
    "details": "Failed to fetch consumer group"
  }
}
```
### 错误响应示例（HTTP 500）

```json
{
  "message": {
    "code": "LTS.2452",
    "details": "Failed to fetch consumer group"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
