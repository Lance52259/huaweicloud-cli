# CreateSearchAnalysis

执行分析

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/search/analysis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace_id
    required    string    path    工作空间ID
  --dataspace_id
    required    string    body    数据空间ID
  --from
    required    integer    body    查询开始时间点
  --limit
    required    integer    body    查询返回的原始日志条数，最大值为500
  --offset
    required    integer    body    查询偏移值
  --pipe_id
    required    string    body    数据管道ID
  --query
    required    string    body    查询语句
  --query_type
    required    string    body    查询类型：SQL, CBSL.
  --to
    required    integer    body    查询结束时间点
```

## 请求示例

1. 执行 `hcloud SecMaster CreateSearchAnalysis/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster CreateSearchAnalysis/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dataspace_id": "value",
    "from": 1,
    "limit": 1,
    "offset": 1,
    "pipe_id": "value",
    "query": "value",
    "query_type": "value",
    "to": 1
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud SecMaster CreateSearchAnalysis/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  datarows.[N].[N]
    array<string>    数据行，按照字段类型列表顺序排列
  schema.[N].alias
    string    字段别名
  schema.[N].name
    string    字段名称
  schema.[N].type
    string    字段类型；可选值：boolean、byte、short、integer、long、float、half_float、scaled_float、double、keyword、text、date、ip、binary、object、nested
  size
    integer    返回的统计分析结果条数
  total
    integer    统计分析结果总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
