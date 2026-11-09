# ShowInstancesNumByTags

查询包含指定标签的实例数量。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/resource-instances/count`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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

1. **获取操作参数JSON骨架**

执行 `hcloud APIG ShowInstancesNumByTags/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ShowInstancesNumByTags/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "matches": [
      {
        "key": "resource_name",
        "value": "apig-test"
      }
    ],
    "sys_tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ],
    "without_any_tag": false
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIG ShowInstancesNumByTags/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总记录数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 20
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
