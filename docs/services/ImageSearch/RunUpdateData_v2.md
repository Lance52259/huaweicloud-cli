# RunUpdateData

更新指定服务实例中的对应数据。

- 云服务：ImageSearch（ImageSearch）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/mms/{{service_name}}/data/update`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_name
    required    string    path    服务实例的名称，用户创建服务实例时指定。
  --item_id
    required    string    body    数据的服务实例级唯一标识，字符长度范围为[1, 256]。
  --custom_num_tags.{*}
    optional    number    body    数据的自定义数值标签，用于进行条件过滤。格式为键值对{key:value}。
    - key: 必须为服务实例custom_num_tags中已存在的key，可在创建服务实例时进行配置，或在更新服务实例时进行新增。
    - value: 类型为数值，格式为double。
  --custom_tags.{*}
    optional    string    body    数据的自定义字符标签，用于进行条件过滤。格式为键值对{key:value}。
    - key: 必须为服务实例custom_tags中已存在的key，可在创建服务实例时进行配置，或在更新服务实例时进行新增。
    - value: 类型为字符串，字符长度范围为[1, 64]。
  --desc
    optional    string    body    数据的描述信息，字符长度范围为[1, 2048]。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ImageSearch RunUpdateData/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ImageSearch RunUpdateData/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "custom_num_tags": {
      "{*}": 1
    },
    "custom_tags": {
      "{*}": "value"
    },
    "desc": "string",
    "item_id": "string"
  },
  "path": {
    "project_id": "value",
    "service_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ImageSearch RunUpdateData/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    更新数据完成返回success。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MMS.0003",
  "error_msg": "Invalid parameter: item_id"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "MMS.0001",
  "error_msg": "Request is unauthorized."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "MMS.1015",
  "error_msg": "Process INDEX failed."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
