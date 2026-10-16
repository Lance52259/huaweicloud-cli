# CheckWorkflowAuthentication

本接口用于查询授权，查询由DWR服务自动帮助用户创建工作流运行时需要的函数服务权限，以及函数服务运行时的权限。该函数具有幂等性。

- 云服务：DWR（DWR）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/workflow-authorization`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud DWR CheckWorkflowAuthentication/v3 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    string    创建时间。
  last_modify_time
    string    最近修改时间。
  agency_id
    string    委托方帐号ID。
  agency_name
    string    委托名。
  agency_duration
    string    委托的期限。取值为"FOREVER"或“null”表示委托的期限为永久，取值为"ONEDAY"表示委托的期限为一天。
  trust_domain_name
    string    被委托方帐号名。
  role_id
    string    权限ID。
  role_dependent_by_function
    string    权限使用的依赖函数。
  role_remark_name
    string    权限备注名。
  role_remark_type
    string    权限的备注模式：
    AX表示在domain层显示。
    XA表示在project层显示。
    AA表示在domain和project层均显示。
    XX表示在domain和project层均不显示。
    自定义策略的显示模式只能为AX或者XA，不能在domain层和project层都显示（AA），或者在domain层和project层都不显示（XX）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"HTTP/1.1 200 OK\nDate: Thu, 27 Aug 2020 12:38:10 GMT\nContent-Length: 100\nX-Request-ID: 6a63a18b8bab40ffb71ebd9cb80d0085\n{\n    \"agencies\": [{\n        \"created_time\": \"\u003ctimestamp\u003e\", // 创建时间。\n        \"last_modify_time\": \"\u003ctimestamp\u003e\", // 最近修改时间。\n        \"agency_id\": \"0760a9e2a60026664f1fc0031f9f205e\", // 委托方帐号ID。\n        \"agency_name\": \"IAMAgency\", // 委托名。\n        \"agency_duration\": \"FOREVER\", // 委托的期限。取值为\"FOREVER\"或“null”表示委托的期限为永久，取值为\"ONEDAY\"表示委托的期限为一天。\n        \"trust_domain_name\": \"op_svc_obs\", // 被委托方帐号名。\n        \"role_id\": \"40dd08a0e4dd4d5eb24e21fd1de87c1a\", // 权限ID。\n        \"role_dependent_by_function\": \"oef-funcube-mpc-thumbnail_1bf94210fe86a9b0f95f057f\", // 权限使用的依赖函数。\n        \"role_remark_name\": \"mpc\", // 权限备注名。\n        \"role_remark_type\": \"AX\" //权限的备注模式：AX表示在domain层显示。XA表示在project层显示。AA表示在domain和project层均显示。XX表示在domain和project层均不显示。\n\n    }]\n}\n"
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
