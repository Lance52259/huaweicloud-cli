# UpdateSimAlgorithmImages

A DRF ViewSet for algorithm image.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`PATCH /v2/{{project_id}}/sim/pm/algorithm-images/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Octopus UpdateSimAlgorithmImages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus UpdateSimAlgorithmImages --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "command": "string",
    "created_at": 0,
    "id": 0,
    "keyword": "string",
    "pkg_log_dir": "string",
    "updated_at": 0,
    "url": "string",
    "workspace": "string"
  },
  "path": {
    "id": 1,
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Octopus UpdateSimAlgorithmImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  url
    string    -
  id
    integer    -
  created_at
    number    -
  updated_at
    number    -
  command
    string    运行命令
  workspace
    string    运行目录，构建类型需要
  keyword
    string    算法关键字
  pkg_log_dir
    string    目录打包路径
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
