# ListVariables

查询全局变量参数列表V4

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v4/{{project_id}}/variables`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_id
    optional    string    query    group_id
  --page_no
    optional    string    query    当前页数
  --page_size
    optional    string    query    每页多少记录
```

## 请求示例

```bash
hcloud Cloudtest ListVariables --cli-profile=profileName --project_id=value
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
  result.page_list.[N].by_order
    integer    -
  result.page_list.[N].category
    string    -
  result.page_list.[N].create_time
    string    创建时间
  result.page_list.[N].create_time_stamp
    integer    -
  result.page_list.[N].create_time_string
    string    -
  result.page_list.[N].create_user
    string    创建人
  result.page_list.[N].currentPermission
    string    -
  result.page_list.[N].description
    string    -
  result.page_list.[N].dynamicParamFlag
    boolean    -
  result.page_list.[N].functionParams
    string    -
  result.page_list.[N].groupId
    string    -
  result.page_list.[N].id
    string    id
  result.page_list.[N].isSensitiveInfo
    boolean    -
  result.page_list.[N].isSensitiveModified
    boolean    -
  result.page_list.[N].locked
    integer    -
  result.page_list.[N].name
    string    -
  result.page_list.[N].node_id
    string    -
  result.page_list.[N].node_type
    integer    -
  result.page_list.[N].parent_id
    string    -
  result.page_list.[N].parent_node_id
    string    -
  result.page_list.[N].property
    string    -
  result.page_list.[N].region
    string    -
  result.page_list.[N].sensitiveInfoSetterTime
    string    -
  result.page_list.[N].sensitiveInfoSetterUser
    string    -
  result.page_list.[N].sourceId
    string    -
  result.page_list.[N].type
    string    -
  result.page_list.[N].update_time
    string    更新时间
  result.page_list.[N].update_time_stamp
    integer    -
  result.page_list.[N].update_time_string
    string    -
  result.page_list.[N].update_user
    string    更新人
  result.page_list.[N].variableType
    integer    -
  result.page_no
    integer    -
  result.page_size
    integer    -
  result.total_page
    integer    -
  result.total_size
    integer    -
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"status\": \"success\",\n  \"result\": {\n    \"page_no\": 1,\n    \"page_size\": 1,\n    \"total_page\": 1,\n    \"total_size\": 1,\n    \"page_list\": [\n      {\n        \"id\": \"10f9bbc251754dfe9a778e16ec58accb\",\n        \"type\": \"String\",\n        \"name\": \"hostURL\",\n        \"property\": \"127.0.0.1:8080\",\n        \"description\": null,\n        \"locked\": null,\n        \"groupId\": \"f56886074692465d8b3a50c74c136b53\",\n        \"category\": \"Static\",\n        \"isSensitiveInfo\": false,\n        \"isSensitiveModified\": false,\n        \"sourceId\": null,\n        \"variableType\": 0,\n        \"functionParams\": \"127.0.0.1:8080\",\n        \"dynamicParamFlag\": false,\n        \"sensitiveInfoSetterUser\": null,\n        \"sensitiveInfoSetterTime\": null,\n        \"currentPermission\": null,\n        \"region\": \"cn-north-7\",\n        \"create_time_string\": \"2024-04-29 15:43:05 GMT+08:00\",\n        \"update_time_string\": \"2024-04-29 15:43:05 GMT+08:00\",\n        \"create_time_stamp\": 1714376585000,\n        \"update_time_stamp\": 1714376585000,\n        \"create_user\": \"devcloud_devcloud_s00314720_01\",\n        \"create_time\": \"2024-04-29T03:43:05+0800\",\n        \"update_user\": \"devcloud_devcloud_s00314720_01\",\n        \"update_time\": \"2024-04-29T03:43:05+0800\",\n        \"parent_id\": \"26927372bbae40b184fe764e7a0d21f7\",\n        \"node_type\": null,\n        \"node_id\": null,\n        \"parent_node_id\": null,\n        \"by_order\": 1\n      }\n    ]\n  },\n  \"reason\": null,\n  \"error\": null,\n  \"code\": null\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
