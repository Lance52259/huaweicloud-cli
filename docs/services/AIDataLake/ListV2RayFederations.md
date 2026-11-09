# ListV2RayFederations

查询工作空间下的Ray联邦端点列表。此接口为同步接口。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/ray-federations`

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
  --limit
    optional    integer    query    **参数解释**：指定每一页返回的最大条目数。
    **约束限制**：不涉及。
    **取值范围**：1~100。
    **默认取值**：10。
  --name
    optional    string    query    **参数解释**：联邦端点名称，模糊查询。
    **约束限制**：不涉及。
    **取值范围**：支持小写字母、数字、中划线，必须字母开头、字母或数字结尾，长度为1~63个字符。
    **默认取值**：不涉及。
  --offset
    optional    integer    query    **参数解释**：偏移量，表示从此偏移量开始查询。
    **约束限制**：不涉及。
    **取值范围**：0~1000000000。
    **默认取值**：0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ListV2RayFederations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListV2RayFederations --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ListV2RayFederations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**：Ray联邦端点总记录数。
    **取值范围**：大于等于0的整数。
  ray_federations.[N].id
    string    **参数解释**：Ray联邦端点ID。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
  ray_federations.[N].name
    string    **参数解释**：Ray联邦端点名称。
    **取值范围**：支持小写字母、数字、中划线，必须字母开头、字母或数字结尾，长度为1~63个字符。
  ray_federations.[N].display_name
    string    **参数解释**：Ray联邦端点显示名称。
    **取值范围**：长度为1~63个字符，支持字母、数字、中划线、汉字。
  ray_federations.[N].description
    string    **参数解释**：Ray联邦端点描述。
    **取值范围**：不允许输入感叹号、小于号、大于号、等号、与号、双引号、单引号。字符长度为0~1024个字符。
  ray_federations.[N].status
    string    **参数解释**：Ray联邦端点状态。
    **取值范围**：
      - RUNNING：运行中。
      - LIMITED_AVAILABLE：部分端点可用。
      - FAULT：故障。
      - WAITING：等待中。
  ray_federations.[N].error
    string    **参数解释**：失败时返回的文本消息内容，包含错误码、错误描述。
  ray_federations.[N].error.error_code
    string    **参数解释**：失败状态时的错误编码。
    **取值范围**：支持英文字母、数字、小数点及下划线，长度为0~36个字符。
  ray_federations.[N].error.error_msg
    string    **参数解释**：失败状态时的错误信息。
    **取值范围**：支持中文字符、英文字母、数字及特殊字符，长度为0~1024个字符。
  ray_federations.[N].ray_cluster_list.[N].id
    string    **参数解释**：RayCluster端点ID。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
  ray_federations.[N].ray_cluster_list.[N].name
    string    **参数解释**：RayCluster端点名称。
    **取值范围**：支持小写字母、数字、中划线，必须字母开头、字母或数字结尾，长度为1~63个字符。
  ray_federations.[N].ray_cluster_list.[N].status
    string    **参数解释**：RayCluster端点状态。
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
      - INACTIVE：未激活。
      - ON_DEMAND_FROZEN：按需冻结。
      - ABNORMAL：异常。
  ray_federations.[N].create_time
    string    -
  ray_federations.[N].create_time
    string    **参数解释**：资源创建时间。
    **取值范围**：ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSZ，UTC时间。
  ray_federations.[N].update_time
    string    -
  ray_federations.[N].update_time
    string    **参数解释**：资源更新时间。
    **取值范围**：ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSZ，UTC时间。
  ray_federations.[N].creator
    string    **参数解释**：资源所有者信息。
  ray_federations.[N].creator.domain_name
    string    **参数解释**：租户名称。
    **取值范围**：支持中文字符、英文字母、数字及特殊字符，长度为1~64个字符。
  ray_federations.[N].creator.domain_id
    string    **参数解释**：租户ID。
    **取值范围**：支持英文字母、数字及中划线，长度为1~64个字符。
  ray_federations.[N].creator.user_name
    string    **参数解释**：用户名称。
    **取值范围**：支持英文字母、数字、下划线的组合，长度为1~64个字符。
  ray_federations.[N].creator.user_id
    string    **参数解释**：用户ID。
    **取值范围**：支持英文字母、数字及中划线，长度为1~64个字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ray_federations": [
    {
      "create_time": {},
      "creator": {
        "domain_id": "string",
        "domain_name": "string",
        "user_id": "string",
        "user_name": "string"
      },
      "description": "string",
      "display_name": "string",
      "error": {
        "error_code": "string",
        "error_msg": "string"
      },
      "id": "string",
      "name": "string",
      "ray_cluster_list": [
        {
          "id": "string",
          "name": "string",
          "status": "CREATING"
        }
      ],
      "status": "RUNNING",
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
