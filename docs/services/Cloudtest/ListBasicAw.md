# ListBasicAw

根据id获取单个basicAW信息

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/basic-aw/{{aw_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --aw_id
    required    string    path    AW ID
```

## 请求示例

```bash
hcloud Cloudtest ListBasicAw --cli-profile=profileName --project_id=value --aw_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    错误码
  error.code
    string    错误码
  error.reason
    string    错误原因
  reason
    string    失败原因
  result.aw_code
    string    -
  result.aw_description
    string    -
  result.aw_mark
    integer    -
  result.aw_operationid
    string    -
  result.aw_tags
    string    -
  result.aw_type
    integer    -
  result.aw_uniqueid
    string    -
  result.by_order
    integer    -
  result.create_time
    string    创建时间
  result.create_time_stamp
    integer    -
  result.create_time_string
    string    -
  result.create_user
    string    创建人
  result.create_user_id
    string    -
  result.delete_time
    string    更新时间
  result.delete_user
    string    删除人
  result.description
    string    -
  result.dft_check_point_list.[N]
    array<object>    -
  result.dft_custom_header.[N]
    array<object>    -
  result.dft_retry_interval
    string    -
  result.dft_retry_times
    string    -
  result.dft_variable_list.[N]
    array<object>    -
  result.extra_info
    object    -
  result.group_name
    string    -
  result.has_code
    integer    -
  result.id
    string    id
  result.import_package.[N]
    array<string>    -
  result.interface_label
    string    -
  result.is_favorite
    integer    -
  result.method
    string    -
  result.name
    string    -
  result.nameView
    string    -
  result.origin_project
    string    -
  result.param_type_and_dft_value.[N]
    array<object>    -
  result.project_id
    string    -
  result.protocol_type
    string    -
  result.public_aw_lib
    object    -
  result.public_aw_lib_id
    string    -
  result.region
    string    -
  result.return_type
    string    -
  result.root_id
    string    -
  result.source
    string    -
  result.special_type
    integer    -
  result.tmssCaseNumber
    string    -
  result.tmss_case_id
    string    -
  result.update_time
    string    更新时间
  result.update_time_stamp
    integer    -
  result.update_time_string
    string    -
  result.update_user
    string    更新人
  result.warningMsg
    string    -
  result.yamlName
    string    -
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"success\",\n    \"result\": {\n        \"id\": \"82042499e81f4f3796fa833553f5f25b\",\n        \"warningMsg\": null,\n        \"name\": \"getGroupConfigForPermissionUsingGET\",\n        \"source\": null,\n        \"method\": \"getGroupConfigForPermissionUsingGET\",\n        \"description\": \"查询群组配置是否有默认允许权限\",\n        \"nameView\": null,\n        \"tmssCaseNumber\": null,\n        \"region\": \"cn-north-208\",\n        \"yamlName\": null,\n        \"create_time_string\": \"2023-09-28 15:43:51 GMT+08:00\",\n        \"update_time_string\": \"2023-09-28 15:43:51 GMT+08:00\",\n        \"create_time_stamp\": 1695887031000,\n        \"update_time_stamp\": 1695887031000,\n        \"create_user\": \"xxxxxxxxxx\",\n        \"create_time\": \"2023-09-28T03:43:51+0800\",\n        \"update_user\": \"xxxxxxxxxx\",\n        \"update_time\": \"2023-09-28T03:43:51+0800\",\n        \"param_type_and_dft_value\": [\n            {\n                \"type\": \"String\",\n                \"name\": \"hostURL\",\n                \"required\": true,\n                \"disabled\": false,\n                \"description\": null,\n                \"mock\": null,\n                \"isChecked\": null,\n                \"is_big_field\": null,\n                \"value_type\": 0,\n                \"basic_value\": {\n                    \"value\": \"xxxx.cd-cloud-test.xxxx.tools.huawei.com\",\n                    \"value_range\": null\n                },\n                \"enum_type\": null,\n                \"enum_type_selected\": null,\n                \"minLength\": -1001,\n                \"maxLength\": -1001,\n                \"minimum\": null,\n                \"maximum\": null,\n                \"format\": null,\n                \"pattern\": null,\n                \"xChoiceValue\": null,\n                \"maxItems\": null,\n                \"minItems\": null,\n                \"validate_rule\": null,\n                \"defaultValue\": null,\n                \"drop_down_value\": null,\n                \"in_type\": null,\n                \"is_body_custom\": null,\n                \"custom_body\": null,\n                \"basic_value_list\": null,\n                \"object_value\": null,\n                \"object_value_list\": null,\n                \"is_contract_param\": null,\n                \"item\": null,\n                \"is_sensitive\": null\n            },\n            {\n                \"type\": \"String\",\n                \"name\": \"group_id\",\n                \"required\": true,\n                \"disabled\": false,\n                \"description\": \"项目id\",\n                \"mock\": null,\n                \"isChecked\": null,\n                \"is_big_field\": null,\n                \"value_type\": 0,\n                \"basic_value\": {\n                    \"value\": null,\n                    \"value_range\": null\n                },\n                \"enum_type\": null,\n                \"enum_type_selected\": null,\n                \"minLength\": -1001,\n                \"maxLength\": -1001,\n                \"minimum\": -1001,\n                \"maximum\": -1001,\n                \"format\": null,\n                \"pattern\": null,\n                \"xChoiceValue\": null,\n                \"maxItems\": null,\n                \"minItems\": null,\n                \"validate_rule\": null,\n                \"defaultValue\": null,\n                \"drop_down_value\": null,\n                \"in_type\": 1,\n                \"is_body_custom\": null,\n                \"custom_body\": null,\n                \"basic_value_list\": null,\n                \"object_value\": null,\n                \"object_value_list\": null,\n                \"is_contract_param\": null,\n                \"item\": null,\n                \"is_sensitive\": null\n            }\n        ],\n        \"dft_custom_header\": [\n            {\n                \"type\": \"String\",\n                \"name\": \"Accept\",\n                \"required\": false,\n                \"disabled\": false,\n                \"description\": null,\n                \"mock\": null,\n                \"isChecked\": null,\n                \"is_big_field\": null,\n                \"value_type\": 0,\n                \"basic_value\": {\n                    \"value\": \"application/json;charset=utf-8\",\n                    \"value_range\": null\n                },\n                \"enum_type\": null,\n                \"enum_type_selected\": null,\n                \"minLength\": null,\n                \"maxLength\": null,\n                \"minimum\": null,\n                \"maximum\": null,\n                \"format\": null,\n                \"pattern\": null,\n                \"xChoiceValue\": null,\n                \"maxItems\": null,\n                \"minItems\": null,\n                \"validate_rule\": null,\n                \"defaultValue\": null,\n                \"drop_down_value\": null,\n                \"in_type\": 3,\n                \"is_body_custom\": null,\n                \"custom_body\": null,\n                \"basic_value_list\": null,\n                \"object_value\": null,\n                \"object_value_list\": null,\n                \"is_contract_param\": null,\n                \"item\": null,\n                \"is_sensitive\": null\n            }\n        ],\n        \"dft_check_point_list\": null,\n        \"dft_variable_list\": null,\n        \"keyword_variable_value\": null,\n        \"dft_retry_times\": null,\n        \"dft_retry_interval\": null,\n        \"return_type\": \"[{\\\"returnCode\\\":200,\\\"type\\\":\\\"basic\\\",\\\"body\\\":\\\"未被定义为引用\\\"},{\\\"returnCode\\\":401},{\\\"returnCode\\\":403},{\\\"returnCode\\\":404}]\",\n        \"aw_type\": 1,\n        \"aw_ins_list\": null,\n        \"project_id\": \"17dbf1f26078431fa9f4e09525befb2a\",\n        \"public_aw_lib_id\": null,\n        \"special_type\": 0,\n        \"has_code\": 1,\n        \"aw_code\": \"\",\n        \"group_name\": \"4281c04b40d44d1d8ce7bc34c503527e\",\n        \"protocol_type\": \"http/https\",\n        \"by_order\": 0,\n        \"aw_mark\": 1,\n        \"output_param_list\": null,\n        \"is_favorite\": null,\n        \"tmss_case_id\": null,\n        \"create_user_id\": \"efdb403066474ab08836b9eeaaa23bca\",\n        \"aw_description\": null,\n        \"origin_project\": null,\n        \"aw_uniqueid\": \"APITEST ATSERVICE API \u003e\u003e at-config-controller \u003e\u003e getGroupConfigForPermissionUsingGET\",\n        \"aw_tags\": \"at-config-controller\",\n        \"aw_operationid\": \"getGroupConfigForPermissionUsingGET\",\n        \"interface_label\": null,\n        \"import_package\": null,\n        \"public_aw_lib\": null,\n        \"root_id\": null,\n        \"custom_aw_libs\": null,\n        \"delete_time\": null,\n        \"delete_user\": null,\n        \"extra_info\": {\n            \"http_url\": \"https://{hostURL}/xxxx/v1/xxxx/{group_id}\",\n            \"http_method\": \"get\"\n        }\n    },\n    \"reason\": null,\n    \"error\": null,\n    \"code\": null\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
