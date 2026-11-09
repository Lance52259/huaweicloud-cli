# ListProjectTestCaseFields

获取项目测试用例自定义字段列表

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /GT3KServer/v4/{{project_id}}/testcase/field/batch-query`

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
hcloud Cloudtest ListProjectTestCaseFields --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    对外时：success|error; 对内时：ok|failed
  result.value.[N].uri
    string    项目用例自定义字段主键
  result.value.[N].name
    string    项目用例自定义字段名称
  result.value.[N].type
    string    项目用例自定义字段类型（单行文本text、多行文本textArea、单选框radio、多选框checkBox、日期date、数字number、单选用户user）
  result.value.[N].options
    string    项目用例自定义字段选项（数字类型时，数组两个值，第一个是最小值，第二个是最大值）
  result.value.[N].description
    string    项目用例自定义字段描述
  result.value.[N].creator
    string    项目用例自定义字段创建人
  result.value.[N].updater
    string    项目用例自定义字段更新人
  result.value.[N].custom_field_id
    integer    项目用例自定义字段id（1-25数字）
  result.value.[N].custom_field_name
    string    项目用例自定义字段名称
  result.value.[N].custom_field_param
    string    项目用例自定义字段入参或者返回参数名称
  result.value.[N].type_name
    string    项目用例自定义字段类型国际化名称
  result.value.[N].create_time
    string    项目用例自定义字段创建时间
  result.value.[N].create_time_timestamp
    integer    项目用例自定义字段创建时间时间戳
  result.value.[N].update_time
    string    项目用例自定义字段更新时间
  result.value.[N].update_time_timestamp
    integer    项目用例自定义字段更新时间时间戳
  result.value.[N].project_uuid
    string    项目id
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
    "value": [
      {
        "create_time": "string",
        "create_time_timestamp": 1660617231016,
        "creator": "efdb403066474ab08836b9eeaaa23bca",
        "custom_field_id": 1,
        "custom_field_name": "项目用例自定义字段名称",
        "custom_field_param": "custom_field_1",
        "description": "描述aaa",
        "name": "名称aaa",
        "options": "[\"选项aaa\",\"选项bbb\"]",
        "project_uuid": "2092b90c0ba54bbf82c45d1c8e44c078",
        "type": "text",
        "type_name": "单选项",
        "update_time": "string",
        "update_time_timestamp": 1660617231016,
        "updater": "efdb403066474ab08836b9eeaaa23bca",
        "uri": "v90p0000ui3lus3l"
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
