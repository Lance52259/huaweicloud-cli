# ListSimExtensions

A DRF ViewSet for Extensions.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/sim/pm/extensions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    Number of results to return per page.default_limit = 10.
  --offset
    optional    integer    query    A page number within the paginated result set.
  --ordering
    optional    string    query    Which field to use when ordering the results.
  --search
    optional    string    query    A search term.
```

## 请求示例

1. 执行 `hcloud Octopus ListSimExtensions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus ListSimExtensions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "ordering": "value",
    "search": "value"
  }
}
```

```bash
hcloud Octopus ListSimExtensions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    -
  next
    string    -
  previous
    string    -
  results
    array    -
  results.created_at
    number    -
  results.filename
    string    文件名称
  results.id
    integer    -
  results.mount_path
    string    加载路径
  results.name
    string    名称
  results.status
    integer    -
  results.updated_at
    number    -
  results.url
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "next": "string",
  "previous": "string",
  "results": [
    {
      "created_at": 0,
      "filename": "string",
      "id": 0,
      "mount_path": "string",
      "name": "string",
      "status": 0,
      "updated_at": 0,
      "url": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
