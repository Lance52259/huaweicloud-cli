# CreateSimAlgorithmImages

A DRF ViewSet for algorithm image.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/sim/pm/algorithm-images`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --algorithm
    required    string    body    算法
  --command
    required    string    body    运行命令
  --created_at
    required    number    body    -
  --id
    required    integer    body    -
  --keyword
    required    string    body    算法关键字
  --type
    required    string    body    镜像类型
    
    * `build` - Build
    * `upload` - Upload
  --updated_at
    required    number    body    -
  --url
    required    string    body    -
  --version
    required    string    body    镜像版本
  --workspace
    required    string    body    运行目录，构建类型需要
```

## 请求示例

1. 执行 `hcloud Octopus CreateSimAlgorithmImages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus CreateSimAlgorithmImages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "algorithm": "value",
    "command": "value",
    "created_at": 1,
    "id": 1,
    "keyword": "value",
    "type": "value",
    "updated_at": 1,
    "url": "value",
    "version": "value",
    "workspace": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Octopus CreateSimAlgorithmImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  algorithm
    string    算法
  command
    string    运行命令
  created_at
    number    -
  id
    integer    -
  keyword
    string    算法关键字
  type
    object    镜像类型
    
    * `build` - Build
    * `upload` - Upload
  updated_at
    number    -
  url
    string    -
  version
    string    镜像版本
  workspace
    string    运行目录，构建类型需要
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "algorithm": "string",
  "command": "string",
  "created_at": 0,
  "id": 0,
  "keyword": "string",
  "type": {},
  "updated_at": 0,
  "url": "string",
  "version": "string",
  "workspace": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
