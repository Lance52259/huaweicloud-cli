# CreateV2TenantImageSnapshot

为指定镜像版本创建快照。此接口为异步接口，一个镜像版本最多创建一个快照，创建后状态为Creating，可通过[查询镜像快照列表](ListV2TenantImageSnapshots.xml)获得镜像快照创建结果。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/images/{{image_id}}/versions/{{version_id}}/image-snapshots`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --image_id
    required    string    path    **参数解释**：镜像ID。可通过[查询自定义镜像列表]获取镜像ID(ListV2TenantImages.xml)。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --version_id
    required    string    path    **参数解释**：镜像版本ID。可通过[查询自定义镜像版本列表](ListV2TenantImageVersions.xml)获取镜像版本ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --name
    required    string    body    **参数解释**：快照名称（用户指定，用于标识快照用途）。
    **约束限制**：不涉及。
    **取值范围**：以小写字母开头，小写字母、数字、中划线（-）组成，小写字母或数字结尾的1到190字符的字符串。
    **默认取值**：不涉及。
  --image_snapshot_size
    optional    integer    body    **参数解释**：快照大小，单位GiB。
    **约束限制**：不涉及。
    **取值范围**：20~400。
    **默认取值**：不传则基于镜像大小的3倍自动估算。
  --reserved_days
    optional    integer    body    **参数解释**：镜像快照保留天数。超过保留天数自动失效，0表示永久保留。
    **约束限制**：不涉及。
    **取值范围**：0~65536天。
    **默认取值**：0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake CreateV2TenantImageSnapshot --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake CreateV2TenantImageSnapshot --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "image_snapshot_size": 0,
    "name": "string",
    "reserved_days": 0
  },
  "path": {
    "image_id": "value",
    "version_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake CreateV2TenantImageSnapshot --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：镜像快照记录ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  image_id
    string    **参数解释**：镜像ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  image_version_id
    string    **参数解释**：镜像版本ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  name
    string    **参数解释**：镜像快照名称（用户指定）。
    **约束限制**：不涉及。
    **取值范围**：以小写字母开头，小写字母、数字、中划线（-）组成，小写字母或数字结尾的1到190字符的字符串。
    **默认取值**：不涉及。
  image_address
    string    **参数解释**：镜像完整地址（含registry/namespace/name:version）。
    **约束限制**：不涉及。
    **取值范围**：支持英文字母、数字、小数点、冒号、斜杠及连字符，长度为0~1024个字符。
    **默认取值**：不涉及。
  image_name
    string    **参数解释**：镜像名称。
    **约束限制**：不涉及。
    **取值范围**：支持英文字母、数字、小数点、斜杠、冒号、下划线和连字符，长度为0~128个字符。
    **默认取值**：不涉及。
  image_version
    string    **参数解释**：镜像版本。
    **约束限制**：不涉及。
    **取值范围**：支持英文字母、数字、小数点、冒号、下划线和连字符，长度为0~1024个字符。
    **默认取值**：不涉及。
  status
    string    **参数解释**：镜像快照状态。
    **约束限制**：不涉及。
    **取值范围**：
      - Creating：创建中。
      - Available：可用。
      - Unavailable：不可用。
    **默认取值**：不涉及。
  image_snapshot_size
    integer    **参数解释**：快照大小，单位GiB。
    **约束限制**：不涉及。
    **取值范围**：20~400。
    **默认取值**：不涉及。
  creation_mode
    string    **参数解释**：创建方式。
    **约束限制**：不涉及。
    **取值范围**：
      - Created：直接创建。
      - Associated：关联CCI已有快照。
    **默认取值**：不涉及。
  reserved_days
    integer    **参数解释**：镜像快照保留天数。超过保留天数自动失效，0表示永久保留。
    **约束限制**：不涉及。
    **取值范围**：0~65536。
    **默认取值**：不涉及。
  expire_time
    string    **参数解释**：镜像快照超期时间，null表示永久有效。使用UTC时间，ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSXXX，例如：2025-01-10T03:37:12.000+00:00。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  expire_time
    string    **参数解释**：超期时间，null表示永久有效。使用UTC时间，ISO 8601格式，例如：2025-01-10T03:37:12.000+00:00。
    **取值范围**：不涉及。
  failed_message
    string    **参数解释**：镜像快照失效的提示信息。
    **约束限制**：不涉及。
    **取值范围**：支持中文字符、英文字母、数字及常用符号，长度为0~65535个字符。
    **默认取值**：不涉及。
  create_time
    string    **参数解释**：创建时间，使用UTC时间，ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSXXX，例如：2025-01-10T03:37:12.000+00:00。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  create_time
    string    **参数解释**：资源创建时间。
    **取值范围**：ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSZ，UTC时间。
  update_time
    string    **参数解释**：更新时间，使用UTC时间，ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSXXX，例如：2025-01-10T03:37:12.000+00:00。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  update_time
    string    **参数解释**：资源更新时间。
    **取值范围**：ISO 8601格式，yyyy-MM-dd'T'HH:mm:ss.SSSZ，UTC时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": {},
  "creation_mode": "Created",
  "expire_time": {},
  "failed_message": "string",
  "id": "string",
  "image_address": "string",
  "image_id": "string",
  "image_name": "string",
  "image_snapshot_size": 0,
  "image_version": "string",
  "image_version_id": "string",
  "name": "string",
  "reserved_days": 0,
  "status": "Available",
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
