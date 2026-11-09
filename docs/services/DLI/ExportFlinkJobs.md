# ExportFlinkJobs

通过POST方式，导出flink作业，请求体为JSON格式。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/streaming/jobs/export`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --is_selected
    required    boolean    body    是否导出指定的作业。
  --obs_dir
    required    string    body    导出作业文件的OBS保存路径。
  --job_selected.[N]
    optional    array<integer>    body    当is_selected=true时，该参数是待导出作业的作业ID集合。当is_selected=true时，此参数必填。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI ExportFlinkJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ExportFlinkJobs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "is_selected": true,
    "job_selected": [
      {}
    ],
    "obs_dir": "obs-test"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI ExportFlinkJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    string    执行请求是否成功。“true”表示请求执行成功。
  message
    string    消息内容
  zip_file.[N]
    array<string>    OBS上导出作业zip文件名。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "导出作业成功",
  "zip_files": [
    "obs-test/aggregate_1582677879475.zip"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.29001",
  "error_msg": "Failed for parse obs path"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
