# ResizeEngine

变更微服务引擎规格。

- 云服务：CSE（CSE）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/enginemgr/engines/{{engine_id}}/resize`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Enterprise-Project-ID
    optional    string    header    如果不带则默认企业项目为"default"，ID为"0"
  --engine_id
    required    string    path    引擎id
  --flavor
    required    string    body    变更的规格
  --inputs.{*}
    optional    string    body    变更的配置，覆盖组件bp的input参数
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CSE ResizeEngine --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSE ResizeEngine --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "flavor": "string",
    "inputs": {
      "{*}": "value"
    }
  },
  "path": {
    "engine_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSE ResizeEngine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    引擎id
  name
    string    引擎名字
  job_id
    integer    jobID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "string",
  "job_id": 0,
  "name": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
