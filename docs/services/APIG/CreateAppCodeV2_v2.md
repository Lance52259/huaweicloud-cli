# CreateAppCodeV2

APP Code为APP应用下的子模块，创建APP Code之后，可以实现简易的APP认证。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/apps/{{app_id}}/app-codes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    凭据编号
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --app_code
    required    string    body    APP Code值
    
    支持英文、数字，+_!@#$%-/=，且只能以英文、数字和+、/开头，64-180个字符。
```

## 请求示例

```bash
hcloud APIG CreateAppCodeV2/v2 --cli-profile=profileName --project_id=value --app_id=value --instance_id=value --app_code=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  app_code
    string    APP Code值
    
    支持英文、数字，+_!@#$%-/=，且只能以英文、数字和+、/开头，64-180个字符。
  id
    string    编号
  app_id
    string    应用编号
  create_time
    string    创建时间
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "app_code": "GjOD3g80AABuuFeEJpVQADBlAjBh3UzC7W+gr4VJBB5BtJ4fdVOQoSvoji3gFxUDb5pWBz9wUcw9+8/bFZ1B/4pq29wCMQC0pQWX6zTndljDEl99As1pw+WntAU9xcq+ffagoH6zDpKUvdxV6Ezj8LcCcPZN6BU=",
  "app_id": "9ed8b7fe84224de681e7d7a5587e76dc",
  "create_time": "2020-07-24T02:37:24.835128293Z",
  "id": "32dc8ca22d1b4b9cb94022186880576b"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:app_id. Please refer to the support documentation"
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
  "error_code": "APIG.3004",
  "error_msg": "App 9ed8b7fe84224de681e7d7a5587e76dc does not exist"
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
