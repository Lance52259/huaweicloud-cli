# UpdateEnvironmentVariableV2

修改环境变量。环境变量引用位置为API的后端服务地址时，修改对应环境变量会将使用该变量的所有API重新发布。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/env-variables/{{env_variable_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --env_variable_id
    required    string    path    环境变量的编号
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --variable_value
    required    string    body    变量值支持英文字母、数字、英文格式的下划线、中划线，斜线（/）、点、冒号，1 ~ 255个字符。
```

## 请求示例

```bash
hcloud APIG UpdateEnvironmentVariableV2/v2 --cli-profile=profileName --project_id=value --env_variable_id=value --instance_id=value --variable_value=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  variable_value
    string    变量值支持英文字母、数字、英文格式的下划线、中划线，斜线（/）、点、冒号，1 ~ 255个字符。
  env_id
    string    环境编号
  group_id
    string    API分组编号
  variable_name
    string    变量名，支持英文字母、数字、英文格式的下划线、中划线，必须以英文字母开头，3~32个字符。在API定义中等于#Name的值#部分（区分大小写），发布到环境里的API被变量值替换。
    > 中文字符必须为UTF-8或者unicode编码。
  id
    string    环境变量编号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "env_id": "7a1ad0c350844ee69479b47df9a881cb",
  "group_id": "c77f5e81d9cb4424bf704ef2b0ac7600",
  "id": "25054838a624400bbf2267cf5b3a3f70",
  "variable_name": "address",
  "variable_value": "192.168.1.5"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:variable_name"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3003",
  "error_msg": "Environment 7a1ad0c350844ee69479b47df9a881cb does not exist"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
