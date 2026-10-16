# CreateRedislog

采集Redis运行日志。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/redislog`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --log_type
    required    string    query    返回日志的类型，当前仅支持Redis运行日志，类型为run
  --query_time
    optional    integer    query    日期偏移量，表示从过去的n天开始查询，例如：传入0则表示查询今天的日志，传入7则表示查询过去7天的日志。当前支持0，1，3，7。
  --replication_id
    optional    string    query    副本ID，可以从分片与副本中查询对应节点的副本ID
```

## 请求示例

1. 执行 `hcloud DCS CreateRedislog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS CreateRedislog --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "log_type": "value",
    "query_time": 1,
    "replication_id": "value"
  }
}
```

```bash
hcloud DCS CreateRedislog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4800",
  "error_msg": "Invalid logType."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
