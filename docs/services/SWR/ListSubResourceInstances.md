# ListSubResourceInstances

按照标签检索子资源列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/{{resource_type}}/{{resource_id}}/{{sub_resource_type}}/resource-instances/filter`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    资源id
  --resource_type
    required    string    path    资源类型，支持的资源类型为：instances
  --sub_resource_type
    required    string    path    子资源类型，支持的子资源类型为：namespaces
  --limit
    optional    integer    query    返回条数，默认为200，最小值为1，最大值为200。**注意：offset和limit参数需要配套使用。**
  --offset
    optional    integer    query    起始索引，默认值为0。**注意：offset和limit参数需要配套使用。**
  --tags.[N].key
    optional    string    body    标签键，最大长度128个unicode字符。 key不能为空。
  --tags.[N].values.[N]
    optional    array<string>    body    标签值列表，每个值最大长度255个unicode字符，校验和使用之前先trim 前后半角空格。value可为空数组但不可缺省。如果values为空列表，则表示any_value（查询任意value）。value之间为或的关系。。
```

## 请求示例

1. 执行 `hcloud SWR ListSubResourceInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListSubResourceInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value",
    "sub_resource_type": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud SWR ListSubResourceInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    资源id
  resources.[N].resource_detail
    object    资源详情
  resources.[N].resource_name
    string    资源名称
  resources.[N].tags.[N].key
    string    标签键，最大长度128个unicode字符。
  resources.[N].tags.[N].value
    string    标签值，每个值最大长度255个unicode字符。
  resources.[N].sys_tags.[N].key
    string    标签键，最大长度128个unicode字符。
  resources.[N].sys_tags.[N].value
    string    标签值，每个值最大长度255个unicode字符。
  total_count
    integer    资源数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resource_detail": null,
      "resource_id": "5aa119a8-d25b-45a7-8d1b-88e127885632",
      "resource_name": "test-instance",
      "sys_tags": [
        {
          "key": "_sys_enterprise_project_id",
          "value": "5aa119a8-d25b-45a7-8d1b-88e127885635"
        }
      ],
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value1"
        }
      ]
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
