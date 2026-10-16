# ListSimAlgorithmImages

A DRF ViewSet for algorithm image.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/sim/pm/algorithm-images`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --algorithm
    optional    integer    query    -
  --algorithm_id
    optional    integer    query    算法
  --limit
    optional    integer    query    Number of results to return per page.
  --offset
    optional    integer    query    The initial index from which to return the results.
  --ordering
    optional    string    query    Which field to use when ordering the results.
  --search
    optional    string    query    A search term.
  --status
    optional    integer    query    镜像状态
    
    * `0` - Success
    * `1` - Pending
    * `2` - Type Error
    * `3` - Not Found
    * `4` - Download Fail
    * `5` - Build Fail
    * `32` - Unknown
    * `100` - Init
    * `101` - Init Failed
    * `200` - To Push
    * `201` - Uploading
  --type
    optional    string    query    镜像类型
    
    * `build` - Build
    * `upload` - Upload
  --version
    optional    string    query    -
```

## 请求示例

1. 执行 `hcloud Octopus ListSimAlgorithmImages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus ListSimAlgorithmImages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "algorithm": 1,
    "algorithm_id": 1,
    "limit": 1,
    "offset": 1,
    "ordering": "value",
    "search": "value",
    "status": 1,
    "type": "value",
    "version": "value"
  }
}
```

```bash
hcloud Octopus ListSimAlgorithmImages --cli-profile=profileName --cli-jsonInput=request.json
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
  results.algorithm
    string    算法
  results.created_at
    number    -
  results.id
    integer    -
  results.type
    object    镜像类型
    
    * `build` - Build
    * `upload` - Upload
  results.updated_at
    number    -
  results.url
    string    -
  results.version
    string    镜像版本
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
      "algorithm": "string",
      "created_at": 0,
      "id": 0,
      "type": {},
      "updated_at": 0,
      "url": "string",
      "version": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
