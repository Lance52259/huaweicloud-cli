# ListProjectFieldConfigs

查询项目字段配置

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /GT3KServer/v4/projects/{{project_id}}/field-configs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud Cloudtest ListProjectFieldConfigs --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    对外时：success|error; 对内时：ok|failed
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.[N].uri
    string    字段配置URI标识
  result.value.[N].updator.id
    string    ID
  result.value.[N].updator.name
    string    名称
  result.value.[N].description
    string    描述
  result.value.[N].customName
    string    项目用例自定义字段名称
  result.value.[N].table_field_name
    string    字段名（对应后端参数名）
  result.value.[N].value_type
    string    字段类型(单行文本text、多行文本textArea、单选框radio、多选框checkbox、日期date、数字number、用户user)。
  result.value.[N].value_type_name
    string    字段类型国际化名称
  result.value.[N].is_system
    integer    是否系统字段
  result.value.[N].is_display
    integer    是否显示
  result.value.[N].is_required
    integer    是否必填
  result.value.[N].sort_numb
    integer    顺序数值
  result.value.[N].default_value
    string    默认值
  result.value.[N].custom_field_uri
    string    扩展字段uri(用于连表查扩展字段)
  result.value.[N].resource_type
    string    资源类型
  result.value.[N].creator.id
    string    ID
  result.value.[N].creator.name
    string    名称
  result.value.[N].create_time_stamp
    integer    创建时间时间戳
  result.value.[N].update_time_stamp
    integer    更新时间时间戳
  result.value.[N].project_uuid
    string    项目ID
  result.value.[N].option_vos.[N].uri
    string    字段选项URI标识.新增不传，修改、删除使用必传
  result.value.[N].option_vos.[N].name
    string    可选项名称
  result.value.[N].option_vos.[N].code
    string    可选项code值
  result.value.[N].option_vos.[N].updator.id
    string    ID
  result.value.[N].option_vos.[N].updator.name
    string    名称
  result.value.[N].option_vos.[N].description
    string    描述
  result.value.[N].option_vos.[N].flag
    integer    修改标识，0：不可修改 1：可修改，用于结果和状态的选项值
  result.value.[N].option_vos.[N].sort_numb
    integer    顺序数值
  result.value.[N].option_vos.[N].creator.id
    string    ID
  result.value.[N].option_vos.[N].creator.name
    string    名称
  result.value.[N].option_vos.[N].create_time_stamp
    integer    创建时间时间戳
  result.value.[N].option_vos.[N].update_time_stamp
    integer    更新时间时间戳
  result.value.[N].custom_field_id
    integer    项目用例自定义字段id（1-25数字）
  result.value.[N].custom_field_name
    string    项目用例自定义字段名称
  result.value.[N].custom_field_param
    string    项目用例自定义字段入参或者返回参数名称
  result.reason
    string    业务失败的提示内容，对内接口才有此值
  result.page_size
    integer    -
  result.page_no
    integer    -
  result.has_more
    boolean    -
  error.code
    string    业务失败的错误码
  error.reason
    string    业务失败的提示内容
  request_id
    string    由接口调用方传入，建议使用UUID保证请求的唯一性。
  server_address
    string    对内接口才有此属性
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "has_more": true,
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": [
      {
        "create_time_stamp": 1660617231016,
        "creator": {
          "id": "id",
          "name": "name"
        },
        "customName": "名称aaa",
        "custom_field_id": 1,
        "custom_field_name": "项目用例自定义字段名称",
        "custom_field_param": "custom_field_1",
        "custom_field_uri": "fdsj58mnfgb524",
        "default_value": "默认值",
        "description": "描述",
        "is_display": 1,
        "is_required": 1,
        "is_system": 1,
        "option_vos": [
          {
            "code": "1",
            "create_time_stamp": 1660617231016,
            "creator": {
              "id": "id",
              "name": "name"
            },
            "description": "描述",
            "flag": 0,
            "name": "测试方式1",
            "sort_numb": 10,
            "update_time_stamp": 1660617231016,
            "updator": {
              "id": "id",
              "name": "name"
            },
            "uri": "005t3o8pmtm"
          }
        ],
        "project_uuid": "1f22e3511dd348e38131b4066afbd0b4",
        "resource_type": "TestCase",
        "sort_numb": 10,
        "table_field_name": "status,name,result",
        "update_time_stamp": 1660617231016,
        "updator": {
          "id": "id",
          "name": "name"
        },
        "uri": "005t3o8pmtm",
        "value_type": "text",
        "value_type_name": "单选项"
      }
    ]
  },
  "server_address": "string",
  "status": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "code": "string",
  "reason": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "code": "string",
  "reason": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
