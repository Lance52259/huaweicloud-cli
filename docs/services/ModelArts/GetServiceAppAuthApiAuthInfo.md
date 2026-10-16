# GetServiceAppAuthApiAuthInfo

查询服务授权的API、APP信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/services/{{service_id}}/api-auths`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_id
    required    string    path    服务ID
  --workspace_id
    optional    string    query    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

```bash
hcloud ModelArts GetServiceAppAuthApiAuthInfo --cli-profile=profileName --project_id=value --service_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enable_app_auth
    boolean    APP是否已授权。
  app_auth_api.api_id
    string    API编号。
  app_auth_api.authed_apps.[N].app_codes.[N]
    array<string>    APP Code列表，当APP类型为APIC时，此参数为空。
  app_auth_api.authed_apps.[N].app_id
    string    APP编号。
  app_auth_api.authed_apps.[N].app_key
    string    APP的key。
  app_auth_api.authed_apps.[N].app_name
    string    APP名称。
  app_auth_api.authed_apps.[N].app_remark
    string    APP描述，默认为空。不超过200个字符。
  app_auth_api.authed_apps.[N].app_secret
    string    APP密钥。
  app_auth_api.authed_apps.[N].app_type
    string    APP类型。枚举值如下：
    - APIC：该APP注册在roma connect网关上
    - APIG：该APP注册在共享API网关上
    - DEDICATE_APIG：该APP注册在专享API网关上
  app_auth_api.authed_apps.[N].bounded_api_count
    integer    APP绑定API数量。
  app_auth_api.authed_apps.[N].created_at
    integer    APP创建时间。
  app_auth_api.authed_apps.[N].project_id
    string    项目ID。
  app_auth_api.authed_apps.[N].updated_at
    integer    APP更新时间。
  app_auth_api.authed_apps.[N].user_id
    string    APP创建用户ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_auth_api": {
    "api_id": "string",
    "authed_apps": [
      {
        "app_codes": [
          "1f5f6cb703864cc580d1ba2cdfd77a271a74eee8e5a242e8b5adc009f77a8b2a"
        ],
        "app_id": "54d9104db9e7418f9138980da63a857f",
        "app_key": "151f1f4dfb20445b97326bde3db0c515",
        "app_name": "app_for_9332aab245ea4d56871e75d6966aa274",
        "app_remark": "app for user op_svc_modelarts_container0",
        "app_secret": "0080fa74e6214d0c8d1b2cb01d9d7708",
        "app_type": "APIG",
        "bounded_api_count": 0,
        "created_at": 1574946998167,
        "project_id": "string",
        "updated_at": 1574946998167,
        "user_id": "9332aab245ea4d56871e75d6966aa274"
      }
    ]
  },
  "enable_app_auth": true
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
