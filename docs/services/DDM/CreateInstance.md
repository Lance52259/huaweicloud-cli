# CreateInstance

创建一个DDM实例。

DDM运行于虚拟私有云。申请DDM实例前，需保证有可用的虚拟私有云，并且已配置好子网与安全组。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DDM CreateInstance --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM CreateInstance --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "extend_param": {
      "charge_mode": "prePaid",
      "is_auto_pay": "true",
      "is_auto_renew": "true",
      "period_num": 1,
      "period_type": "month"
    },
    "instance": {
      "admin_user_name": "root",
      "admin_user_password": "xxx",
      "available_zones": [
        {}
      ],
      "engine_id": "2325a707-0361-8be6-dd01-13474bbac437",
      "enterprise_project_id": "0",
      "flavor_id": "8f2e696c-a9c1-30bd-af90-25522bc67606",
      "name": "ddm-test-001",
      "node_num": 4,
      "param_group_id": "035b70ed-319b-4086-9fd7-xxxxxxxx",
      "security_group_id": "035b70ed-319b-4086-9fd7-62a2e8548b2e",
      "subnet_id": "f942f970-1a02-4eee-8927-xxxxxxxx",
      "time_zone": "UTC+08:00",
      "vpc_id": "e1d886ec-cfe7-4cd4-b748-fc55a10b4172"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DDM CreateInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
