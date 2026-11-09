# CreateDdmInstance

购买创建DDM实例

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --available_zones.[N]
    required    array<string>    body    可用区。
  --engine_version
    required    string    body    引擎版本。
  --flavor_ref
    required    string    body    规格。
  --name
    required    string    body    实例名称。
  --node_num
    required    integer    body    节点数量。
  --security_group_id
    required    string    body    安全组id。
  --subnet_id
    required    string    body    子网id。
  --vpc_id
    required    string    body    虚拟私有云id。
  --admin_user_name
    optional    string    body    账号。
  --admin_user_password
    optional    string    body    密码。
  --charge_info.charge_mode
    optional    string    body    付费模式。
  --charge_info.is_auto_pay
    optional    boolean    body    是否自动支付。
  --charge_info.is_auto_renew
    optional    boolean    body    是否自动续费。
  --charge_info.period_num
    optional    integer    body    使用周期。
  --charge_info.period_type
    optional    string    body    周期模式。
  --enterprise_project_id
    optional    string    body    企业项目id。
  --param_group_id
    optional    string    body    参数组id。
  --time_zone
    optional    string    body    时区。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DDM CreateDdmInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM CreateDdmInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "admin_user_name": "string",
    "admin_user_password": "string",
    "available_zones": [
      {}
    ],
    "charge_info": {
      "charge_mode": "string",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 0,
      "period_type": "string"
    },
    "engine_version": "string",
    "enterprise_project_id": "string",
    "flavor_ref": "string",
    "name": "string",
    "node_num": 0,
    "param_group_id": "string",
    "security_group_id": "string",
    "subnet_id": "string",
    "time_zone": "string",
    "vpc_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DDM CreateDdmInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    任务ID。
  order_id
    string    订单号，创建包年/包月实例时返回该参数。
  id
    string    实例ID。创建按需付费实例时返回该参数。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "id": "e90bc6739a3c4666a577c3fa1524dac2in09",
  "job_id": "1eb697c0-1842-43a3-8671-f562d0385cb9"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
