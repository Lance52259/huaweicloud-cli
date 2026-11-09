# CopyJob

DRS支持通过克隆功能，快速复制现有同步任务的配置。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/jobs/clone`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    body    被克隆任务ID。
  --name
    required    string    body    克隆任务名称。名称在4位到50位之间，必须以字母开头，可以包含字母、数字、中划线或下划线，不能包含其他特殊字符，任务名称不能重复。
  --task_version
    optional    string    body    任务版本号，新UX任务为2.0。默认为空，即克隆老任务。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS CopyJob/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS CopyJob/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "job_id": "5d31bf53-1f58-4576-bb90-a0b56d4jb201",
    "name": "DRS-8733-copy",
    "task_version": 2
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS CopyJob/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    任务ID。
  name
    string    任务名称。
  status
    string    任务状态。
  create_time
    string    任务创建时间。
  is_clone_job
    string    是否为克隆任务。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "create_time": "2022-11-07T16:15:18Z",
  "id": "c7debc9c-8e09-4a5d-8dd6-cc44f78jb20r",
  "is_clone_job": true,
  "name": "DRS-1234",
  "status": "CREATING"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000001",
  "error_msg": "Failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
