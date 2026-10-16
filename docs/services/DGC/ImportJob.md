# ImportJob

导入作业

- 云服务：DGC（DGC）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/jobs/import`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud DGC ImportJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DGC ImportJob --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "approvers": [
      {
        "approverName": "value"
      }
    ],
    "executeUser": "value",
    "jobsParam": "value",
    "params": "value",
    "path": "value",
    "resources": [
      {
        "name": "value",
        "replace": "value",
        "type": "value"
      }
    ],
    "sameNamePolicy": "value",
    "targetStatus": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DGC ImportJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
