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
  --description
    optional    string    body    **参数解释**：资源描述信息。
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
      "avail_capacity": 1,
      "size": 1,
      "spec_code": "value",
      "type": "value"
    },
    "charge_mode": "value",
    "description": "value",
    "name": "value"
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
  capacity
    string    **参数解释**：存储资源容量配置。
  capacity.avail_capacity
    number    **参数解释**：资源存储可用容量大小。
  capacity.size
    number    **参数解释**：资源存储容量大小。
  capacity.spec_code
    string    **参数解释**：资源规格。
  capacity.type
    string    **参数解释**：资源类型。
    **取值范围**：
      - File：文件存储。
      - Cache：缓存存储。
  charge_mode
    string    **参数解释**：计费模式。
    **取值范围**：
      - postPaid：按需计费。
      - prePaid：包周期计费。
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
  description
    string    **参数解释**：资源描述信息。
    **取值范围**：长度为1~500。
  error
    string    **参数解释**：失败时返回的文本消息内容，包含错误码、错误描述。
  error.error_code
    string    **参数解释**：失败状态时的错误编码。
    **取值范围**：支持英文字母、数字、小数点及下划线，长度为0~36个字符。
  error.error_msg
    string    **参数解释**：失败状态时的错误信息。
    **取值范围**：支持中文字符、英文字母、数字及特殊字符，长度为0~1024个字符。
  id
    string    **参数解释**：存储资源ID。
    **取值范围**：长度为1~64。
  name
    string    **参数解释**：存储资源名称。
    **取值范围**：支持小写字母、数字、中划线，必须字母开头、字母或数字结尾，长度为1~63个字符。
  share_id
    string    **参数解释**：sfs turbo的文件系统ID。
    **取值范围**：长度为1~64。
  status
    string    **参数解释**：存储资源状态。
  update_time
    string    -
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
  "charge_mode": "postPaid",
  "create_time": "2025-01-10T03:37:12.000+00:00",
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
  "status": "RUNNING",
  "update_time": "2025-01-10T03:37:12.000+00:00"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
