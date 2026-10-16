# ListInstanceStatistics

获取实例统计数据

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
```

## 请求示例

```bash
hcloud SWR ListInstanceStatistics --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  storage_used
    integer    已用存储空间
  total_namespace_count
    integer    命名空间的总数
  total_image_count
    integer    镜像的总数
  namespace_quota
    integer    命名空间的配额
  image_repo_quota
    integer    镜像的配额
  replica_policy_quota
    integer    镜像同步策略的配额
  retention_policy_quota
    integer    镜像老化策略的配额
  notify_policy_quota
    integer    触发器的配额
  replica_registry_quota
    integer    镜像同步的目标仓库配额
  sign_policy_quota
    integer    镜像签名策略的配额
  replica_policy_count
    integer    镜像同步策略总数
  retention_policy_count
    integer    镜像老化策略的总数
  notify_policy_count
    integer    触发器的总数
  replica_registry_count
    integer    镜像同步策略的目标仓库总数
  intranet_endpoint_quota
    integer    内网访问控制的配额
  intranet_endpoint_count
    integer    内网访问控制的总数
  long_term_quota
    integer    长期登录指令的配额
  sign_policy_count
    integer    镜像签名策略的总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "image_repo_quota": 5000,
  "intranet_endpoint_count": 50,
  "intranet_endpoint_quota": 100,
  "long_term_quota": 500,
  "namespace_quota": 10000,
  "notify_policy_count": 2,
  "notify_policy_quota": 5,
  "replica_policy_count": 10,
  "replica_policy_quota": 20,
  "replica_registry_count": 1,
  "replica_registry_quota": 2,
  "retention_policy_count": 5,
  "retention_policy_quota": 10,
  "sign_policy_count": 5,
  "sign_policy_quota": 10,
  "storage_used": 1073741824,
  "total_image_count": 100,
  "total_namespace_count": 10
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
