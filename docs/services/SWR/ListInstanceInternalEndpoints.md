# ListInstanceInternalEndpoints

获取内网访问列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/internal-endpoints`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --limit
    optional    integer    query    返回条数，默认为100，最大值为100。**注意：offset和limit参数需要配套使用。**
  --offset
    optional    integer    query    起始索引，默认值为0。**注意：offset和limit参数需要配套使用。**
```

## 请求示例

```bash
hcloud SWR ListInstanceInternalEndpoints --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  internal_endpoints.[N].id
    string    内网访问ID
  internal_endpoints.[N].vpcep_endpoint_id
    string    VPC端点的ID
  internal_endpoints.[N].project_id
    string    项目ID
  internal_endpoints.[N].project_name
    string    项目名称
  internal_endpoints.[N].vpc_id
    string    VPC的ID
  internal_endpoints.[N].vpc_name
    string    VPC的名称
  internal_endpoints.[N].vpc_cidr
    string    VPC的CIDR范围
  internal_endpoints.[N].subnet_id
    string    子网的ID
  internal_endpoints.[N].subnet_name
    string    子网的名称
  internal_endpoints.[N].subnet_cidr
    string    子网的CIDR范围
  internal_endpoints.[N].endpoint_ip
    string    端点的IP地址
  internal_endpoints.[N].description
    string    访问控制的描述信息
  internal_endpoints.[N].status
    string    访问控制的状态
  internal_endpoints.[N].status_text
    string    访问控制的状态信息
  internal_endpoints.[N].created_at
    string    访问控制的创建时间
  total
    integer    内网访问总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "internal_endpoints": [
    {
      "created_at": "2023-10-01T12:34:56Z",
      "description": "用于内部网络通信的端点",
      "endpoint_ip": "10.0.1.100",
      "id": "ep-12345678",
      "project_id": "prj-abc12345",
      "project_name": "example-project",
      "status": "active",
      "status_text": "端点已成功创建并运行",
      "subnet_cidr": "10.0.1.0/24",
      "subnet_id": "subnet-5678abcd",
      "subnet_name": "example-subnet",
      "vpc_cidr": "10.0.0.0/16",
      "vpc_id": "vpc-12345678",
      "vpc_name": "example-vpc",
      "vpcep_endpoint_id": "vpcep-abc12345"
    }
  ],
  "total": 1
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
