# BatchStopFlinkJobs

批量停止正在运行的Flink作业。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/streaming/jobs/stop`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_ids.[N]
    required    array<integer>    body    -
  --trigger_savepoint
    optional    boolean    body    在停止作业之前，用户可以选择是否对作业创建保存点，保存作业的状态信息。类型为boolean。
    
    当triggerSavePoint为true时，表示创建保存点。
    当triggerSavePoint为false时，表示不创建保存点。默认为false。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI BatchStopFlinkJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI BatchStopFlinkJobs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "job_ids": [
      {}
    ],
    "trigger_savepoint": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI BatchStopFlinkJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].is_success
    string    执行请求是否成功。“true”表示请求执行成功。
  [N].message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "is_success": "true",
    "message": "作业停止请求下发成功"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
