# ListRoutingFlowControlPolicy

应用服务器可调用此接口查询在物联网平台设置的数据流转流控策略列表。

- 云服务：IoTDA（IoTDA）
- 接口版本：v5
- 请求方式：`GET /v5/iot/{{project_id}}/routing-rule/flowcontrol-policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Instance-Id
    optional    string    header    **参数说明**：实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。您可以在IoTDA管理控制台界面，选择左侧导航栏“总览”页签查看当前实例的ID。
  --limit
    optional    integer    query    **参数说明**：分页查询时每页显示的记录数。默认每页10条记录，最大设定每页50条记录。
    **取值范围**：1-50的整数，默认值为10。
  --marker
    optional    string    query    **参数说明**：上一次分页查询结果中最后一条记录的ID，在上一次分页查询时由物联网平台返回获得。分页查询时物联网平台是按marker也就是记录ID降序查询的，越新的数据记录ID也会越大。若填写marker，则本次只查询记录ID小于marker的数据记录。若不填写，则从记录ID最大也就是最新的一条数据开始查询。如果需要依次查询所有数据，则每次查询时必须填写上一次查询响应中的marker值。
    **取值范围**：长度为24的十六进制字符串，默认值为ffffffffffffffffffffffff。
  --offset
    optional    integer    query    **参数说明**：表示从marker后偏移offset条记录开始查询。默认为0，取值范围为0-500的整数。当offset为0时，表示从marker后第一条记录开始输出。 - 限制offset最大值是出于API性能考虑，您可以搭配marker使用该参数实现翻页，例如每页50条记录，1-11页内都可以直接使用offset跳转到指定页，但到11页后，由于offset限制为500，您需要使用第11页返回的marker作为下次查询的marker，以实现翻页到12-22页。
    **取值范围**：0-500的整数，默认为0。
  --policy_name
    optional    string    query    **参数说明**：数据流转流控策略名称。
    **取值范围**：长度不超过256，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  --scope
    optional    string    query    **参数说明**：流控策略作用域。不携带该参数时，查询所有作用域流控策略；取值USER时，查询租户级流控策略；取值为CHANNEL时，查询转发通道级流控策略；取值为RULE时，查询转发规则级流控策略；取值为ACTION时，查询转发动作级流控策略。
  --scope_value
    optional    string    query    **参数说明**：流控策略作用域附加值。
    不携带scope参数或scope参数取值为USER时，可不携带该字段，查询租户级流控策略。
    scope参数取值为CHANNEL时，不携带该字段表示查询所有转发通道级流控策略，携带该字段表示查询该字段取值对应转发通道的流控策略。**取值范围**：HTTP_FORWARDING、DIS_FORWARDING、OBS_FORWARDING、AMQP_FORWARDING、DMS_KAFKA_FORWARDING。
    scope参数为RULE时，不携带该字段表示查询所有转发规则级流控策略，携带该字段表示查询该字段取值对应转发规则的流控策略。
    scope参数为ACTION时，不携带该字段表示查询所有转发动作级流控策略，携带该字段表示查询该字段取值对应转发动作的流控策略。
```

## 请求示例

1. 执行 `hcloud IoTDA ListRoutingFlowControlPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTDA ListRoutingFlowControlPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "policy_name": "value",
    "scope": "value",
    "scope_value": "value"
  }
}
```

```bash
hcloud IoTDA ListRoutingFlowControlPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  flowcontrol_policies.[N].policy_id
    string    **参数说明**：数据流转流控策略id，用于唯一标识一个数据流转流控策略，在创建数据流转流控策略时由物联网平台分配获得。
  flowcontrol_policies.[N].policy_name
    string    **参数说明**：数据流转流控策略名称。
    **取值范围**：长度不超过256，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  flowcontrol_policies.[N].description
    string    **参数说明**：用户自定义的数据流转流控策略描述。
    **取值范围**：长度不超过256，只允许中文、字母、数字、以及_?'#().,&%@!-等字符的组合。
  flowcontrol_policies.[N].scope
    string    **参数说明**：流控策略作用域.
    **取值范围**：
    - USER：租户级流控策略。
    - CHANNEL：转发通道级流控策略。
    - RULE：转发规则级流控策略。
    - ACTION：转发动作级流控策略。
  flowcontrol_policies.[N].scope_value
    string    **参数说明**：流控策略作用域附加值。
    scope取值为USER时，可不携带该字段，表示租户级流控。
    scope取值为CHANNEL时，**取值范围**：HTTP_FORWARDING、DIS_FORWARDING、OBS_FORWARDING、AMQP_FORWARDING、DMS_KAFKA_FORWARDING。
    scope取值为RULE时，该字段为对应的ruleId。
    scope取值为ACTION时，该字段为对应的actionId。
  flowcontrol_policies.[N].limit
    integer    **参数说明**：数据转发流控大小。单位为tps，取值范围为1~1000的整数，默认为1000.
  count
    integer    满足查询条件的记录总数。
  marker
    string    本次分页查询结果中最后一条记录的ID，可在下一次分页查询时使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 10,
  "flowcontrol_policies": [
    {
      "description": "description",
      "limit": 10,
      "policy_id": "adadd5cb-6383-4b5b-a65c-f8c92fdf3c34",
      "policy_name": "policyName",
      "scope": "CHANNEL",
      "scope_value": "HTTP_FORWARDING"
    }
  ],
  "marker": "5c90fa7d3c4e4405e8525079"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
