# UpdateEnvironmentV2

修改指定环境的信息。其中可修改的属性为：name、remark，其它属性不可修改。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/envs/{{env_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --env_id
    required    string    path    环境的ID
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --name
    required    string    body    环境的名称，支持英文，数字，下划线，且只能以英文字母开头。
  --remark
    optional    string    body    描述信息
    > 中文字符必须为UTF-8或者unicode编码。
```

## 请求示例

1. 执行 `hcloud APIG UpdateEnvironmentV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG UpdateEnvironmentV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "name": "value",
    "remark": "value"
  },
  "path": {
    "env_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud APIG UpdateEnvironmentV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    string    创建时间
  name
    string    环境名称
  remark
    string    描述信息
  id
    string    环境id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2020-07-31T06:41:43Z",
  "id": "7a1ad0c350844ee69479b47df9a881cb",
  "name": "DEV",
  "remark": "Development environment"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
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
