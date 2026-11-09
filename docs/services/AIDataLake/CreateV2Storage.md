# CreateV2Storage

创建存储资源。此接口为异步接口，可通过[查询存储资源操作记录列表](ListV2StorageVersions.xml)接口获取操作结果。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/storages`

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
  --capacity
    required    string    body    **参数解释**：存储资源容量配置。
  --capacity.size
    required    number    body    **参数解释**：资源存储容量大小。
  --capacity.spec_code
    required    string    body    **参数解释**：资源规格。
  --name
    required    string    body    **参数解释**：存储资源名称。
    **取值范围**：支持小写字母、数字、中划线，必须字母开头、字母或数字结尾，长度为1~63个字符。
  --capacity.avail_capacity
    optional    number    body    **参数解释**：资源存储可用容量大小。
  --capacity.type
    optional    string    body    **参数解释**：资源类型。
    **取值范围**：
      - File：文件存储。
      - Cache：缓存存储。
  --charge_mode
    optional    string    body    **参数解释**：计费模式。
    **取值范围**：
      - postPaid：按需计费。
      - prePaid：包周期计费。
    **默认取值**：postPaid。
  --charge_mode
    optional    string    body    **参数解释**：计费模式。
    **取值范围**：
      - postPaid：按需计费。
      - prePaid：包周期计费。
  --description
    optional    string    body    **参数解释**：资源描述信息。
  --description
    optional    string    body    **参数解释**：用户输入的描述。
    **约束限制**：不涉及。
    **取值范围**：不允许输入感叹号、小于号、大于号、等号、与号、双引号、单引号、艾特符、井号、百分号、分号、左括号、右括号、竖线、星号、反斜杠。长度为0~512个字符。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake CreateV2Storage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake CreateV2Storage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "capacity": {
      "avail_capacity": 1228.8,
      "size": 1228.8,
      "spec_code": "aidatalake.storage.sfsturbo.40MBps",
      "type": "File"
    },
    "charge_mode": {},
    "description": {},
    "name": "test1"
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake CreateV2Storage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：存储资源ID。
    **取值范围**：长度为1~64。
  share_id
    string    **参数解释**：sfs turbo的文件系统ID。
    **取值范围**：长度为1~64。
  name
    string    **参数解释**：存储资源名称。
    **取值范围**：支持小写字母、数字、中划线，必须字母开头、字母或数字结尾，长度为1~63个字符。
  description
    string    **参数解释**：资源描述信息。
    **取值范围**：长度为1~500。
  status
    string    **参数解释**：存储资源状态。
  status
    string    **参数解释**：Storage状态。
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
      - EXPANDING：扩容中。
      - EXPANDING_FAILED：扩容失败。
  charge_mode
    string    **参数解释**：计费模式。
    **取值范围**：
      - postPaid：按需计费。
      - prePaid：包周期计费。
  charge_mode
    string    **参数解释**：计费模式。
    **取值范围**：
      - postPaid：按需计费。
      - prePaid：包周期计费。
  capacity
    string    **参数解释**：存储资源容量配置。
  capacity.type
    string    **参数解释**：资源类型。
    **取值范围**：
      - File：文件存储。
      - Cache：缓存存储。
  capacity.size
    number    **参数解释**：资源存储容量大小。
  capacity.spec_code
    string    **参数解释**：资源规格。
  capacity.avail_capacity
    number    **参数解释**：资源存储可用容量大小。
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
  error
    string    **参数解释**：失败时返回的文本消息内容，包含错误码、错误描述。
  error.error_code
    string    **参数解释**：失败状态时的错误编码。
    **取值范围**：支持英文字母、数字、小数点及下划线，长度为0~36个字符。
  error.error_msg
    string    **参数解释**：失败状态时的错误信息。
    **取值范围**：支持中文字符、英文字母、数字及特殊字符，长度为0~1024个字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "capacity": {
    "avail_capacity": 1228.8,
    "size": 1228.8,
    "spec_code": "aidatalake.storage.sfsturbo.40MBps",
    "type": "File"
  },
  "charge_mode": {},
  "create_time": {},
  "creator": {
    "domain_id": "string",
    "domain_name": "string",
    "user_id": "string",
    "user_name": "string"
  },
  "description": "string",
  "error": {
    "error_code": "string",
    "error_msg": "string"
  },
  "id": "string",
  "name": "string",
  "share_id": "string",
  "status": {},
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
