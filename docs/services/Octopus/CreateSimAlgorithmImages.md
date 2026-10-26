# CreateSimAlgorithmImages

A DRF ViewSet for algorithm image.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/sim/pm/algorithm-images`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Octopus CreateSimAlgorithmImages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus CreateSimAlgorithmImages --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Octopus CreateSimAlgorithmImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
