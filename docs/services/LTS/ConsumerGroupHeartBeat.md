# ConsumerGroupHeartBeat

消费者发送心跳到服务端

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/groups/{{group_id}}/streams/{{stream_id}}/consumer-groups/{{consumer_group_name}}/heartbeat`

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
    required    string    query    消费者名称
  --[N]
    required    array<string>    body    -
```

## 请求示例

1. 执行 `hcloud LTS ConsumerGroupHeartBeat --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS ConsumerGroupHeartBeat --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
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
hcloud LTS ConsumerGroupHeartBeat --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  "lts-1",
  "lts-2"
]
```
### 错误响应示例（HTTP 400）

```json
{
  "message": {
    "code": "LTS.2449",
    "details": "heart beat failed."
  }
}
```
### 错误响应示例（HTTP 403）

```json
{
  "message": {
    "code": "LTS.2448",
    "details": "heart beat failed."
  }
}
```
### 错误响应示例（HTTP 404）

```json
{
  "message": {
    "code": "LTS.2463",
    "details": "Consumer group does not exist or retrieval failed."
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
