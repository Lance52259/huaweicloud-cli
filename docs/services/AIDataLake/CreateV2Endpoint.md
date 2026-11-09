# CreateV2Endpoint

在工作空间下创建端点。此接口为异步接口，可通过[查询端点详情](ShowV2Endpoint.xml)接口获取操作结果。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/endpoints`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    **参数解释**：**参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。 
    **取值范围**：长度为32-36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --capacity.[N].maximum_capacity
    required    integer    body    **参数解释**：资源数量。CPU资源单位为核，GPU/NPU资源单位为个。
    **约束限制**：不涉及。
    **取值范围**：1~10000。
    **默认取值**：不涉及。
  --capacity.[N].minimum_capacity
    required    integer    body    **参数解释**：最小资源数量。CPU资源单位为核，GPU/NPU资源单位为个。
    **约束限制**：不涉及。
    **取值范围**：0~10000，小于等于maximum_capacity。
    **默认取值**：不涉及。
  --capacity.[N].type
    required    string    body    **参数解释**：资源类型。
    **约束限制**：不涉及。
    **取值范围**：
      - CPU：中央处理器。
      - GPU：图形处理器。
      - NPU：神经网络处理器。
    **默认取值**：不涉及。
  --engine
    required    string    body    **参数解释**：引擎配置。
    **约束限制**：type取值范围：SparkJob，SparkSql，RayJob，RayCluster，FlinkJob，AuraJob，AuraJobV2，RayService。
  --engine.staging_config
    required    string    body    **参数解释**：临时存储配置。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --name
    required    string    body    **参数解释**：端点名称。
    **约束限制**：不涉及。
    **取值范围**：支持小写字母、数字、中划线，必须字母开头、字母或数字结尾，长度为1~63个字符。
    **默认取值**：不涉及。
  --name
    required    string    body    **参数解释**：端点名称。
    **取值范围**：支持小写字母、数字、中划线，必须字母开头、字母或数字结尾，长度为1~63个字符。
  --resource_type
    required    string    body    **参数解释**：资源使用模式。
    **约束限制**：不涉及。
    **取值范围**：
      - RESERVED：预留资源。
      - ONDEMAND：按需弹性。
      - HYBRID：混合模式。
    **默认取值**：不涉及。
  --resource_type
    required    string    body    **参数解释**：资源使用模式。
    **约束限制**：不涉及。
    **取值范围**：
      - RESERVED：预留资源。
      - ONDEMAND：按需弹性。
      - HYBRID：混合模式。
    **默认取值**：不涉及。
  --capacity.[N].spec_code
    optional    string    body    **参数解释**：资源规格。获取方式：从规格列表查询获取。
    **约束限制**：预留资源和混合模式端点此参数必填。端点创建后此参数不支持变更。
    **取值范围**：支持英文字母、数字、小数点及连字符，长度为1~64个字符。
    **默认取值**：不涉及。
  --capacity.[N].use_ondemand_resource
    optional    boolean    body    **参数解释**：容量是否使用弹性资源。
    **约束限制**：端点创建后此参数不支持变更。
    **取值范围**：
      - true：使用弹性资源。
      - false：不使用弹性资源。
    **默认取值**：false。
  --compute_id
    optional    string    body    **参数解释**：计算资源ID。可通过[查询计算资源列表](ListV2Computes.xml)获取计算资源ID。
    **约束限制**：预留模式和混合模式端点必填。
    **取值范围**：长度为1~36个英文字母、数字和中划线的组合。
    **默认取值**：不涉及。
  --credential
    optional    string    body    **参数解释**：Endpoint级别用户委托名称，用于Endpoint的存储等配置权限认证，以及作为作业运行时的默认委托。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --credential.agency_name
    optional    string    body    **参数解释**：Endpoint级别用户委托名称，用于Endpoint的存储等配置权限认证，以及作为作业运行时的默认委托。
    **约束限制**：不涉及。
    **取值范围**：支持英文字母、数字及特殊字符，长度为1~64个字符。
    **默认取值**：不涉及。
  --description
    optional    string    body    **参数解释**：资源描述信息。
    **取值范围**：不允许输入感叹号、小于号、大于号、等号、与号、双引号、单引号、艾特符、井号、百分号、分号、左括号、右括号、竖线、星号、反斜杠。长度为0~512个字符。
  --description
    optional    string    body    **参数解释**：引擎端点描述信息。
    **约束限制**：不涉及。
    **取值范围**：长度为0~1000个字符，支持中文字符、英文字母、数字及特殊字符。
    **默认取值**：不涉及。
  --display_name
    optional    string    body    **参数解释**：端点显示名称。
    **取值范围**：长度为1~63个字符，支持字母、数字、中划线、汉字。
  --display_name
    optional    string    body    **参数解释**：端点显示名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1~63个字符，支持字母、数字、中划线、汉字。
    **默认取值**：不涉及。
  --engine.image
    optional    string    body    **参数解释**：镜像配置。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --engine.image.id
    optional    string    body    **参数解释**：镜像版本ID。可通过[查询自定义镜像版本列表](ListV2TenantImageVersions.xml)获取镜像版本ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文、数字、中划线的组合。
    **默认取值**：不涉及。
  --engine.image.version_id
    optional    string    body    **参数解释**：镜像版本ID。可通过[查询自定义镜像版本列表](ListV2TenantImageVersions.xml)获取镜像版本ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文、数字、中划线的组合。
    **默认取值**：不涉及。
  --engine.scheduling_config
    optional    string    body    **参数解释**：SparkJob调度配置。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --engine.scheduling_config.fifo_tolerance_seconds
    optional    integer    body    **参数解释**：FIFO允许并发时间（秒）。
    **约束限制**：不涉及。
    **取值范围**：0~3600。
    **默认取值**：300。
  --engine.scheduling_config.max_concurrent_jobs
    optional    integer    body    **参数解释**：端点最大并发作业数量。
    **约束限制**：不涉及。
    **取值范围**：1~1000。
    **默认取值**：200。
  --engine.scheduling_config.scheduling_policy
    optional    string    body    **参数解释**：作业调度策略，支持随机和先进先出。
    **约束限制**：不涉及。
    **取值范围**：
    - RANDOM：随机。
    - FIFO：先进先出。
    **默认取值**：RANDOM。
  --engine.spark_config.{*}
    optional    string    body    **参数解释**：Spark参数配置，Map的key为Spark配置参数名，value为对应的参数值。
    **约束限制**：最大数量为100。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --engine.staging_config.obs.agency_name
    optional    string    body    **参数解释**：委托名称。云服务将使用该委托操作OBS桶。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --engine.staging_config.obs.bucket_name
    optional    string    body    **参数解释**：OBS桶名称。该桶的类型必须是并行文件系统。
    **约束限制**：不涉及。
    **取值范围**：长度为3~63个字符，支持小写字母、数字、中划线和句点的组合。
    **默认取值**：不涉及。
  --engine.type
    optional    string    body    **参数解释**：引擎类型。
    **约束限制**：不涉及。
    **取值范围**：SparkJob。
    **默认取值**：不涉及。
  --lts_config
    optional    string    body    **参数解释**：LTS（云日志服务）配置。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --lts_config.enable
    optional    boolean    body    **参数解释**：是否开启LTS日志。
    **约束限制**：不涉及。
    **取值范围**：
      - true：开启。
      - false：不开启。
    **默认取值**：false。
  --lts_config.lts_group_id
    optional    string    body    **参数解释**：LTS日志组ID，可在云日志服务LTS控制台日志管理页面的日志组列表查看。
    **约束限制**：enable为true的时候需要配置。
    **取值范围**：长度为1~36个字符，支持英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --lts_config.lts_stream_id
    optional    string    body    **参数解释**：LTS日志流ID，可在云日志服务LTS控制台日志管理页面的日志组列表展开查看对应的日志流。
    **约束限制**：enable为true的时候需要配置。
    **取值范围**：长度为1~36个字符，支持英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --prometheus_config
    optional    string    body    **参数解释**：AOM接入配置。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --prometheus_config.aom_prometheus_id
    optional    string    body    **参数解释**：AOM Prometheus实例ID，可通过AOM管理控制台或查询AOM Prometheus实例列表接口获取。
    **约束限制**：不涉及。
    **取值范围**：长度为0~256个字符，支持英文字符、数字、中划线和下划线的组合。
    **默认取值**：不涉及。
  --prometheus_config.enable
    optional    boolean    body    **参数解释**：是否接入AOM。
    **约束限制**：不涉及。
    **取值范围**：
      - true：接入AOM。
      - false：不接入AOM。
    **默认取值**：false。
  --tags.[N].key
    optional    string    body    **参数解释**：资源标签的键。
    **约束限制**：不涉及。
    **取值范围**：长度1~128的多语言字母、空格、数字、下划线、点、冒号、斜杠、等号、加号、减号、@符号组合。
    **默认取值**：不涉及。
  --tags.[N].value
    optional    string    body    **参数解释**：资源标签的值。
    **约束限制**：不涉及。
    **取值范围**：长度0~255的多语言字母、空格、数字、下划线、点、冒号、斜杠、等号、加号、减号、@符号组合。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake CreateV2Endpoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake CreateV2Endpoint --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "capacity": [
      {
        "maximum_capacity": 1000,
        "minimum_capacity": 0,
        "spec_code": "xxx",
        "type": "CPU",
        "use_ondemand_resource": true
      }
    ],
    "compute_id": "string",
    "credential": {
      "agency_name": ""
    },
    "description": {},
    "display_name": {},
    "engine": {
      "image": {
        "id": "string",
        "version_id": "string"
      },
      "scheduling_config": {
        "fifo_tolerance_seconds": 300,
        "max_concurrent_jobs": 200,
        "scheduling_policy": "RANDOM"
      },
      "spark_config": {
        "{*}": "value"
      },
      "staging_config": {
        "obs": {
          "agency_name": "agency_name",
          "bucket_name": "test-bucket-name"
        }
      },
      "type": "SparkJob"
    },
    "lts_config": {
      "enable": true,
      "lts_group_id": "log-group-001",
      "lts_stream_id": "log-stream-001"
    },
    "name": {},
    "prometheus_config": {
      "aom_prometheus_id": "prometheus-001",
      "enable": false
    },
    "resource_type": {},
    "tags": [
      {
        "key": "key1",
        "value": "value1"
      }
    ]
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake CreateV2Endpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：端点ID。
    **取值范围**：长度为1~36的英文字符、数字和中划线的组合。
  id
    string    **参数解释**：端点ID。
    **取值范围**：长度为1~64个字符，支持大小写英文字母、数字、连字符。
  name
    string    **参数解释**：端点名称。
    **取值范围**：长度为1~63个字符，遵循RFC 1035规范，支持小写字母、数字、中划线，必须字母开头、字母或数字结尾。
  name
    string    **参数解释**：端点名称。
    **取值范围**：支持小写字母、数字、中划线，必须字母开头、字母或数字结尾，长度为1~63个字符。
  display_name
    string    **参数解释**：端点显示名称。
    **取值范围**：长度为1~63个字符，支持小写字母、数字、中划线、汉字。
  display_name
    string    **参数解释**：端点显示名称。
    **取值范围**：长度为1~63个字符，支持字母、数字、中划线、汉字。
  description
    string    **参数解释**：资源描述信息。
    **取值范围**：长度为0~1000个字符，支持中文字符、英文字母、数字及特殊字符。
  description
    string    **参数解释**：资源描述信息。
    **取值范围**：不允许输入感叹号、小于号、大于号、等号、与号、双引号、单引号、艾特符、井号、百分号、分号、左括号、右括号、竖线、星号、反斜杠。长度为0~512个字符。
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
  status
    string    **参数解释**：Endpoint状态。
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
  engine
    object    **参数解释**：引擎配置。
  capacity
    string    **参数解释**：计算资源容量配置。
  capacity.[N].type
    string    **参数解释**：资源类型。
    **约束限制**：不涉及。
    **取值范围**：
      - CPU：中央处理器。
      - GPU：图形处理器。
      - NPU：神经网络处理器。
    **默认取值**：不涉及。
  capacity.[N].maximum_capacity
    integer    **参数解释**：资源数量。CPU资源单位为核，GPU/NPU资源单位为个。
    **约束限制**：不涉及。
    **取值范围**：1~10000。
    **默认取值**：不涉及。
  capacity.[N].minimum_capacity
    integer    **参数解释**：最小资源数量。CPU资源单位为核，GPU/NPU资源单位为个。
    **约束限制**：不涉及。
    **取值范围**：0~10000，小于等于maximum_capacity。
    **默认取值**：不涉及。
  capacity.[N].spec_code
    string    **参数解释**：资源规格。获取方式：从规格列表查询获取。
    **约束限制**：预留资源和混合模式端点此参数必填。端点创建后此参数不支持变更。
    **取值范围**：支持英文字母、数字、小数点及连字符，长度为1~64个字符。
    **默认取值**：不涉及。
  capacity.[N].use_ondemand_resource
    boolean    **参数解释**：容量是否使用弹性资源。
    **约束限制**：端点创建后此参数不支持变更。
    **取值范围**：
      - true：使用弹性资源。
      - false：不使用弹性资源。
    **默认取值**：false。
  resource_type
    string    **参数解释**：资源使用模式。
    **取值范围**：
      - RESERVED：预留资源。
      - ONDEMAND：按需弹性。
      - HYBRID：混合模式。
  resource_type
    string    **参数解释**：资源使用模式。
    **约束限制**：不涉及。
    **取值范围**：
      - RESERVED：预留资源。
      - ONDEMAND：按需弹性。
      - HYBRID：混合模式。
    **默认取值**：不涉及。
  create_time
    string    -
  create_time
    string    **参数解释**：资源创建时间。
    **取值范围**：ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSZ，UTC时间。
  update_time
    string    -
  update_time
    string    **参数解释**：资源更新时间。
    **取值范围**：ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSZ，UTC时间。
  compute_id
    string    -
  compute_id
    string    **参数解释**：计算资源ID。
    **取值范围**：长度为1~36个英文字母、数字和中划线的组合。
  credential
    string    **参数解释**：Endpoint级别用户委托名称，用于Endpoint的存储等配置权限认证，以及作为作业运行时的默认委托。
  credential.agency_name
    string    **参数解释**：Endpoint级别用户委托名称，用于Endpoint的存储等配置权限认证，以及作为作业运行时的默认委托。
    **约束限制**：不涉及。
    **取值范围**：支持英文字母、数字及特殊字符，长度为1~64个字符。
    **默认取值**：不涉及。
  creator
    string    **参数解释**：资源所有者信息。
  creator.domain_name
    string    **参数解释**：租户名称。
    **取值范围**：支持中文字符、英文字母、数字及特殊字符，长度为1~64个字符。
  creator.domain_id
    string    **参数解释**：租户ID。
    **取值范围**：支持英文字母、数字及中划线，长度为1~64个字符。
  creator.user_name
    string    **参数解释**：用户名称。
    **取值范围**：支持英文字母、数字、下划线的组合，长度为1~64个字符。
  creator.user_id
    string    **参数解释**：用户ID。
    **取值范围**：支持英文字母、数字及中划线，长度为1~64个字符。
  tags.[N].key
    string    **参数解释**：资源标签的键。
    **约束限制**：不能以空格开头或结尾，也不能以_sys_开头。
    **取值范围**：长度1~128的多语言字母、空格、数字、下划线、点、冒号、斜杠、等号、加号、减号、@符号组合。
    **默认取值**：不涉及。
  tags.[N].value
    string    **参数解释**：资源标签的值。
    **约束限制**：不涉及。
    **取值范围**：长度0~255的多语言字母、空格、数字、下划线、点、冒号、斜杠、等号、加号、减号、@符号组合。
    **默认取值**：不涉及。
  error
    string    **参数解释**：失败时返回的文本消息内容，包含错误码、错误描述。
  error.error_code
    string    **参数解释**：失败状态时的错误编码。
    **取值范围**：支持英文字母、数字、小数点及下划线，长度为0~36个字符。
  error.error_msg
    string    **参数解释**：失败状态时的错误信息。
    **取值范围**：支持中文字符、英文字母、数字及特殊字符，长度为0~1024个字符。
  prometheus_config
    string    **参数解释**：AOM接入配置。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  prometheus_config.enable
    boolean    **参数解释**：是否接入AOM。
    **约束限制**：不涉及。
    **取值范围**：
      - true：接入AOM。
      - false：不接入AOM。
    **默认取值**：false。
  prometheus_config.aom_prometheus_id
    string    **参数解释**：AOM Prometheus实例ID，可通过AOM管理控制台或查询AOM Prometheus实例列表接口获取。
    **约束限制**：不涉及。
    **取值范围**：长度为0~256个字符，支持英文字符、数字、中划线和下划线的组合。
    **默认取值**：不涉及。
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
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "capacity": {},
  "compute_id": {},
  "create_time": {},
  "creator": {
    "domain_id": "string",
    "domain_name": "string",
    "user_id": "string",
    "user_name": "string"
  },
  "credential": {
    "agency_name": ""
  },
  "description": {},
  "display_name": {},
  "engine": {},
  "error": {
    "error_code": "string",
    "error_msg": "string"
  },
  "id": {},
  "lts_config": {
    "enable": true,
    "lts_group_id": "log-group-001",
    "lts_stream_id": "log-stream-001"
  },
  "name": {},
  "prometheus_config": {
    "aom_prometheus_id": "prometheus-001",
    "enable": false
  },
  "resource_type": {},
  "status": {},
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    }
  ],
  "update_time": {}
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.00010151",
  "error_msg": "Parameter value is invalid.",
  "solution_msg": "Please input valid parameter value."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AIDataLake.00010009",
  "error_msg": "No resources found.",
  "solution_msg": "Ensure the requested resource exists and the parameters are correct."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
