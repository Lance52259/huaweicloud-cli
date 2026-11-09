# CreateSimBatches

A DRF ViewSet for Batch.

- 云服务：Octopus（Octopus）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/sim/pm/batches`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --batch_config
    required    string    body    关联batch配置
  --name
    required    string    body    名称
  --algorithm_image
    optional    string    body    关联算法镜像，如果任务配置了算法，该字段必填
  --description
    optional    string    body    文本描述
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Octopus CreateSimBatches --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Octopus CreateSimBatches --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "algorithm_image": "string",
    "batch_config": "string",
    "description": "string",
    "name": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Octopus CreateSimBatches --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  url
    string    -
  id
    integer    -
  created_at
    number    -
  updated_at
    number    -
  passing_score
    integer    融合评测通过分数
  algorithm_name
    string    关联算法名称
  algorithm_image
    string    关联算法镜像
  algorithm_image_version
    string    关联算法镜像版本
  started_at
    number    任务开始时间
  ended_at
    number    任务结束时间
  success
    integer    子任务成功数量
  fail
    integer    子任务失败数量
  simulation_size
    integer    子任务数量
  status
    integer    任务状态
  name
    string    名称
  description
    string    文本描述
  user_id
    string    用户id
  designated_simulation_ids.[N]
    array<integer>    用户指定重跑子任务ids
  batch_config
    string    关联batch配置
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "algorithm_image": "string",
  "algorithm_image_version": "string",
  "algorithm_name": "string",
  "batch_config": "string",
  "created_at": 0,
  "description": "string",
  "designated_simulation_ids": [
    0
  ],
  "ended_at": 0,
  "fail": 0,
  "id": 0,
  "name": "string",
  "passing_score": 0,
  "simulation_size": 0,
  "started_at": 0,
  "status": 0,
  "success": 0,
  "updated_at": 0,
  "url": "string",
  "user_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
