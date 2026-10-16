# ListAnalysisResult

获取分析结果

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/query-analysis-result`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --action
    required    string    body    动作（relatedSqlAnalysis/slowSqlAnalysis）
  --datastore_type
    required    string    body    数据库引擎类型
  --end_time
    required    integer    body    结束时间（Unix timestamp），单位：毫秒
  --start_time
    required    integer    body    开始时间（Unix timestamp），单位：毫秒
  --metrics.[N]
    optional    array<string>    body    CES指标
  --node_id
    optional    string    body    节点ID
```

## 请求示例

1. 执行 `hcloud DAS ListAnalysisResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListAnalysisResult --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "datastore_type": "value",
    "end_time": 1,
    "metrics": [
      {}
    ],
    "node_id": "value",
    "start_time": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ListAnalysisResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    是否成功
  risk
    boolean    是否有风险
  data
    object    分析数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": null,
  "risk": false,
  "success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
