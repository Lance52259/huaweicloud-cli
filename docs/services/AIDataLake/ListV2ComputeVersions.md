# ListV2ComputeVersions

查询计算资源操作记录列表。此接口为同步接口。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/computes/versions`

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
  --limit
    optional    integer    query    **参数解释**：指定每一页返回的最大条目数。
    **约束限制**：不涉及。
    **取值范围**：1~100。
    **默认取值**：10。
  --offset
    optional    integer    query    **参数解释**：偏移量，表示从此偏移量开始查询。
    **约束限制**：不涉及。
    **取值范围**：0~1000000000。
    **默认取值**：0。
  --operation_result
    optional    string    query    **参数解释**：操作结果，不传则查询所有状态的操作记录。
    **约束限制**：不涉及。
    **取值范围**：
      - SUCCESS：操作成功。
      - EXECUTING：执行中。
      - FAILED：操作失败。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ListV2ComputeVersions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListV2ComputeVersions --skeleton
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
    "limit": 1,
    "offset": 1,
    "operation_result": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ListV2ComputeVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**：总记录数。
    **取值范围**：0~10000。
  compute_versions.[N].id
    string    **参数解释**：计算资源记录ID。
    **取值范围**：长度为1~36的英文字符、数字和中划线的组合。
  compute_versions.[N].compute_id
    string    **参数解释**：计算资源ID。
    **取值范围**：长度为1~36的英文字母、数字和中划线的组合。
  compute_versions.[N].name
    string    **参数解释**：计算资源名称。
    **取值范围**：支持小写字母、数字、中划线，必须字母开头、字母或数字结尾，长度为1~63个字符。
  compute_versions.[N].capacity
    object    **参数解释**：计算资源容量配置。
  compute_versions.[N].capacity.type
    string    **参数解释**：资源类型。
    **约束限制**：不涉及。
    **取值范围**：
      - CPU：中央处理器。
      - GPU：图形处理器。
      - NPU：神经网络处理器。
    **默认取值**：不涉及。
  compute_versions.[N].capacity.capacity
    integer    **参数解释**：资源数量。CPU资源单位为核，GPU/NPU资源单位为个。
    **约束限制**：不涉及。
    **取值范围**：0~48000。
    **默认取值**：不涉及。
  compute_versions.[N].capacity.target_capacity
    integer    **参数解释**：目标资源数量。CPU资源单位为核，GPU/NPU资源单位为个。
    **约束限制**：不涉及。
    **取值范围**：0~48000。
    **默认取值**：不涉及。
  compute_versions.[N].capacity.spec_code
    string    **参数解释**：资源规格。
    **约束限制**：不涉及。
    **取值范围**：由英文字母、数字、小数点和中划线组成，长度为1~64个字符。
    **默认取值**：不涉及。
  compute_versions.[N].create_time
    string    -
  compute_versions.[N].create_time
    string    **参数解释**：资源创建时间。
    **取值范围**：ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSZ，UTC时间。
  compute_versions.[N].update_time
    string    -
  compute_versions.[N].update_time
    string    **参数解释**：资源更新时间。
    **取值范围**：ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSZ，UTC时间。
  compute_versions.[N].creator
    string    **参数解释**：资源所有者信息。
  compute_versions.[N].creator.domain_name
    string    **参数解释**：租户名称。
    **取值范围**：支持中文字符、英文字母、数字及特殊字符，长度为1~64个字符。
  compute_versions.[N].creator.domain_id
    string    **参数解释**：租户ID。
    **取值范围**：支持英文字母、数字及中划线，长度为1~64个字符。
  compute_versions.[N].creator.user_name
    string    **参数解释**：用户名称。
    **取值范围**：支持英文字母、数字、下划线的组合，长度为1~64个字符。
  compute_versions.[N].creator.user_id
    string    **参数解释**：用户ID。
    **取值范围**：支持英文字母、数字及中划线，长度为1~64个字符。
  compute_versions.[N].error
    string    **参数解释**：失败时返回的文本消息内容，包含错误码、错误描述。
  compute_versions.[N].error.error_code
    string    **参数解释**：失败状态时的错误编码。
    **取值范围**：支持英文字母、数字、小数点及下划线，长度为0~36个字符。
  compute_versions.[N].error.error_msg
    string    **参数解释**：失败状态时的错误信息。
    **取值范围**：支持中文字符、英文字母、数字及特殊字符，长度为0~1024个字符。
  compute_versions.[N].operation
    string    **参数解释**：计算资源操作记录，包含操作类型、操作结果。
  compute_versions.[N].operation.operation_type
    string    **参数解释**：操作类型。
    **取值范围**：
      - CREATE：创建。
      - SCALEIN：缩容。
      - SCALEOUT：扩容。
      - DELETE：删除。
  compute_versions.[N].operation.operation_result
    string    **参数解释**：操作结果。
    **取值范围**：
      - EXECUTING：执行中。
      - SUCCESS：操作成功。
      - FAILED：操作失败。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "compute_versions": [
    {
      "capacity": {
        "capacity": 1000,
        "spec_code": "aidatalake.cpu.x86.general.1c4g",
        "target_capacity": 500,
        "type": "CPU"
      },
      "compute_id": "61eb192a-74de-416b-88d0-66eab567fec7",
      "create_time": "2025-01-10T03:37:12.000+00:00",
      "creator": {
        "domain_id": "test610f3a0a4c2c80c50bea7ddf18c1",
        "domain_name": "test_domain",
        "user_id": "test523342614e3e984e8b854a401ac4",
        "user_name": "test39176"
      },
      "error": {
        "error_code": "00011030",
        "error_msg": "task execute failed."
      },
      "id": "46d2d3aa-b28d-43da-b5b8-d7c1e9f46b9b",
      "name": "compute-id-test",
      "operation": {
        "operation_result": "FAILED",
        "operation_type": "SCALEIN"
      },
      "update_time": "2025-01-10T03:37:12.000+00:00"
    }
  ],
  "total": 1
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
