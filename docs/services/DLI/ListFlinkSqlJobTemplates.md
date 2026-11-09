# ListFlinkSqlJobTemplates

查询Flink作业模板列表。当前只支持查询用户自定义模板。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/streaming/job-templates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    返回的数据条数。默认为10。
  --name
    optional    string    query    模板名字
  --offset
    optional    integer    query    作业偏移量。
  --order
    optional    string    query    查询结果排序，升序asc和降序desc两种可选，默认降序。
  --tags
    optional    string    query    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI ListFlinkSqlJobTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI ListFlinkSqlJobTemplates --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order": "value",
    "tags": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI ListFlinkSqlJobTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    请求是否成功
  message
    string    消息内容。
  template_list.templates.[N].create_time
    integer    模板创建时间。
  template_list.templates.[N].desc
    string    模板描述。
  template_list.templates.[N].job_type
    string    作业模板的类型。
  template_list.templates.[N].name
    string    模板名称。
  template_list.templates.[N].sql_body
    string    Stream SQL语句, 至少包含source, query, sink三个部分。
  template_list.templates.[N].template_id
    integer    模板ID。
  template_list.templates.[N].update_time
    integer    模板更新时间。
  template_list.total_count
    integer    模板总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": "true",
  "message": "获取模板列表成功",
  "template_list": {
    "templates": [
      {
        "create_time": 1578748092000,
        "desc": "快速上手示例",
        "job_type": "flink_sql_job",
        "name": "updatetest",
        "sql_body": "select * from source_table",
        "template_id": 2,
        "update_time": 1578748092000
      },
      {
        "create_time": 1577951045000,
        "desc": "qwe",
        "job_type": "flink_sql_job",
        "name": "we",
        "sql_body": "",
        "template_id": 1,
        "update_time": 1577951045000
      }
    ],
    "total_count": 2
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLI.1206",
  "error_msg": "请求模板列表参数错误请使用正确的参数请求模板列表，offset和limit应不小于0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
