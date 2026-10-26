# UploadDbObjectTemplate

对象选择（文件导入 - 模板上传）。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/jobs/{{job_id}}/db-object/template`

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
    required    string    path    任务ID。
  --file_import_db_level
    optional    string    query    文件模板支持数据同步级别，不填默认为table表级。
    - database：库级
    - table：表级
    - column：列级
    - partition：partition分区级导入
    - compare_key：对比场景下指定分片键导入
  --file_import_mapping_type
    optional    string    query    导入文件模板的映射场景，取值：
    - table_mapping：表名映射
    - topic_mapping：topic名映射
  --file
    required    file    formData    待上传的模板文件。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DRS UploadDbObjectTemplate/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS UploadDbObjectTemplate/v5 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "formData": {
    "file": "path/to/file"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "file_import_db_level": "value",
    "file_import_mapping_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DRS UploadDbObjectTemplate/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  send_success
    boolean    是否上传完成。
  process_status
    string    文件解析状态。
    取值：success，failed
  parsed_success_number
    string    解析成功的行数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "send_success": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.10000010",
  "error_msg": "Job does not exist, please check job ID."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
