# ListAgency

查询用用户服务委托详情是否满足系统所需权限。

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`GET /v1/agency`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --policy_type
    optional    string    query    策略类型。支持模糊匹配
```

## 请求示例

```bash
hcloud DataArtsFabric ListAgency --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agency_name
    string    委托名称
  authorized
    boolean    授权与否。如果用户的服务委托权限包含系统所需要的委托权限返回true，否则返回false。
  agency_policies.[N].policy_type
    string    权限类型列表，使用Fabric的功能，可能需要授权一些权限策略，可以在policy_types中加入策略类型来授权权限。FABRIC_COMMON_POLICY：基础通用服务相关权限策略，是委托必需的权限策略；FABRIC_SMN_POLICY：消息通知功能相关权限策略，用来将系统通知消息转发到SMN；FABRIC_LAKEFORMATION_POLICY：LakeFormation功能相关权限策略；FABRIC_AOM_POLICY：AOM功能相关权限策略。
  agency_policies.[N].is_required
    boolean    是否是必需的。
  agency_policies.[N].is_enable
    boolean    是否已开启。
  agency_policies.[N].actions.[N]
    array<string>    权限列表
  agency_policies.[N].description
    string    策略描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency_name": "admin_trust",
  "agency_policies": [
    {
      "actions": [
        "lakeformation:instance:show"
      ],
      "description": "使用Fabric过程中需要获取一些必要的权限",
      "is_enable": true,
      "is_required": false,
      "policy_type": "FABRIC_COMMON_POLICY"
    }
  ],
  "authorized": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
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
  "error": {
    "code": "403",
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": 403,
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "common.01000001",
  "error_msg": "response status exception, code: 404"
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
