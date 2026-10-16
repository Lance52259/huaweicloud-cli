# UpdateTenantServiceConfigs

设置租户服务业务配置

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/tenants/service-configs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --is_ai_mark_on
    optional    boolean    body    AI标识开关
  --sub_account_control_config.separately_controlled
    optional    boolean    body    子账号业务是否单独控制。
  --sub_account_control_config.sub_account_type
    optional    string    body    子账号类型。
    * IAM_USER: 使用调用者IAM user id填充 X-App-UserId。如果请求中携带X-App-UserId，也会被忽略替换。
```

## 请求示例

1. 执行 `hcloud MetaStudio UpdateTenantServiceConfigs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MetaStudio UpdateTenantServiceConfigs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "is_ai_mark_on": true,
    "sub_account_control_config": {
      "separately_controlled": true,
      "sub_account_type": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud MetaStudio UpdateTenantServiceConfigs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  service_shared_config.enable
    boolean    开启共享配置
  service_shared_config.optional_project_ids.[N]
    array<string>    可选的共享租户列表
  service_shared_config.no_need_review
    boolean    共享免审核
  tenant_log_config.log_group_id
    string    日志组id
  tenant_log_config.log_stream_id
    string    日志流id
  sub_account_control_config.separately_controlled
    boolean    子账号业务是否单独控制。
  sub_account_control_config.sub_account_type
    string    子账号类型。
    * IAM_USER: 使用调用者IAM user id填充 X-App-UserId。如果请求中携带X-App-UserId，也会被忽略替换。
  is_ai_mark_on
    boolean    AI标识开关
  tenant_id
    string    租户project ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "default_watermark_config": {
    "text": "部分内容由AI生成"
  },
  "tenant_id": "e87104f76d7546ce8a46ac6b04c49c3c"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
