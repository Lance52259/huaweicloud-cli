# DownloadCompareResultFile

下载对比任务结果文件。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/jobs/{{job_id}}/compare/result/file`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Region
    optional    string    header    区域ID，例如：cn-north-4。
  --X-Language
    optional    string    header    请求语言类型。
  --job_id
    required    string    path    任务ID。
  --compare_job_id
    optional    string    query    对比任务的ID，内容对比、抽样对比、行数对比场景必填。
  --compare_type
    optional    string    query    对比任务类型：
    - contents： 内容对比。
    - lines：行数对比。
    - random：抽样对比。
    - objects_comparison：对象对比。
    - repair_data：数据修复。
  --compare_type
    required    string    body    对比任务类型：
    - contents： 内容对比。
    - lines：行数对比。
    - random：抽样对比。
    - objects_comparison：对象对比。
    - repair_data：数据修复。
  --compare_job_id
    optional    string    body    对比任务的ID，内容对比、抽样对比、行数对比场景必填。
  --time_zone
    optional    string    body    时区，如GMT+08:00，用于生成当前时间标识，拼接到文件名称中。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS DownloadCompareResultFile/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS DownloadCompareResultFile/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "compare_job_id": "string",
    "compare_type": "string",
    "time_zone": "string"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "compare_job_id": "value",
    "compare_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS DownloadCompareResultFile/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
        -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
""
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Task not found. Check the task ID."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
