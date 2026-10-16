# ListGaussMySqlConfigurations

获取参数模板列表，包括所有数据库的默认参数模板和用户创建的参数模板。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

```bash
hcloud GaussDB ListGaussMySqlConfigurations --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configurations.[N].id
    string    参数组ID。
  configurations.[N].name
    string    参数组名称。
  configurations.[N].description
    string    参数组描述。
  configurations.[N].datastore_version_name
    string    引擎版本。
  configurations.[N].datastore_name
    string    引擎名。
  configurations.[N].created
    string    创建时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  configurations.[N].updated
    string    更新时间，格式为"yyyy-MM-ddTHH:mm:ssZ"。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  configurations.[N].user_defined
    boolean    是否是用户自定义参数模板：
    
    - false，表示为系统默认参数模板。
    - true，表示为用户自定义参数模板。
  total_count
    integer    参数模板的总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configurations": [
    {
      "created": "2019-05-15T11:53:34+0000",
      "datastore_name": "TaurusDB",
      "datastore_version_name": "8.0",
      "description": "configuration_test",
      "id": "887ea0d1bb0843c49e8d8e5a09a95652pr07",
      "name": "configuration_test",
      "updated": "2019-05-15T11:53:34+0000",
      "user_defined": true
    },
    {
      "created": "2019-05-27T03:38:51+0000",
      "datastore_name": "TaurusDB",
      "datastore_version_name": "8.0",
      "description": "Default parameter template for TaurusDB",
      "id": "3bc1e9cc0d34404b9225ed7a58fb284epr07",
      "name": "Default-GaussDBforMySQL",
      "updated": "2019-05-27T03:38:51+0000",
      "user_defined": false
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
