# ListQualityTemplates

分页获取规则模板列表。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/quality/rule-templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --category_id
    optional    integer    query    category id
  --creator
    optional    string    query    创建者
  --limit
    optional    integer    query    分页时每页的条数,最大值为100
  --name
    optional    string    query    name
  --offset
    optional    integer    query    分页偏移量
  --system_template
    optional    boolean    query    是否只查询系统模板
```

## 请求示例

1. 执行 `hcloud DataArtsStudio ListQualityTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ListQualityTemplates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category_id": 1,
    "creator": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "system_template": true
  }
}
```

```bash
hcloud DataArtsStudio ListQualityTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总条数
  resources.[N].id
    integer    id
  resources.[N].name
    string    name
  resources.[N].category_id
    integer    目录ID
  resources.[N].dimension
    string    Completeness:完整性,Uniqueness:唯一性,Timeliness:及时性,Validity:有效性,Accuracy:准确性,Consistency:一致性
  resources.[N].type
    string    规则类型，Field:字段级规则,Table:表级规则,Database:库级规则,Cross-field:跨字段级规则,Customize:自定义规则
  resources.[N].system_template
    boolean    是否为系统模板
  resources.[N].sql_info
    string    定义关系
  resources.[N].abnormal_table_template
    string    异常表模板
  resources.[N].result_description
    string    结果说明
  resources.[N].create_time
    integer    创建时间,13位时间戳(精确到毫秒)
  resources.[N].creator
    string    创建者,System代表系统自带
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "resources": [
    {
      "abnormal_table_template": "",
      "category_id": 0,
      "create_time": 1661412950486,
      "creator": "ei",
      "dimension": "Uniqueness",
      "id": 1012384820829081600,
      "name": "test",
      "result_description": "row : ${1}",
      "sql_info": "select count(*) from ${Schema_Table1}",
      "system_template": false,
      "type": "Table"
    },
    {
      "abnormal_table_template": "",
      "category_id": 0,
      "create_time": 1571328000000,
      "creator": "System",
      "dimension": "Accuracy",
      "id": 1,
      "name": "表行数",
      "result_description": "总行数 : ${1}",
      "sql_info": "select count(1) from ${Schema_Table1}",
      "system_template": true,
      "type": "Table"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
