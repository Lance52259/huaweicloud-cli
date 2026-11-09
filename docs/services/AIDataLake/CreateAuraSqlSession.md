# CreateAuraSqlSession

创建SQL Session。
用户通过此接口在指定端点创建SQL Session，通过输入端点id、LakeFormation配置，返回Session信息。
此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/aura-sessions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --catalog_context.catalog_name
    required    string    body    **参数解释**：LakeFormation的catalogName。
    **约束限制**：不涉及。
    **取值范围**：长度为1~255个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --endpoint_name
    required    string    body    **参数解释**：Endpoint名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --agency_name
    optional    string    body    **参数解释**：委托名称。
    **约束限制**：具体请参见[[配置Aura委托](https://support.huaweicloud.com/usermanual-aidatalake/aidatalake_01_0078.html#section4)](tag:HEC)[[配置Aura委托](https://support.huaweicloud.com/intl/zh-cn/usermanual-aidatalake/aidatalake_01_0078.html#section4)](tag:hws_hk)。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --cpu
    optional    integer    body    **参数解释**：会话维度指定的 CN（计算节点）CPU 资源规格，单位：毫核（millicores）。
    **约束限制**：可选；不传时回退到全局配置 getCnCpuLimit；
    INNER_SESSION/维护语句场景不消费该字段，资源规格继承父会话 CN；
    上限 48000 毫核（48 核），超上限返回 400 INVALID_PARAMETER。
    **取值范围**：(0, 48000] 毫核。
    **默认取值**：不传时取全局配置兜底值（如 4000 毫核）。
  --max_retry_times
    optional    integer    body    **参数解释**：资源不足时重试次数。
    **约束限制**：不涉及。
    **取值范围**：1~2147483647。
    **默认取值**：不涉及。
  --memory
    optional    integer    body    **参数解释**：会话维度指定的 CN（计算节点）Memory 资源规格，单位：MB。
    **约束限制**：可选；不传时回退到全局配置 getCnMemoryLimit；
    INNER_SESSION/维护语句场景不消费该字段，资源规格继承父会话 CN；
    上限 393216 MB（384 GB），超上限返回 400 INVALID_PARAMETER。
    **取值范围**：(0, 393216] MB。
    **默认取值**：不传时取全局配置兜底值（如 16384 MB）。
  --priority
    optional    integer    body    **参数解释**：优先级（1~9，9为最高优先级）。
    **约束限制**：不涉及。
    **取值范围**：1~9。
    **默认取值**：5。
  --wait_timeout
    optional    integer    body    **参数解释**：创建session排队等待时间，单位：秒。
    **约束限制**：不涉及。
    **取值范围**：300~86400。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake CreateAuraSqlSession --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake CreateAuraSqlSession --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency_name": "ai_datalake_admin_trust",
    "catalog_context": {
      "catalog_name": "string"
    },
    "cpu": 8000,
    "endpoint_name": "endpoint1",
    "max_retry_times": 0,
    "memory": 32768,
    "priority": 0,
    "wait_timeout": 0
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake CreateAuraSqlSession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  session_id
    string    **参数解释**：Session的ID。
    **取值范围**：长度为1~32个字符，支持大小写英文字母、数字、连字符。
  status
    string    **参数解释**：session的状态。
    **取值范围**：
      - RUNNING：运行中。
      - CLOSED：已关闭。
      - WAITING：等待中。
      - CREATING：创建中。
      - FAIL：失败。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "session_id": "ac8111bf-3601-4905-8ddd-b41d3e636a4e",
  "status": "RUNNING"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.00092031",
  "error_msg": "Invalid parameter name",
  "solution_msg": "Please enter parameters in the correct format."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.00090030",
  "error_msg": "Unauthorized requests.",
  "solution_msg": "Check permissions and retry after authorization."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AIDataLake.00090009",
  "error_msg": "The resource not exists.",
  "solution_msg": "Please try to use correct info."
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
