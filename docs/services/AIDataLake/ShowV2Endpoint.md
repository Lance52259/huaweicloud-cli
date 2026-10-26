# ShowV2Endpoint

列举工作空间下的端点详情。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/endpoints/{{endpoint_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --endpoint_id
    required    string    path    **参数解释**：端点ID，可通过[查询端点列表](ListV2Endpoints.xml)获取端点ID。
    **约束限制**：不涉及。 
    **取值范围**：长度为32-36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：**参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。 
    **取值范围**：长度为32-36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ShowV2Endpoint --cli-profile=profileName --endpoint_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  capacity
    string    **参数解释**：计算资源容量配置。
  capacity.maximum_capacity
    integer    **参数解释**：资源数量。CPU资源单位为核，GPU/NPU资源单位为个。
    **约束限制**：不涉及。
    **取值范围**：1~10000。
    **默认取值**：不涉及。
  capacity.minimum_capacity
    integer    **参数解释**：最小资源数量。CPU资源单位为核，GPU/NPU资源单位为个。
    **约束限制**：不涉及。
    **取值范围**：0~10000，小于等于maximum_capacity。
    **默认取值**：不涉及。
  capacity.spec_code
    string    **参数解释**：资源规格。获取方式：从规格列表查询获取。
    **约束限制**：预留资源和混合模式端点此参数必填。端点创建后此参数不支持变更。
    **取值范围**：支持英文字母、数字、小数点及连字符，长度为1~64个字符。
    **默认取值**：不涉及。
  capacity.type
    string    **参数解释**：资源类型。
    **约束限制**：不涉及。
    **取值范围**：
      - CPU：中央处理器。
      - GPU：图形处理器。
      - NPU：神经网络处理器。
    **默认取值**：不涉及。
  capacity.use_ondemand_resource
    boolean    **参数解释**：容量是否使用弹性资源。
    **约束限制**：端点创建后此参数不支持变更。
    **取值范围**：
      - true：使用弹性资源。
      - false：不使用弹性资源。
    **默认取值**：false。
  compute_id
    string    -
  create_time
    string    -
  creator
    string    **参数解释**：资源所有者信息。
  creator.domain_id
    string    **参数解释**：租户ID。
    **取值范围**：支持英文字母、数字及中划线，长度为1~64个字符。
  creator.domain_name
    string    **参数解释**：租户名称。
    **取值范围**：支持中文字符、英文字母、数字及特殊字符，长度为1~64个字符。
  creator.user_id
    string    **参数解释**：用户ID。
    **取值范围**：支持英文字母、数字及中划线，长度为1~64个字符。
  creator.user_name
    string    **参数解释**：用户名称。
    **取值范围**：支持英文字母、数字、下划线的组合，长度为1~64个字符。
  credential
    string    **参数解释**：Endpoint级别用户委托名称，用于Endpoint的存储等配置权限认证，以及作为作业运行时的默认委托。
  credential.agency_name
    string    **参数解释**：Endpoint级别用户委托名称，用于Endpoint的存储等配置权限认证，以及作为作业运行时的默认委托。
    **约束限制**：不涉及。
    **取值范围**：支持英文字母、数字及特殊字符，长度为1~64个字符。
    **默认取值**：不涉及。
  description
    string    **参数解释**：资源描述信息。
    **取值范围**：长度为0~1000个字符，支持中文字符、英文字母、数字及特殊字符。
  display_name
    string    **参数解释**：端点显示名称。
    **取值范围**：长度为1~63个字符，支持小写字母、数字、中划线、汉字。
  engine
    object    **参数解释**：引擎配置。
  error
    string    **参数解释**：失败时返回的文本消息内容，包含错误码、错误描述。
  error.error_code
    string    **参数解释**：失败状态时的错误编码。
    **取值范围**：支持英文字母、数字、小数点及下划线，长度为0~36个字符。
  error.error_msg
    string    **参数解释**：失败状态时的错误信息。
    **取值范围**：支持中文字符、英文字母、数字及特殊字符，长度为0~1024个字符。
  id
    string    **参数解释**：端点ID。
    **取值范围**：长度为1~36的英文字符、数字和中划线的组合。
  name
    string    **参数解释**：端点名称。
    **取值范围**：支持小写字母、数字、中划线，必须字母开头、字母或数字结尾，长度为1~63个字符。
  resource_type
    string    **参数解释**：资源使用模式。
    **取值范围**：
      - RESERVED：预留资源。
      - ONDEMAND：按需弹性。
      - HYBRID：混合模式。
  status
    string    **参数解释**：Endpoint状态。
    **约束限制**：不涉及。
    **取值范围**：
      - CREATING：创建中。
      - RUNNING：运行中。
      - CREATE_FAILED：创建失败。
      - DELETING：删除中。
      - DELETED：已删除。
      - UPDATING：更新中。
      - UPDATE_FAILED：更新失败。
      - DELETE_FAILED：删除失败。
      - FROZEN：冻结。
      - TRIAL_ENDED：试用结束。
      - ON_DEMAND_FROZEN：按需冻结。
    **默认取值**：不涉及。
  tags
    array    **参数解释**：资源标签列表，每个元素为一个ResourceTag对象，包含key（标签键）和value（标签值）字段。
  tags.key
    string    **参数解释**：资源标签的键。
    **约束限制**：不能以空格开头或结尾，也不能以_sys_开头。
    **取值范围**：长度1~128的多语言字母、空格、数字、下划线、点、冒号、斜杠、等号、加号、减号、@符号组合。
    **默认取值**：不涉及。
  tags.value
    string    **参数解释**：资源标签的值。
    **约束限制**：不涉及。
    **取值范围**：长度0~255的多语言字母、空格、数字、下划线、点、冒号、斜杠、等号、加号、减号、@符号组合。
    **默认取值**：不涉及。
  update_time
    string    -
  lts_config
    string    **参数解释**：LTS（云日志服务）配置。
    **约束限制**：不涉及。
  lts_config.enable
    boolean    **参数解释**：是否开启LTS日志。
    **约束限制**：不涉及。
    **取值范围**：
      - true：开启。
      - false：不开启。
    **默认取值**：false。
  lts_config.lts_group_id
    string    **参数解释**：LTS日志组ID，可在云日志服务LTS控制台日志管理页面的日志组列表查看。
    **约束限制**：enable为true的时候需要配置。
    **取值范围**：长度为1~36个字符，支持英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  lts_config.lts_stream_id
    string    **参数解释**：LTS日志流ID，可在云日志服务LTS控制台日志管理页面的日志组列表展开查看对应的日志流。
    **约束限制**：enable为true的时候需要配置。
    **取值范围**：长度为1~36个字符，支持英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  prometheus_config
    string    **参数解释**：AOM接入配置。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  prometheus_config.aom_prometheus_id
    string    **参数解释**：AOM Prometheus实例ID，可通过AOM管理控制台或查询AOM Prometheus实例列表接口获取。
    **约束限制**：不涉及。
    **取值范围**：长度为0~256个字符，支持英文字符、数字、中划线和下划线的组合。
    **默认取值**：不涉及。
  prometheus_config.enable
    boolean    **参数解释**：是否接入AOM。
    **约束限制**：不涉及。
    **取值范围**：
      - true：接入AOM。
      - false：不接入AOM。
    **默认取值**：false。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "capacity": [
    {
      "maximum_capacity": 1000,
      "minimum_capacity": 0,
      "spec_code": "xxx",
      "type": "CPU",
      "use_ondemand_resource": true
    }
  ],
  "compute_id": "03141229-84cd-4b1b-9733-dd124320c125",
  "create_time": "2025-01-10T03:37:12.000+00:00",
  "creator": {
    "domain_id": "string",
    "domain_name": "string",
    "user_id": "string",
    "user_name": "string"
  },
  "credential": {
    "agency_name": ""
  },
  "description": "这是一个测试资源",
  "display_name": "endpoint1",
  "engine": {},
  "error": {
    "error_code": "string",
    "error_msg": "string"
  },
  "id": "b935d0ef-f4eb-4b95-aff1-9d33ae9f57b6",
  "lts_config": {
    "enable": true,
    "lts_group_id": "log-group-001",
    "lts_stream_id": "log-stream-001"
  },
  "name": "endpoint1",
  "prometheus_config": {
    "aom_prometheus_id": "prometheus-001",
    "enable": false
  },
  "resource_type": "RESERVED",
  "status": "string",
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    }
  ],
  "update_time": "2025-01-10T03:37:12.000+00:00"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
