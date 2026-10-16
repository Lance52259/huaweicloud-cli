# ShowContract

查询合约

- 云服务：EDS（EDS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eds/instances/{{instance_id}}/connectors/{{connector_id}}/contracts/{{contract_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connector_id
    required    string    path    连接器ID,指定数据交换平台下连接器的ID
  --contract_id
    required    string    path    合约ID
  --instance_id
    required    string    path    实例ID,开通的数据交换平台实例ID
```

## 请求示例

```bash
hcloud EDS ShowContract --cli-profile=profileName --project_id=value --connector_id=value --contract_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  contract_name
    string    合约名称
  contract_description
    string    合约描述
  owner_connector_id
    string    提供者连接器ID
  owner_connector_name
    string    提供者连接器名称
  subscribe_connector_id
    string    订阅连接器ID
  subscribe_connector_name
    string    订阅连接器名称
  subscriber_name
    string    订阅人名称
  subscriber_id
    string    订阅人id
  approver_id
    string    审批人ID
  approver_name
    string    审批人名称
  offer_id
    string    offer ID
  offer_name
    string    offer 名称
  use_control_policies.[N].action
    string    限制使用的操作
  use_control_policies.[N].when
    object    限制使用时间
  use_control_policies.[N].how_many
    integer    限制使用次数
  use_control_policies.[N].where.[N]
    array<string>    限制地点列表
  use_control_policies.[N].who.[N]
    array<string>    限制用户列表
  use_control_policies.[N].application.[N]
    array<string>    限制应用列表
  use_control_policies.[N].additional_attributes.{*}
    string    策略的扩展属性
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "approver_id": "string",
  "approver_name": "string",
  "contract_description": "string",
  "contract_name": "string",
  "offer_id": "string",
  "offer_name": "string",
  "owner_connector_id": "string",
  "owner_connector_name": "string",
  "subscribe_connector_id": "string",
  "subscribe_connector_name": "string",
  "subscriber_id": "string",
  "subscriber_name": "string",
  "use_control_policies": [
    {
      "action": "VIEW",
      "additional_attributes": {
        "{*}": "string"
      },
      "application": [
        "string"
      ],
      "how_many": 0,
      "when": {},
      "where": [
        "string"
      ],
      "who": [
        "string"
      ]
    }
  ]
}
```
### 错误响应示例（HTTP 400）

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
