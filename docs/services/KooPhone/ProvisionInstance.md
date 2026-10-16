# ProvisionInstance

调用此api的前提条件是租户需要先购买koophone云手机实例。
将云机分配给租户指定的用户，需要指定用户userId。

- 云服务：KooPhone（KooPhone）
- 接口版本：v1
- 请求方式：`POST /v1/instances/assign`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --user_instances.[N].instance_id
    required    string    body    实例id
  --user_instances.[N].user_id
    required    string    body    用户id
```

## 请求示例

```bash
hcloud KooPhone ProvisionInstance --cli-profile=profileName --user_instances.[N].instance_id=value --user_instances.[N].user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    响应码，KOOPHONE.API.0001，数字递增
  error_msg
    string    响应描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
