# CreateSimAlgorithms

A DRF ViewSet for algorithm.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/sim/pm/algorithms`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --category
    required    string    body    算法类型
    
    * `code` - Code
    * `artifact` - Artifact
    * `image` - Image
  --image_repo_id
    required    integer    body    镜像id
  --name
    required    string    body    名称
  --run
    required    object    body    -
  --run.command
    required    string    body    运行命令
  --run.cpu
    required    number    body    cpu配额
  --run.gpu
    required    integer    body    gpu配额
  --run.memory
    required    integer    body    内存配额
  --build
    optional    object    body    -
  --build.run_workspace
    optional    string    body    运行目录
  --compilation
    optional    object    body    -
  --compilation.artifact_paths.[N]
    optional    array<string>    body    编译产物列表，须在挂载路径下
  --compilation.compile_command
    optional    string    body    编译命令
  --compilation.compile_workspace
    optional    string    body    编译目录，须在挂载路径下
  --compilation.git_branch
    optional    string    body    代码分支
  --compilation.git_sha1
    optional    string    body    commit id
  --compilation.git_url
    optional    string    body    代码仓库地址
  --created_at
    optional    number    body    -
  --description
    optional    string    body    描述
  --id
    optional    integer    body    -
  --mount_dir
    optional    string    body    挂载目录，需绝对路径
  --run.keyword
    optional    string    body    算法关键字
  --run.pkg_log_dir
    optional    string    body    日志目录打包路径
  --updated_at
    optional    number    body    -
  --url
    optional    string    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Octopus CreateSimAlgorithms --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus CreateSimAlgorithms --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "build": {
      "run_workspace": "value"
    },
    "category": "value",
    "compilation": {
      "artifact_paths": [
        {}
      ],
      "compile_command": "value",
      "compile_workspace": "value",
      "git_branch": "value",
      "git_sha1": "value",
      "git_url": "value"
    },
    "created_at": 1,
    "description": "value",
    "id": 1,
    "image_repo_id": 1,
    "mount_dir": "value",
    "name": "value",
    "run": {
      "command": "value",
      "cpu": 1,
      "gpu": 1,
      "keyword": "value",
      "memory": 1,
      "pkg_log_dir": "value"
    },
    "updated_at": 1,
    "url": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Octopus CreateSimAlgorithms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  build
    object    -
  build.run_workspace
    string    运行目录
  category
    object    算法类型
    
    * `code` - Code
    * `artifact` - Artifact
    * `image` - Image
  compilation
    object    -
  compilation.artifact_paths
    array    编译产物列表，须在挂载路径下
  compilation.compile_command
    string    编译命令
  compilation.compile_workspace
    string    编译目录，须在挂载路径下
  compilation.git_branch
    string    代码分支
  compilation.git_sha1
    string    commit id
  compilation.git_url
    string    代码仓库地址
  created_at
    number    -
  description
    string    描述
  id
    integer    -
  image_repo_id
    integer    镜像id
  mount_dir
    string    挂载目录，需绝对路径
  name
    string    名称
  run
    object    -
  run.command
    string    运行命令
  run.cpu
    number    cpu配额
  run.gpu
    integer    gpu配额
  run.keyword
    string    算法关键字
  run.memory
    integer    内存配额
  run.pkg_log_dir
    string    日志目录打包路径
  updated_at
    number    -
  url
    string    -
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "build": {
    "run_workspace": "string"
  },
  "category": {},
  "compilation": {
    "artifact_paths": [
      "string"
    ],
    "compile_command": "string",
    "compile_workspace": "string",
    "git_branch": "string",
    "git_sha1": "string",
    "git_url": "string"
  },
  "created_at": 0,
  "description": "string",
  "id": 0,
  "image_repo_id": 0,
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
