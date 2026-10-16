# ShowTemplatesDetail

获取规则模板详情。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/quality/rule-templates/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --id
    required    integer    path    id
```

## 请求示例

```bash
hcloud DataArtsStudio ShowTemplatesDetail --cli-profile=profileName --project_id=value --workspace=value --id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    integer    id
  name
    string    name
  category_id
    integer    目录ID
  dimension
    string    Completeness:完整性,Uniqueness:唯一性,Timeliness:及时性,Validity:有效性,Accuracy:准确性,Consistency:一致性
  type
    string    规则类型，Field:字段级规则,Table:表级规则,Database:库级规则,Cross-field:跨字段级规则,Customize:自定义规则
  system_template
    boolean    是否为系统模板
  sql_info
    string    定义关系
  result_description
    string    结果说明
  create_time
    integer    创建时间,13位时间戳(精确到毫秒)
  creator
    string    创建者,System代表系统自带
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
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
