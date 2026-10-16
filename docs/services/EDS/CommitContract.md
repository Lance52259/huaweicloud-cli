# CommitContract

提交合约

- 云服务：EDS（EDS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eds/instances/{{instance_id}}/connectors/{{connector_id}}/contracts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connector_id
    required    string    path    连接器ID,指定数据交换平台下连接器的ID
  --instance_id
    required    string    path    实例ID,开通的数据交换平台实例ID
  --approver_id
    optional    string    body    审批人ID
  --approver_name
    optional    string    body    审批人名称
  --contract_description
    optional    string    body    合约描述
  --contract_name
    optional    string    body    合约名称
  --offer_id
    optional    string    body    offer ID
  --offer_name
    optional    string    body    offer 名称
  --owner_connector_id
    optional    string    body    提供者连接器ID
  --owner_connector_name
    optional    string    body    提供者连接器名称
  --subscribe_connector_id
    optional    string    body    订阅连接器ID
  --subscribe_connector_name
    optional    string    body    订阅连接器名称
  --subscriber_id
    optional    string    body    订阅人id
  --subscriber_name
    optional    string    body    订阅人名称
  --use_control_policies.[N].action
    optional    string    body    限制使用的操作
  --use_control_policies.[N].additional_attributes.{*}
    optional    string    body    策略的扩展属性
  --use_control_policies.[N].application.[N]
    optional    array<string>    body    限制应用列表
  --use_control_policies.[N].how_many
    optional    integer    body    限制使用次数
  --use_control_policies.[N].when
    optional    object    body    限制使用时间
  --use_control_policies.[N].where.[N]
    optional    array<string>    body    限制地点列表
  --use_control_policies.[N].who.[N]
    optional    array<string>    body    限制用户列表
```

## 请求示例

1. 执行 `hcloud EDS CommitContract --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EDS CommitContract --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "approver_id": "value",
    "approver_name": "value",
    "contract_description": "value",
    "contract_name": "value",
    "offer_id": "value",
    "offer_name": "value",
    "owner_connector_id": "value",
    "owner_connector_name": "value",
    "subscribe_connector_id": "value",
    "subscribe_connector_name": "value",
    "subscriber_id": "value",
    "subscriber_name": "value",
    "use_control_policies": [
      {
        "action": "value",
        "additional_attributes": {
          "{*}": "value"
        },
        "application": [
          {}
        ],
        "how_many": 1,
        "when": "value",
        "where": [
          {}
        ],
        "who": [
          {}
        ]
      }
    ]
  },
  "path": {
    "connector_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud EDS CommitContract --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  contract_id
    string    合约ID
  contract_name
    string    合约名称
  result_code
    string    合约操作结果返回码
  result_description
    string    合约操作结果描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "contract_id": "string",
  "contract_name": "string",
  "result_code": "string",
  "result_description": "string"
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
