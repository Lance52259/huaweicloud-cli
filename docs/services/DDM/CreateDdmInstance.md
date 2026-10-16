# CreateDdmInstance

购买创建DDM实例

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud DDM CreateDdmInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM CreateDdmInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "admin_user_name": "value",
    "admin_user_password": "value",
    "available_zones": [
      {}
    ],
    "charge_info": {
      "charge_mode": "value",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 1,
      "period_type": "value"
    },
    "engine_version": "value",
    "enterprise_project_id": "value",
    "flavor_ref": "value",
    "name": "value",
    "node_num": 1,
    "param_group_id": "value",
    "security_group_id": "value",
    "subnet_id": "value",
    "time_zone": "value",
    "vpc_id": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DDM CreateDdmInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
