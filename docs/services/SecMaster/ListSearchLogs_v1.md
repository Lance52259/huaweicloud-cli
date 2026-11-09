# ListSearchLogs

获取检索数据

- 云服务：SecMaster（SecMaster）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/workspaces/{{workspace_id}}/siem/search/logs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --sort
    required    string    body    是否按时间排序返回；可选值：asc(升序)、desc(降序)，默认为 desc
  --to
    required    integer    body    查询结束时间点
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SecMaster ListSearchLogs/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SecMaster ListSearchLogs/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "dataspace_id": "string",
    "from": 0,
    "limit": 0,
    "offset": 0,
    "pipe_id": "string",
    "query": "string",
    "sort": "desc",
    "to": 0
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SecMaster ListSearchLogs/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  analysis_results.datarows.[N].[N]
    array<string>    数据行，按照字段类型列表顺序排列
  analysis_results.schema.[N].alias
    string    字段别名
  analysis_results.schema.[N].name
    string    字段名称
  analysis_results.schema.[N].type
    string    字段类型；可选值：boolean、byte、short、integer、long、float、half_float、scaled_float、double、keyword、text、date、ip、binary、object、nested
  analysis_results.size
    integer    返回的统计分析结果条数
  analysis_results.total
    integer    统计分析结果总数
  count
    integer    查询结果的条数
  results.[N].data_source
    object    原始日志内容
  results.[N].timestamp
    integer    数据接收时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "analysis_results": {
    "datarows": [
      [
        1,
        null
      ],
      [
        2,
        "value"
      ]
    ],
    "schema": [
      {
        "alias": "key_alias1",
        "name": "key1",
        "type": "long"
      },
      {
        "name": "key2",
        "type": "string"
      }
    ],
    "size": 10,
    "total": 100
  },
  "count": 1,
  "results": [
    {
      "data_source": {
        "key1": -1,
        "key2": 1.2,
        "key3": {
          "key4": true,
          "key5": "value5"
        }
      },
      "timestamp": 1584883694354
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
