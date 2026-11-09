# CreateDedicatedHost

分配一台或多台专属主机，需要设置实例规格、所属AZ、数量等参数。

- 云服务：DeH（DeH）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/dedicated-hosts`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    required    string    body    专属主机所属AZ。
  --host_type
    required    string    body    专属主机类型。
  --name
    required    string    body    专属主机名称。
  --quantity
    required    integer    body    待分配的专属主机数量。
  --auto_placement
    optional    string    body    在创建云服务器时（未指定专属主机ID），是否允许云服务器自动分配在一台可用的专属主机上。
    取值范围：“on”或“off”。
    默认值：“on”。
  --extend_param.charging_mode
    optional    string    body    专属主机计费模式，不传该参数时默认为postPaid。
    - prePaid：包周期
    - postPaid：按需
  --extend_param.enterprise_project_id
    optional    string    body    企业项目ID。
  --extend_param.is_auto_pay
    optional    boolean    body    是否自动支付。
  --extend_param.is_auto_renew
    optional    boolean    body    是否自动续费。
  --extend_param.period_num
    optional    integer    body    订购周期数，大于0的整数，当charging_mode为prePaid时生效，且该字段必选。
  --extend_param.period_type
    optional    string    body    订购周期类型。
    - month：包月
    - year：包年
  --tags.[N].key
    optional    string    body    键。
    长度不超过36个Unicode字符。
    不能为空。
    不能包含以下ASCII非打印字符：“=”,“*”,“<”,“>”,“\”,“|”,“/”,“,”。
  --tags.[N].value
    optional    string    body    值。
    长度不超过43个Unicode字符。
    不能包含以下ASCII非打印字符：“=”,“*”,“<”,“>”,“\”,“|”,“/”,“,”。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DeH CreateDedicatedHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DeH CreateDedicatedHost --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auto_placement": "off",
    "availability_zone": "string",
    "extend_param": {
      "charging_mode": "string",
      "enterprise_project_id": "string",
      "is_auto_pay": true,
      "is_auto_renew": true,
      "period_num": 0,
      "period_type": "string"
    },
    "host_type": "string",
    "name": "string",
    "quantity": 0,
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DeH CreateDedicatedHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  job_id
    string    分配专属主机的Job ID。
  order_id
    string    分配包周期专属主机的订单ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "jobId": "ff80808294ede1ae0194ee0cfbe30004"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
