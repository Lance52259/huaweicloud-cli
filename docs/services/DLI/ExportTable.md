# ExportTable

该API用于将SQL语句的查询结果导出到OBS对象存储中，只支持导出“QUERY”类型作业的查询结果。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/jobs/export-table`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --compress
    required    string    body    导出数据的压缩方法。目前支持gzip、bzip2、deflate压缩方式；若不希望压缩，则输入none。
  --data_path
    required    string    body    导出数据的储存路径（当前仅支持将数据存储在OBS上，且OBS路径须以s3a开头）。另外，“export_mode”配置为“errorifexists”时，该路径下的文件夹须不存在，如请求样例中的“test”文件夹。
  --data_type
    required    string    body    导出数据的类型（当前仅支持csv格式数据）。
  --database_name
    required    string    body    被导出数据的表所在的数据库名称。
  --table_name
    required    string    body    被导出数据的表名称。
  --export_mode
    optional    string    body    导出模式，目前支持“ErrorIfExists”，“Overwrite”，不指定“export_mode”则默认为“ErrorIfExists”。
    
    “ErrorIfExists”：存在即报错。指定的导出目录必须不存在，如果指定目录已经存在，系统将返回错误信息，无法执行导出操作。
    “Overwrite”：覆盖。在指定目录下新建文件，会删除已有文件。
  --queue_name
    optional    string    body    指定执行该任务的队列。若不指定队列，将采用default队列执行操作。
  --with_column_header
    optional    boolean    body    导出csv格式数据时，是否导出列名。
    
    设置为“true”，表示导出列名。
    设置为“false”，表示不导出列名。
    若为空，默认为“false”。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI ExportTable --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ExportTable --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "compress": "gzip",
    "data_path": "s3a://home/data1/DLI/test",
    "data_type": "cvs",
    "database_name": "db2",
    "export_mode": "Overwrite",
    "queue_name": "queue1",
    "table_name": "day1.cvs",
    "with_column_header": true
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI ExportTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    请求发送是否成功。“true”表示请求发送成功。
  job_id
    string    此SQL将生成并提交一个新的作业，返回作业ID。用户可以使用作业ID来查询作业状态和获取作业结果。
  job_mode
    string    作业执行方式，是同步还是异步执行
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "job_id": "6b29eb77-4c16-4e74-838a-2cf7959e9202",
  "job_mode": "string",
  "message": "import data to table t2 started"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
