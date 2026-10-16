# ListInstance

查询实例列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    企业项目ID
  --limit
    optional    integer    query    返回条数，默认为100，最大值为100。**注意：offset和limit参数需要配套使用。**
  --offset
    optional    integer    query    起始索引，默认为0。**注意：offset和limit参数需要配套使用。**
  --status
    optional    string    query    实例状态, Initial, Creating, Running, Unavailable
```

## 请求示例

1. 执行 `hcloud SWR ListInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud SWR ListInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].id
    string    实例ID
  instances.[N].name
    string    实例名称
  instances.[N].description
    string    实例描述
  instances.[N].vpc_id
    string    用户虚拟私有云ID
  instances.[N].subnet_id
    string    用户子网的网络ID
  instances.[N].spec
    string    实例规格
  instances.[N].version
    string    实例版本
  instances.[N].charge_mode
    string    实例计费模式
  instances.[N].access_address
    string    访问地址
  instances.[N].created_at
    string    实例创建时间
  instances.[N].updated_at
    string    实例更新时间
  instances.[N].expires_at
    string    实例过期时间
  instances.[N].status
    string    实例状态
  instances.[N].obs_bucket_name
    string    obs桶名称
  instances.[N].project_id
    string    项目ID
  instances.[N].enterprise_project_id
    string    企业项目ID
  instances.[N].user_def_obs
    boolean    是否为用户指定obs桶
  instances.[N].product_id
    string    产品ID
  instances.[N].order_id
    string    订单ID，包周期预留字段
  instances.[N].vpc_name
    string    VPC的名称
  instances.[N].vpc_cidr
    string    VPC的可用子网的范围
  instances.[N].subnet_name
    string    VPC的子网名称
  instances.[N].subnet_cidr
    string    子网的网段
  instances.[N].vpcep_service_id
    string    实例对应的VPC终端节点服务ID
  total
    integer    实例总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "access_address": "762165ca-132e-4915-b6be-9a2b9d03d19d.cer.cn-north-7.myhuaweicloud.com",
      "charge_mode": "postPaid",
      "created_at": "2020-11-21T08:49:30.316Z",
      "description": "",
      "expires_at": "0001-01-01T00:00:00Z",
      "id": "c6bc8d38-e14d-4767-a5c1-d55db63a2fb4",
      "name": "first-blood",
      "spec": "basic",
      "status": "Running",
      "subnet_id": "6b638754-2b95-47d7-9f90-632c8706ece7",
      "updated_at": "2020-11-21T08:49:30.316Z",
      "version": "v1",
      "vpc_id": "0d09f1bc-95fb-4e04-90c6-1ac60daa2c07"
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
