# ImportJob

导入作业

- 云服务：DGC（DGC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/jobs/import`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间id
  --approvers.[N].approverName
    optional    string    body    审批人名称
  --executeUser
    optional    string    body    -
  --jobsParam
    optional    object    body    指定作业参数
  --params
    optional    object    body    公共作业参数
  --path
    optional    string    body    -
  --resources.[N].name
    optional    string    body    资源名
  --resources.[N].replace
    optional    string    body    替换后的资源名
  --resources.[N].type
    optional    string    body    资源类型
  --sameNamePolicy
    optional    string    body    -
  --targetStatus
    optional    string    body    在开启审批开关后，需要填写该字段。表示创建作业的目标状态，有三种状态：SAVED、SUBMITTED和PRODUCTION，分别表示作业创建后是保存态，提交态，生产态
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DGC ImportJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DGC ImportJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "approvers": [
      {
        "approverName": "string"
      }
    ],
    "executeUser": "string",
    "jobsParam": {},
    "params": {},
    "path": "string",
    "resources": [
      {
        "name": "string",
        "replace": "string",
        "type": "DWS_CONNECTION"
      }
    ],
    "sameNamePolicy": "SKIP",
    "targetStatus": "SAVED"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DGC ImportJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  taskId
    string    任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
