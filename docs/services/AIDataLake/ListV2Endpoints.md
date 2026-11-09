# ListV2Endpoints

列举工作空间下的端点列表。用户可使用该接口列举指定工作空间下的端点列表，支持输入名称、id等参数过滤，支持分页查询。此接口为同步接口。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/endpoints`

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
  --compute_id
    optional    string    query    **参数解释**：计算资源ID。可通过[查询计算资源列表]获取计算资源ID(ListV2Computes.xml)。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --engine_types
    optional    array    query    **参数解释**：端点引擎类型列表。取值包括：
      - AuraJob：AuraJob引擎。
      - SparkSql：SparkSql引擎。
      - SparkJob：SparkJob引擎。
      - FlinkJob：FlinkJob引擎。
      - AuraJobV2：AuraJobV2引擎。
      - RayCluster：RayCluster引擎。
      - RayJob：RayJob引擎。
      - RayService：RayService引擎。
    **约束限制**：不涉及。
  --limit
    optional    integer    query    **参数解释**：指定每一页返回的最大条目数。
    **约束限制**：不涉及。
    **取值范围**：1~100。
    **默认取值**：10。
  --name
    optional    string    query    **参数解释**：端点名称，精确查询。
    **约束限制**：不涉及。
    **取值范围**：长度为1~63个字符，遵循RFC 1035规范，支持小写字母、数字、中划线，必须字母开头、字母或数字结尾。
    **默认取值**：不涉及。
  --offset
    optional    integer    query    **参数解释**：偏移量，表示从此偏移量开始查询。
    **约束限制**：不涉及。
    **取值范围**：0~1000000000。
    **默认取值**：0。
  --storage_id
    optional    string    query    **参数解释**：存储资源ID，可通过[查询存储资源列表](ListV2Storages.xml)获取存储资源ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~64的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --tags
    optional    array    query    **参数解释**：标签过滤条件，支持多个标签。格式为 key#value1,value2，用英文逗号分隔多个值。
    **约束限制**：最多10个标签。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ListV2Endpoints --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListV2Endpoints --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "compute_id": "value",
    "engine_types": [
      "value1"
    ],
    "limit": 1,
    "name": "value",
    "offset": 1,
    "storage_id": "value",
    "tags": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ListV2Endpoints --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**：总记录数。
    **取值范围**：不涉及。
  endpoints.[N].id
    string    **参数解释**：端点ID。
    **取值范围**：长度为1~36的英文字符、数字和中划线的组合。
  endpoints.[N].id
    string    **参数解释**：端点ID。
    **取值范围**：长度为1~64个字符，支持大小写英文字母、数字、连字符。
  endpoints.[N].name
    string    **参数解释**：端点名称。
    **取值范围**：长度为1~63个字符，遵循RFC 1035规范，支持小写字母、数字、中划线，必须字母开头、字母或数字结尾。
  endpoints.[N].name
    string    **参数解释**：端点名称。
    **取值范围**：支持小写字母、数字、中划线，必须字母开头、字母或数字结尾，长度为1~63个字符。
  endpoints.[N].display_name
    string    **参数解释**：端点显示名称。
    **取值范围**：长度为1~63个字符，支持小写字母、数字、中划线、汉字。
  endpoints.[N].display_name
    string    **参数解释**：端点显示名称。
    **取值范围**：长度为1~63个字符，支持字母、数字、中划线、汉字。
  endpoints.[N].description
    string    **参数解释**：资源描述信息。
    **取值范围**：长度为0~1000个字符，支持中文字符、英文字母、数字及特殊字符。
  endpoints.[N].description
    string    **参数解释**：资源描述信息。
    **取值范围**：不允许输入感叹号、小于号、大于号、等号、与号、双引号、单引号、艾特符、井号、百分号、分号、左括号、右括号、竖线、星号、反斜杠。长度为0~512个字符。
  endpoints.[N].status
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
  endpoints.[N].status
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
  endpoints.[N].engine
    object    **参数解释**：引擎配置。
  endpoints.[N].capacity
    string    **参数解释**：计算资源容量配置。
  endpoints.[N].capacity.[N].type
    string    **参数解释**：资源类型。
    **约束限制**：不涉及。
    **取值范围**：
      - CPU：中央处理器。
      - GPU：图形处理器。
      - NPU：神经网络处理器。
    **默认取值**：不涉及。
  endpoints.[N].capacity.[N].maximum_capacity
    integer    **参数解释**：资源数量。CPU资源单位为核，GPU/NPU资源单位为个。
    **约束限制**：不涉及。
    **取值范围**：1~10000。
    **默认取值**：不涉及。
  endpoints.[N].capacity.[N].minimum_capacity
    integer    **参数解释**：最小资源数量。CPU资源单位为核，GPU/NPU资源单位为个。
    **约束限制**：不涉及。
    **取值范围**：0~10000，小于等于maximum_capacity。
    **默认取值**：不涉及。
  endpoints.[N].capacity.[N].spec_code
    string    **参数解释**：资源规格。获取方式：从规格列表查询获取。
    **约束限制**：预留资源和混合模式端点此参数必填。端点创建后此参数不支持变更。
    **取值范围**：支持英文字母、数字、小数点及连字符，长度为1~64个字符。
    **默认取值**：不涉及。
  endpoints.[N].capacity.[N].use_ondemand_resource
    boolean    **参数解释**：容量是否使用弹性资源。
    **约束限制**：端点创建后此参数不支持变更。
    **取值范围**：
      - true：使用弹性资源。
      - false：不使用弹性资源。
    **默认取值**：false。
  endpoints.[N].resource_type
    string    **参数解释**：资源使用模式。
    **取值范围**：
      - RESERVED：预留资源。
      - ONDEMAND：按需弹性。
      - HYBRID：混合模式。
  endpoints.[N].resource_type
    string    **参数解释**：资源使用模式。
    **约束限制**：不涉及。
    **取值范围**：
      - RESERVED：预留资源。
      - ONDEMAND：按需弹性。
      - HYBRID：混合模式。
    **默认取值**：不涉及。
  endpoints.[N].create_time
    string    -
  endpoints.[N].create_time
    string    **参数解释**：资源创建时间。
    **取值范围**：ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSZ，UTC时间。
  endpoints.[N].update_time
    string    -
  endpoints.[N].update_time
    string    **参数解释**：资源更新时间。
    **取值范围**：ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSZ，UTC时间。
  endpoints.[N].compute_id
    string    -
  endpoints.[N].compute_id
    string    **参数解释**：计算资源ID。
    **取值范围**：长度为1~36个英文字母、数字和中划线的组合。
  endpoints.[N].credential
    string    **参数解释**：Endpoint级别用户委托名称，用于Endpoint的存储等配置权限认证，以及作为作业运行时的默认委托。
  endpoints.[N].credential.agency_name
    string    **参数解释**：Endpoint级别用户委托名称，用于Endpoint的存储等配置权限认证，以及作为作业运行时的默认委托。
    **约束限制**：不涉及。
    **取值范围**：支持英文字母、数字及特殊字符，长度为1~64个字符。
    **默认取值**：不涉及。
  endpoints.[N].creator
    string    **参数解释**：资源所有者信息。
  endpoints.[N].creator.domain_name
    string    **参数解释**：租户名称。
    **取值范围**：支持中文字符、英文字母、数字及特殊字符，长度为1~64个字符。
  endpoints.[N].creator.domain_id
    string    **参数解释**：租户ID。
    **取值范围**：支持英文字母、数字及中划线，长度为1~64个字符。
  endpoints.[N].creator.user_name
    string    **参数解释**：用户名称。
    **取值范围**：支持英文字母、数字、下划线的组合，长度为1~64个字符。
  endpoints.[N].creator.user_id
    string    **参数解释**：用户ID。
    **取值范围**：支持英文字母、数字及中划线，长度为1~64个字符。
  endpoints.[N].tags.[N].key
    string    **参数解释**：资源标签的键。
    **约束限制**：不能以空格开头或结尾，也不能以_sys_开头。
    **取值范围**：长度1~128的多语言字母、空格、数字、下划线、点、冒号、斜杠、等号、加号、减号、@符号组合。
    **默认取值**：不涉及。
  endpoints.[N].tags.[N].value
    string    **参数解释**：资源标签的值。
    **约束限制**：不涉及。
    **取值范围**：长度0~255的多语言字母、空格、数字、下划线、点、冒号、斜杠、等号、加号、减号、@符号组合。
    **默认取值**：不涉及。
  endpoints.[N].error
    string    **参数解释**：失败时返回的文本消息内容，包含错误码、错误描述。
  endpoints.[N].error.error_code
    string    **参数解释**：失败状态时的错误编码。
    **取值范围**：支持英文字母、数字、小数点及下划线，长度为0~36个字符。
  endpoints.[N].error.error_msg
    string    **参数解释**：失败状态时的错误信息。
    **取值范围**：支持中文字符、英文字母、数字及特殊字符，长度为0~1024个字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "endpoints": [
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
      "name": {},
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
  ],
  "total": 0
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
