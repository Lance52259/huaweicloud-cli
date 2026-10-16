# UpdateSimAlgorithmImages

A DRF ViewSet for algorithm image.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`PATCH /v2/{{project_id}}/sim/pm/algorithm-images/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    integer    path    A unique integer value identifying this alg image.
  --command
    optional    string    body    运行命令
  --created_at
    optional    number    body    -
  --id
    optional    integer    body    -
  --keyword
    optional    string    body    算法关键字
  --pkg_log_dir
    optional    string    body    目录打包路径
  --updated_at
    optional    number    body    -
  --url
    optional    string    body    -
  --workspace
    optional    string    body    运行目录，构建类型需要
```

## 请求示例

1. 执行 `hcloud Octopus UpdateSimAlgorithmImages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus UpdateSimAlgorithmImages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "command": "value",
    "created_at": 1,
    "id": 1,
    "keyword": "value",
    "pkg_log_dir": "value",
    "updated_at": 1,
    "url": "value",
    "workspace": "value"
  },
  "path": {
    "id": 1,
    "project_id": "value"
  }
}
```

```bash
hcloud Octopus UpdateSimAlgorithmImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  command
    string    运行命令
  created_at
    number    -
  id
    integer    -
  keyword
    string    算法关键字
  pkg_log_dir
    string    目录打包路径
  updated_at
    number    -
  url
    string    -
  workspace
    string    运行目录，构建类型需要
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "command": "string",
  "created_at": 0,
  "id": 0,
  "keyword": "string",
  "pkg_log_dir": "string",
  "updated_at": 0,
  "url": "string",
  "workspace": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
