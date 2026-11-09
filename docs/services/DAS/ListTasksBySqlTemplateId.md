# ListTasksBySqlTemplateId

按SQL模板ID查询全量SQL任务

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/fullsql/tasks/query-by-sql-template-id`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    body    实例ID，实例的唯一标识
  --sql_template_id
    required    string    body    SQL模板ID
  --cur_page
    optional    integer    body    当前页码
  --node_id
    optional    string    body    节点ID，实例节点的唯一标识
  --page_size
    optional    integer    body    每页记录数
  --range_left
    optional    integer    body    起止时间的查询左区间
  --range_right
    optional    integer    body    起止时间的查询右区间
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ListTasksBySqlTemplateId --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListTasksBySqlTemplateId --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cur_page": 1,
    "instance_id": "12345",
    "node_id": "node-123",
    "page_size": 20,
    "range_left": 1640995200000,
    "range_right": 1641081599000,
    "sql_template_id": "12345"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ListTasksBySqlTemplateId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  tasks.[N].id
    integer    任务ID
  tasks.[N].instance_id
    string    实例ID
  tasks.[N].instance_name
    string    实例名
  tasks.[N].node_id
    string    节点ID
  tasks.[N].domain_id
    string    租户ID
  tasks.[N].start_at
    integer    开始时间（Unix timestamp），单位：毫秒
  tasks.[N].end_at
    integer    结束时间（Unix timestamp），单位：毫秒
  tasks.[N].batch_id
    string    批次ID
  tasks.[N].user_list.[N]
    array<string>    用户名
  tasks.[N].keyword.[N]
    array<string>    关键字
  tasks.[N].db_list.[N]
    array<string>    数据库
  tasks.[N].operation_list.[N]
    array<string>    操作类型
  tasks.[N].thread_id_list.[N]
    array<string>    线程ID
  tasks.[N].trx_id_list.[N]
    array<string>    事务ID
  tasks.[N].status_list.[N]
    array<string>    执行状态
  tasks.[N].sql_template_ids.[N]
    array<string>    SQL模板ID
  tasks.[N].status
    integer    任务状态
  tasks.[N].create_at
    integer    创建时间（Unix timestamp），单位：毫秒
  tasks.[N].update_at
    integer    更新时间（Unix timestamp），单位：毫秒
  tasks.[N].progress
    number    任务进度
  tasks.[N].reason
    string    失败原因
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
