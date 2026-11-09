# ShowSimAlgorithm

A DRF ViewSet for algorithm.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/sim/pm/algorithms/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    integer    path    A unique integer value identifying this algorithm.
```

## 请求示例

```bash
hcloud Octopus ShowSimAlgorithm --cli-profile=profileName --project_id=value --id=1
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
  compilation.git_url
    string    代码仓库地址
  compilation.git_branch
    string    代码分支
  compilation.git_sha1
    string    commit id
  compilation.compile_command
    string    编译命令
  compilation.compile_workspace
    string    编译目录，须在挂载路径下
  compilation.artifact_paths.[N]
    array<string>    编译产物列表，须在挂载路径下
  compilation.compile_image_status
    integer    * `0` - Success
    * `100` - Init
    * `101` - Init Failed
    * `200` - To Push
    * `201` - Uploading
  compilation.public_key
    string    ssh-key公钥
  build.run_workspace
    string    运行目录
  build.run_image_status
    integer    * `0` - Success
    * `100` - Init
    * `101` - Init Failed
    * `200` - To Push
    * `201` - Uploading
  run.command
    string    运行命令
  run.keyword
    string    算法关键字
  run.cpu
    number    cpu配额
  run.memory
    integer    内存配额
  run.gpu
    integer    gpu配额
  run.pkg_log_dir
    string    日志目录打包路径
  name
    string    名称
  description
    string    描述
  category
    string    * `code` - Code
    * `artifact` - Artifact
    * `image` - Image
  mount_dir
    string    挂载目录，需绝对路径
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "build": {
    "run_image_status": {},
    "run_workspace": "string"
  },
  "category": {},
  "compilation": {
    "artifact_paths": [
      "string"
    ],
    "compile_command": "string",
    "compile_image_status": {},
    "compile_workspace": "string",
    "git_branch": "string",
    "git_sha1": "string",
    "git_url": "string",
    "public_key": "string"
  },
  "created_at": 0,
  "description": "string",
  "id": 0,
  "mount_dir": "string",
  "name": "string",
  "run": {
    "command": "string",
    "cpu": 0,
    "gpu": 0,
    "keyword": "string",
    "memory": 0,
    "pkg_log_dir": "string"
  },
  "updated_at": 0,
  "url": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
