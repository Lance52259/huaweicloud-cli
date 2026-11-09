# CreateEnvironmentVariableV2

将API发布到不同的环境后，对于不同的环境，可能会有不同的环境变量，比如，API的服务部署地址，请求的版本号等。


用户可以定义不同的环境变量，用户在定义API时，在API的定义中使用这些变量，当调用API时，API网关会将这些变量替换成真实的变量值，以达到不同环境的区分效果。


环境变量定义在API分组上，该分组下的所有API都可以使用这些变量。

> 1. 环境变量的变量名称必须保持唯一，即一个分组在同一个环境上不能有两个同名的变量。
> 2. 环境变量区分大小写，即变量ABC与变量abc是两个不同的变量。
> 3. 设置了环境变量后，使用到该变量的API的调试功能将不可使用。
> 4. 定义了环境变量后，使用到环境变量的地方应该以对称的#标识环境变量，当API发布到相应的环境后，会对环境变量的值进行替换，如：定义的API的URL为：https://#address#:8080，环境变量address在RELEASE环境上的值为：192.168.1.5，则API发布到RELEASE环境后的真实的URL为：https://192.168.1.5:8080。


- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/env-variables`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --variable_value
    required    string    body    变量值支持英文字母、数字、英文格式的下划线、中划线，斜线（/）、点、冒号，1 ~ 255个字符。
  --env_id
    optional    string    body    环境编号
  --group_id
    optional    string    body    API分组编号
  --variable_name
    optional    string    body    变量名，支持英文字母、数字、英文格式的下划线、中划线，必须以英文字母开头，3~32个字符。在API定义中等于#Name的值#部分（区分大小写），发布到环境里的API被变量值替换。
    > 中文字符必须为UTF-8或者unicode编码。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APIG CreateEnvironmentVariableV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG CreateEnvironmentVariableV2/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "env_id": "7a1ad0c350844ee69479b47df9a881cb",
    "group_id": "73c58022f20d495aa18885d718647f09",
    "variable_name": "address",
    "variable_value": "192.168.1.5"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIG CreateEnvironmentVariableV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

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
  "error_msg": "Invalid parameter value,parameterName:instance_id. Please refer to the support documentation"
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
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620ec"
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
