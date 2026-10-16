# ListParamGroupTemplates

获取参数模板列表，包括所有数据库的默认参数模板和用户创建的参数模板。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3.1/{{project_id}}/configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ListParamGroupTemplates --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    参数模板数量。
  configurations.[N].id
    string    参数组ID。
  configurations.[N].name
    string    参数组名称。
  configurations.[N].description
    string    参数组描述。
  configurations.[N].datastore_version
    string    引擎版本。
  configurations.[N].datastore_name
    string    引擎名称。
  configurations.[N].ha_mode
    string    实例类型。
  configurations.[N].created
    string    创建时间，格式为"yyyy-MM-dd HH:mm:ss"。
  configurations.[N].updated
    string    更新时间，格式为"yyyy-MM-dd HH:mm:ss"。
  configurations.[N].user_defined
    boolean    是否是用户自定义参数模板：
    
    - false，表示为系统默认参数模板。
    - true，表示为用户自定义参数模板。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configurations": [
    {
      "created": "2019-05-27T03:38:51+0000",
      "datastore_name": "GaussDB",
      "datastore_version": "2.0",
      "description": "Default parameter template for Enterprise Edition GaussDB 2.0-Independent",
      "ha_mode": "enterprise",
      "id": "3bc1e9cc0d34404b9225ed7a58fb284epr14",
      "name": "Default-Enterprise-Edition-GaussDB-2.0-INDEP",
      "updated": "2019-05-27T03:38:51+0000",
      "user_defined": false
    }
  ],
  "count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
