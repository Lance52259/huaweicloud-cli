# ShowNodeMetrics

Query

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/metrics/{{node_id}}/query`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --node_id
    required    string    path    节点ID
  --end_time
    required    integer    body    结束时间，Unix timestamp，单位：毫秒
  --metric_names.[N]
    required    array<string>    body    CES指标名列表
  --start_time
    required    integer    body    开始时间，Unix timestamp，单位：毫秒
  --node_id
    optional    string    body    节点ID
```

## 请求示例

1. 执行 `hcloud DAS ShowNodeMetrics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowNodeMetrics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_time": 1,
    "metric_names": [
      {}
    ],
    "node_id": "value",
    "start_time": 1
  },
  "path": {
    "node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ShowNodeMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metrics.[N].instance_id
    string    实例ID
  metrics.[N].node_id
    string    节点ID
  metrics.[N].series.[N]
    array<number>    指标
  metrics.[N].timestamps.[N]
    array<integer>    时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "metrics": [
    {
      "instance_id": "string",
      "node_id": "string",
      "series": [
        0
      ],
      "timestamps": [
        0
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
