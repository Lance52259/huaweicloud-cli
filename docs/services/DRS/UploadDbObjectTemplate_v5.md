# UploadDbObjectTemplate

对象选择（文件导入 - 模板上传）。

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/jobs/{{job_id}}/db-object/template`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud DRS UploadDbObjectTemplate/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS UploadDbObjectTemplate/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

```bash
hcloud DRS UploadDbObjectTemplate/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
