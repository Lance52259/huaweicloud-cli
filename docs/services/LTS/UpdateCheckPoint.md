# UpdateCheckPoint

更新消费组位点

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/groups/{{group_id}}/streams/{{stream_id}}/consumer-groups/{{consumer_group_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --consumer_group_name
    required    string    path    消费组名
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
  --consumer_name
    required    string    query    消费者名
  --[N].checkpoint
    required    integer    body    游标值
  --[N].shard_id
    required    string    body    日志Shard ID
```

## 请求示例

1. 执行 `hcloud LTS UpdateCheckPoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS UpdateCheckPoint --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "checkpoint": 1,
    "shard_id": "value"
  },
  "path": {
    "consumer_group_name": "value",
    "group_id": "value",
    "project_id": "value",
    "stream_id": "value"
  },
  "query": {
    "consumer_name": "value"
  }
}
```

```bash
hcloud LTS UpdateCheckPoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "errorCode": "SVCSTG.ALS.200200",
  "errorMessage": "update consumer checkpoints success"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "message": {
    "code": "LTS.2453",
    "details": "Failed to update checkpoints"
  }
}
```
### 错误响应示例（HTTP 500）

```json
{
  "message": {
    "code": "LTS.2453",
    "details": "Failed to update checkpoints"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
