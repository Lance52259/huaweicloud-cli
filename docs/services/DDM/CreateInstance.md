# CreateInstance

创建一个DDM实例。

DDM运行于虚拟私有云。申请DDM实例前，需保证有可用的虚拟私有云，并且已配置好子网与安全组。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance.available_zones.[N]
    required    array<string>    body    可用区code。取值非空，请参见地区和终端节点(https://developer.huaweicloud.com/endpoint?DDM)。
  --instance.engine_id
    required    string    body    引擎ID。
  --instance.flavor_id
    required    string    body    规格ID。
  --instance.name
    required    string    body    DDM实例名称，命名要求如下。
    - 长度为4-64个字符。
    - 必须以字母开头。
    - 可以包含字母、数字、中划线，不能包含其它特殊字符。
  --instance.node_num
    required    integer    body    节点个数。
  --instance.security_group_id
    required    string    body    安全组ID。
  --instance.subnet_id
    required    string    body    子网ID。
  --instance.vpc_id
    required    string    body    虚拟私有云的ID。
  --extend_param.charge_mode
    optional    string    body    计费模式，取值范围：
    - prePaid：预付费，即包年/包月。
    - postPaid：后付费，即按需付费。
    默认值为postPaid。
  --extend_param.is_auto_pay
    optional    string    body    下单订购后，是否自动从客户的账户的余额中支付，取值范围：
    - “true”：是（自动从客户账户的余额中支付）。
    - “false”：否（需要客户手动支付）。
    “charge_mode”参数配置为“prePaid”时该参数有效，不传该字段时默认为客户手动支付。"
  --extend_param.is_auto_renew
    optional    string    body    是否自动续订，取值范围：
    - “true”：自动续订。
    - “false”：不自动续订。
    “charge_mode”参数配置为“prePaid”时该参数有效，不传该字段时默认为不自动续订。"
  --extend_param.period_num
    optional    integer    body    订购周期数，取值范围：
    - period_type=month（周期类型为月）时，取值为[1，9]。
    - period_type=year（周期类型为年）时，取值为1。
    “charge_mode”参数配置为“prePaid”时该参数有效且为必选值。
  --extend_param.period_type
    optional    string    body    订购周期类型，取值范围：
    - month：月。
    - year：年。
    “charge_mode”参数配置为“prePaid”时该参数有效且为必选值。
  --instance.admin_user_name
    optional    string    body    管理员账号用户名。
    - 长度为1-32个字符。
    - 必须以字母开头。
    - 可以包含字母，数字、下划线，不能包含其它特殊字符。
  --instance.admin_user_password
    optional    string    body    管理员账号密码。
    - 长度为8~32位。
    - 必须是大写字母（A~Z）、小写字母（a~z）、数字（0~9）、特殊字符~!@#%^*-_=+?的组合。
    建议您输入高强度密码，以提高安全性，防止出现密码被暴力破解等安全风险。
  --instance.enterprise_project_id
    optional    string    body    企业项目ID。
  --instance.param_group_id
    optional    string    body    参数组ID.
  --instance.time_zone
    optional    string    body    UTC时区。默认为UTC。取值范围："UTC","UTC-12:00","UTC-11:00","UTC-10:00","UTC-09:00", "UTC-08:00", "UTC-07:00", "UTC-06:00", "UTC-05:00", "UTC-04:00", "UTC-03:00", "UTC-02:00", "UTC-01:00", "UTC+01:00", "UTC+02:00", "UTC+03:00", "UTC+04:00", "UTC+05:00", "UTC+06:00", "UTC+07:00", "UTC+08:00", "UTC+09:00", "UTC+10:00", "UTC+11:00", "UTC+12:00"
```

## 请求示例

1. 执行 `hcloud DDM CreateInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM CreateInstance --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "extend_param": {
      "charge_mode": "value",
      "is_auto_pay": "value",
      "is_auto_renew": "value",
      "period_num": 1,
      "period_type": "value"
    },
    "instance": {
      "admin_user_name": "value",
      "admin_user_password": "value",
      "available_zones": [
        {}
      ],
      "engine_id": "value",
      "enterprise_project_id": "value",
      "flavor_id": "value",
      "name": "value",
      "node_num": 1,
      "param_group_id": "value",
      "security_group_id": "value",
      "subnet_id": "value",
      "time_zone": "value",
      "vpc_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DDM CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    实例ID，创建按需付费实例时返回该参数。
  order_id
    string    订单号，创建包年/包月实例时返回该参数。
  job_id
    string    任务id，创建按需付费实例时返回该参数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": null,
  "order_id": "CS1810251738L8VVD"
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
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
