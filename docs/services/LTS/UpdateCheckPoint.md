# UpdateCheckPoint

更新消费组位点

- 云服务：LTS（LTS）
- 接口版本：v2
- 请求方式：`POST /v1.0/{{project_id}}/groups/{{group_id}}/streams/{{stream_id}}/consumer-groups/{{consumer_group_name}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud LTS UpdateCheckPoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LTS UpdateCheckPoint --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "checkpoint": 100000,
    "shard_id": "lts-1"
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LTS UpdateCheckPoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
