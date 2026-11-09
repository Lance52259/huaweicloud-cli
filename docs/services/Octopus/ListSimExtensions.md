# ListSimExtensions

A DRF ViewSet for Extensions.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/sim/pm/extensions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Octopus ListSimExtensions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus ListSimExtensions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Octopus ListSimExtensions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    -
  next
    string    -
  previous
    string    -
  results.[N].url
    string    -
  results.[N].id
    integer    -
  results.[N].created_at
    number    -
  results.[N].updated_at
    number    -
  results.[N].status
    integer    -
  results.[N].name
    string    名称
  results.[N].filename
    string    文件名称
  results.[N].mount_path
    string    加载路径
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
