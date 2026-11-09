# CreateOrUpdateRemediationConfiguration

创建或更新合规规则修正配置。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`PUT /v1/resource-manager/domains/{{domain_id}}/policy-assignments/{{policy_assignment_id}}/remediation-configuration`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
  --policy_assignment_id
    required    string    path    规则ID
  --resource_parameter.resource_id
    required    string    body    传入resourceID的参数名称。
  --target_id
    required    string    body    修正执行的目标ID。如果修正方式为fgs，则该值为函数工作流的函数urn；如果修正方式为rfs，则该值为资源编排服务的模板name与版本号，两者以/分割，如果没有指定默认V1。
  --target_type
    required    string    body    合规规则修正执行的方式。
  --auth_type
    optional    string    body    合规规则修正配置的权限方式。
  --auth_value
    optional    string    body    合规规则修正配置的权限信息。
  --automatic
    optional    boolean    body    是否为自动修正。
  --maximum_attempts
    optional    integer    body    指定时间内修正的最大尝试次数。
  --retry_attempt_seconds
    optional    integer    body    用于防止循环修正的时间窗口，如果在指定时间内进行了自动修正的最大尝试次数，则将资源添加至修正例外。
  --static_parameter.[N].var_key
    optional    string    body    参数名称。
  --static_parameter.[N].var_value
    optional    object    body    参数的值。
  --target_project_id
    optional    string    body    修正执行的目标的projectId。如果修正方式为RFS，该字段为空则Config服务会默认配置北京四（中国站）或香港一（国际站）的主projectId；如果修正方式为FGS，该字段为空则Config服务会根据实例urn自动配置。指定target_region_id字段则该字段必选。
  --target_region_id
    optional    string    body    修正执行的目标的regionId。如果修正方式为RFS，该字段为空则Config服务会默认配置北京四（中国站）或香港一（国际站）的regionId；如果修正方式为FGS，该字段为空则Config服务会根据实例urn自动配置。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Config CreateOrUpdateRemediationConfiguration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config CreateOrUpdateRemediationConfiguration --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auth_type": "agency",
    "auth_value": "string",
    "automatic": true,
    "maximum_attempts": 0,
    "resource_parameter": {
      "resource_id": "string"
    },
    "retry_attempt_seconds": 0,
    "static_parameter": [
      {
        "var_key": "string",
        "var_value": {}
      }
    ],
    "target_id": "string",
    "target_project_id": "string",
    "target_region_id": "string",
    "target_type": "fgs"
  },
  "path": {
    "domain_id": "value",
    "policy_assignment_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Config CreateOrUpdateRemediationConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  automatic
    boolean    是否为自动修正。
  target_type
    string    合规规则修正执行的方式。
  target_id
    string    修正执行的目标ID。如果修正方式为fgs，则该值为函数工作流的函数urn；如果修正方式为rfs，则该值为资源编排服务的模板name与版本号，两者以/分割，如果没有指定默认V1。
  target_region_id
    string    修正执行的目标的regionId。如果修正方式为RFS，该字段为空则Config服务会默认配置北京四（中国站）或香港一（国际站）的regionId；如果修正方式为FGS，该字段为空则Config服务会根据实例urn自动配置。指定target_project_id字段则该字段必选。
  target_project_id
    string    修正执行的目标的projectId。如果修正方式为RFS，该字段为空则Config服务会默认配置北京四（中国站）或香港一（国际站）的主projectId；如果修正方式为FGS，该字段为空则Config服务会根据实例urn自动配置。指定target_region_id字段则该字段必选。
  static_parameter.[N].var_key
    string    参数名称。
  static_parameter.[N].var_value
    object    参数的值。
  resource_parameter.resource_id
    string    传入resourceID的参数名称。
  maximum_attempts
    integer    指定时间内修正的最大尝试次数。
  retry_attempt_seconds
    integer    用于防止循环修正的时间窗口，如果在指定时间内进行了自动修正的最大尝试次数，则将资源添加至修正例外。
  auth_type
    string    合规规则修正配置的权限方式。
  auth_value
    string    合规规则修正配置的权限信息。
  created_at
    string    修正配置的创建时间。
  updated_at
    string    修正配置的更新时间。
  created_by
    string    创建者。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "auth_type": "agency",
  "auth_value": "agency_for_remediation",
  "automatic": false,
  "created_at": "2024-01-17T09:39:19Z",
  "created_by": "custom",
  "maximum_attempts": 5,
  "resource_parameter": [
    {
      "resource_id": "file_prefix"
    }
  ],
  "retry_attempt_seconds": 60,
  "static_parameter": [
    {
      "var_key": "kms_id",
      "var_value": "kms12345678"
    }
  ],
  "target_id": "urn:fss:region_id:project_id:function:default:function_name:latest",
  "target_type": "fgs",
  "updated_at": "2024-01-17T09:39:19Z"
}
```
### 错误响应示例（HTTP 400）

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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
