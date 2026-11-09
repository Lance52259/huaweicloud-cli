# UpdateFlinkSqlJobTemplate

对DLI服务中已有的Flink作业模板进行更新。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/streaming/job-templates/{{template_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template_id
    required    integer    path    -
  --desc
    optional    string    body    模板描述，长度限制：0-2048个字符。
  --name
    optional    string    body    模板名称，长度限制：0-57个字符。
  --sql_body
    optional    string    body    Stream SQL语句，至少包含source，query，sink三个部分，长度限制：0-1024*1024个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI UpdateFlinkSqlJobTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI UpdateFlinkSqlJobTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "desc": "快速上手示例",
    "name": "simple_stream_sql",
    "sql_body": "select * from source_table"
  },
  "path": {
    "project_id": "value",
    "template_id": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI UpdateFlinkSqlJobTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": "true",
  "message": "更新模板成功"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.1205",
  "error_msg": "待更新的模板不存在请选择已存在的模板"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
