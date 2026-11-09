# ListTestCaseScriptDetail

获取用例脚本详细信息

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v4/{{project_id}}/testcase/{{tmss_case_uri}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --tmss_case_uri
    required    string    path    TMSS用例uri
  --task_id
    optional    string    query    执行任务id
```

## 请求示例

```bash
hcloud Cloudtest ListTestCaseScriptDetail --cli-profile=profileName --project_id=value --tmss_case_uri=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"success\",\n    \"result\": {\n        \"id\": \"10896ab1bab34bd8a81b9751fb5c0f4f\",\n        \"name\": \"123\",\n        \"changeSign\": 0,\n        \"copyFlag\": false,\n        \"region\": \"cn-north-7\",\n        \"create_time_string\": \"2024-06-21 14:10:05 GMT+08:00\",\n        \"update_time_string\": \"2024-06-21 14:10:10\",\n        \"create_time_stamp\": 1718950205000,\n        \"update_time_stamp\": 1718950210000,\n        \"create_user\": \"devcloud_devcloud_s00314720_01\",\n        \"create_time\": 1718950205000,\n        \"update_user\": \"devcloud_devcloud_s00314720_01\",\n        \"update_time\": 1718950210000,\n        \"tmss_property\": {\n            \"name\": \"123\",\n            \"number\": \"104\",\n            \"level\": 2,\n            \"node_name\": \"其他\",\n            \"test_type\": 1,\n            \"testStep\": \"\",\n            \"expectOutput\": \"\",\n            \"exe_platform\": \"apitest\",\n            \"auto_type\": \"1\",\n            \"test_feature\": \"09645c1f3f954a8d9ab29174857cffc5_32559725_defaultFeature\",\n            \"last_modified\": \"2024-06-21 14:10:10\",\n            \"last_modifier\": \"efdb403066474ab08836b9eeaaa23bca\",\n            \"author\": \"1_devcloud_devcloud_s00314720\",\n            \"creation_date\": \"2024-06-21 14:10:05\",\n            \"activity_id\": \"1\",\n            \"last_result\": \"0\",\n            \"isKeyWord\": 0\n        },\n        \"project_id\": \"23c1c5ba3b3c4e92b8adaab3529913c4\",\n        \"activity_id\": \"1\",\n        \"package_name\": \"scripts.user\",\n        \"script_name\": \"Case_10896ab1bab34bd8a81b9751fb5c0f4f_2\",\n        \"script_path\": \"src/scripts/user/Case_10896ab1bab34bd8a81b9751fb5c0f4f_2.java\",\n        \"tmss_case_uri\": \"v91j0000vl6b2b2e\",\n        \"aw_instance\": {\n            \"setup_aw_list\": [],\n            \"test_aw_list\": [\n                {\n                    \"id\": \"6e11373667fe46f9881fd216cd1e4404\",\n                    \"projectId\": \"23c1c5ba3b3c4e92b8adaab3529913c4\",\n                    \"changeSign\": 0,\n                    \"region\": \"cn-north-7\",\n                    \"relation\": \"\",\n                    \"create_time_string\": \"2024-06-21 14:10:10 GMT+08:00\",\n                    \"update_time_string\": \"2024-06-21 14:10:10 GMT+08:00\",\n                    \"create_time_stamp\": 1718950210000,\n                    \"update_time_stamp\": 1718950210000,\n                    \"create_user\": \"devcloud_devcloud_s00314720_01\",\n                    \"create_time\": 1718950210000,\n                    \"update_user\": \"devcloud_devcloud_s00314720_01\",\n                    \"update_time\": 1718950210000,\n                    \"condition_type\": 20,\n                    \"condition_statement\": \"1000\",\n                    \"aw_type\": 1,\n                    \"aw_id\": \"\",\n                    \"param_type_and_value\": [],\n                    \"check_point_list\": [],\n                    \"variable_list\": [],\n                    \"retry_times\": \"\",\n                    \"retry_interval\": \"\",\n                    \"by_order\": 0,\n                    \"is_disabled\": 0,\n                    \"relation_type\": 0,\n                    \"custom_header\": [],\n                    \"is_basic\": 1,\n                    \"special_type\": 0,\n                    \"alias_runaw\": \"\"\n                }\n            ],\n            \"teardown_aw_list\": []\n        },\n        \"case_variable_list\": [],\n        \"quality_check_time\": 970970555000,\n        \"import_info_list\": [],\n        \"IsKeyWord\": 0,\n        \"all_variable_names\": [\n            \"$${hostURL}(全局参数)\"\n        ],\n        \"import_edit\": 5,\n        \"case_type\": 0\n    }\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
