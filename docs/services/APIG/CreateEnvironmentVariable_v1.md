# CreateEnvironmentVariable

将API发布到不同的环境后，对于不同的环境，可能会有不同的环境变量，比如，API的服务部署地址，请求的版本号等。

用户可以定义不同的环境变量，用户在定义API时，在API的定义中使用这些变量，当调用API时，API网关会将这些变量替换成真实的变量值，以达到不同环境的区分效果。

环境变量定义在API分组上，该分组下的所有API都可以使用这些变量。
> 1.环境变量的变量名称必须保持唯一，即一个分组在同一个环境上不能有两个同名的变量

  2.环境变量区分大小写，即变量ABC与变量abc是两个不同的变量

  3.设置了环境变量后，使用到该变量的API的调试功能将不可使用。

  4.定义了环境变量后，使用到环境变量的地方应该以对称的#标识环境变量，当API发布到相应的环境后，会对环境变量的值进行替换，如：定义的API的URL为：https://#address#:8080，环境变量address在RELEASE环境上的值为：192.168.1.5，则API发布到RELEASE环境后的真实的URL为：https://192.168.1.5:8080。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`POST /v1.0/apigw/env-variables`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --env_id
    required    string    body    环境编号
  --group_id
    required    string    body    API分组编号
  --variable_name
    required    string    body    变量名，支持英文字母、数字、英文格式的下划线、中划线，必须以英文字母开头, 3 ~ 32个字符。在API定义中等于#Name的值#部分（区分大小写），发布到环境里的API被变量值换。
    > 中文字符必须为UTF-8或者unicode编码。
  --variable_value
    required    string    body    变量值支持英文字母、数字、英文格式的下划线、中划线，斜线（/）、点、冒号，1 ~ 255个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud APIG CreateEnvironmentVariable/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG CreateEnvironmentVariable/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "env_id": "cca3616a-f368-4b32-9064-b2a631cb3eeb",
    "group_id": "73c58022-f20d-495a-a188-85d718647f09",
    "variable_name": "address",
    "variable_value": "192.168.1.5"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APIG CreateEnvironmentVariable/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  variable_value
    string    变量值
  env_id
    string    环境编号
  group_id
    string    API分组编号
  id
    string    环境变量编号
  variable_name
    string    变量名
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "env_id": "cca3616a-f368-4b32-9064-b2a631cb3eeb",
  "group_id": "73c58022-f20d-495a-a188-85d718647f09",
  "id": "104185e5-3e8f-4c63-a7e5-ef4117bf870c",
  "variable_name": "address",
  "variable_value": "192.168.1.5"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
