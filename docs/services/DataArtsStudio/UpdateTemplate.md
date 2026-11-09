# UpdateTemplate

更新规则模板。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/quality/rule-templates/{{id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --id
    required    string    path    id
  --abnormal_table_template
    optional    string    body    异常表模板
  --description
    optional    string    body    描述
  --dimension_id
    optional    integer    body    维度ID, 1:完整性,2:唯一性,3:及时性,4:有效性,5:准确性,6:一致性
  --directory_id
    optional    integer    body    目录
  --id
    optional    string    body    template id
  --name
    optional    string    body    template name
  --origin_name
    optional    string    body    修改前的模板名
  --publish
    optional    boolean    body    是否是发布操作， true：发布新版本  false：普通的保存操作
  --result_description
    optional    string    body    结果说明
  --sql_info
    optional    string    body    模板中的sql内容
  --status
    optional    integer    body    规则模板状态,0表示下线1表示已发布
  --user_define_version_name
    optional    string    body    用户自定义版本名
  --version_num
    optional    integer    body    获取模板信息时候的版本号
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio UpdateTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio UpdateTemplate --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "abnormal_table_template": "select ${Output_Columns} from ${Schema_Table1}",
    "description": "this is a test template",
    "dimension_id": 1,
    "directory_id": 0,
    "id": "925419155023364097",
    "name": "ruleTemplate1",
    "origin_name": "ruleTemplate1",
    "publish": false,
    "result_description": "参考字段名 : ${1}, 一致行数 : ${2}, 不一致行数 : ${3}, 总行数 : ${4}",
    "sql_info": "select ${Column1},ifnull(a,0),ifnull(b-a,0),ifnull(b,0),ifnull(a/b, 1) from  (select (select count(1) from ${Schema_Table1} where ${Column1} in (select ${Column2} from ${Schema_Table2})) a,(select count(1) from ${Schema_Table1}) b)",
    "status": 1,
    "user_define_version_name": "V1.0",
    "version_num": 1
  },
  "path": {
    "id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio UpdateTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
  abnormal_table_template
    string    异常表模板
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
  "abnormal_table_template": "select ${Output_Columns} from ${Schema_Table1}",
  "category_id": 0,
  "create_time": 1640678720014,
  "creator": "System",
  "dimension": "Completeness",
  "id": 925419155023364097,
  "name": "ruleTemplate1",
  "result_description": "参考字段名 : ${1}, 一致行数 : ${2}, 不一致行数 : ${3}, 总行数 : ${4}",
  "sql_info": "select ${Column1},ifnull(a,0),ifnull(b-a,0),ifnull(b,0),ifnull(a/b, 1) from  (select (select count(1) from ${Schema_Table1} where ${Column1} in (select ${Column2} from ${Schema_Table2})) a,(select count(1) from ${Schema_Table1}) b)",
  "system_template": true,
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
