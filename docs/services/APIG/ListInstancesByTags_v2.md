# ListInstancesByTags

通过标签查询实例列表

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/resource-instances/filter`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页显示的条目数量，条目数量小于等于0时，自动转换为20，条目数量大于500时，自动转换为500
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --matches.[N].key
    optional    string    body    要匹配的字段
    - resource_name 表示按照APIG实例的名称去匹配
  --matches.[N].value
    optional    string    body    值。
    支持可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : / = + - @
  --sys_tags.[N].key
    optional    string    body    键。
    
    支持可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : = + - @；
    \_sys\_开头属于系统标签，租户不能输入
  --sys_tags.[N].values.[N]
    optional    array<string>    body    值。
              
    支持可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : / = + - @
  --tags.[N].key
    optional    string    body    键。
    
    支持可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : = + - @；
    \_sys\_开头属于系统标签，租户不能输入
  --tags.[N].values.[N]
    optional    array<string>    body    值。
              
    支持可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : / = + - @
  --without_any_tag
    optional    boolean    body    不包含任意一个标签，该字段为true时查询所有不带标签的资源，此时忽略 “tags”字段。
    该字段为false或者未提供该参数时，该条件不生效。
```

## 请求示例

1. 执行 `hcloud APIG ListInstancesByTags/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListInstancesByTags/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "matches": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "sys_tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": true
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud APIG ListInstancesByTags/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resources.[N].resource_id
    string    实例编号
  resources.[N].resouce_detail
    string    实例详细描述。暂不支持
  resources.[N].resource_name
    string    实例名称
  resources.[N].tags.[N].key
    string    键。
    
    支持可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : = + - @；
    \_sys\_开头属于系统标签，租户不能输入
  resources.[N].tags.[N].value
    string    值。
    
    支持可用 UTF-8 格式表示的字母(包含中文)、数字和空格，以及以下字符： _ . : / = + - @
  total_count
    integer    总记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "resouce_detail": null,
      "resource_id": "e120108ac331422cb539d8609e9a7bb2",
      "resource_name": "apig_instance",
      "tags": [
        {
          "key": "test-key",
          "value": "test-value"
        }
      ]
    }
  ],
  "total_count": 1
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIC.7102",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIC.7106",
  "error_msg": "No permissions to request for the method"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIC.9000"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
