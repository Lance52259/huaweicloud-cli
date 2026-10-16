# CreateConsumerGroup

创建消费组

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/groups/{{group_id}}/streams/{{stream_id}}/consumer-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --consumer_group_name
    required    string    body    创建的消费组名
  --create_time
    optional    integer    body    创建时间
  --log_group_id
    optional    string    body    日志组ID
  --log_stream_id
    optional    string    body    日志流ID
  --project_id
    optional    string    body    项目ID
  --timeout
    optional    integer    body    超时时间，单位秒
```

## 请求示例

1. 执行 `hcloud LTS CreateConsumerGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS CreateConsumerGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "consumer_group_name": "value",
    "create_time": 1,
    "log_group_id": "value",
    "log_stream_id": "value",
    "project_id": "value",
    "timeout": 1
  },
  "path": {
    "group_id": "value",
    "project_id": "value",
    "stream_id": "value"
  }
}
```

```bash
hcloud LTS CreateConsumerGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "consumer_group_name": "test-2",
  "create_time": 1718847791023,
  "log_group_id": "0b1dbc7d-c0ee-4260-a3f6-0f4ed101f773",
  "log_stream_id": "37183f21-43f4-4ea1-a6f5-8f3d6e963eaa",
  "project_id": "2a473356cca5487f8373be891bffc1cf",
  "timeout": 300
}
```
### 错误响应示例（HTTP 400）

```json
{
  "message": {
    "code": "LTS.2450",
    "details": "Failed to create consumer group, the number of consumer groups exceeds the quota"
  }
}
```
### 错误响应示例（HTTP 403）

```json
{
  "message": {
    "code": "LTS.2448",
    "details": "Failed to create consumer group"
  }
}
```
### 错误响应示例（HTTP 500）

```json
{
  "message": {
    "code": "LTS.2448",
    "details": "Failed to create consumer group"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
