# ListDdmConfigurations

获取参数模板列表，包括所有DDM的默认参数模板和用户创建的参数模板。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    查询个数上限值。取值范围：1~128。不传该参数时，默认值为10。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0。取值必须为数字，且不能为负数。
```

## 请求示例

```bash
hcloud DDM ListDdmConfigurations --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configurations.[N].id
    string    参数模板ID。
  configurations.[N].name
    string    参数模板名称。
  configurations.[N].description
    string    参数模板描述。
  configurations.[N].datastore_name
    string    数据库类型。
  configurations.[N].created
    string    创建时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  configurations.[N].updated
    string    更新时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  configurations.[N].user_defined
    boolean    是否是用户自定义参数模板：
    
    false，表示为系统默认参数模板。
    true，表示为用户自定义参数模板。
  total
    integer    参数模板总数。
  offset
    integer    分页参数: 起始值。
  limit
    integer    分页参数：每页多少条。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configurations": [
    {
      "created": "2021-12-14T07:46:22+0000",
      "datastore_name": "ddm",
      "description": "",
      "id": "7cca90a045af42529540e9fccd409ce0pr09",
      "name": "ddm-param1724812450",
      "updated": "2021-12-14T07:46:22+0000",
      "user_defined": false
    }
  ],
  "limit": 10,
  "offset": 0,
  "total": 59
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280001",
  "error_msg": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
