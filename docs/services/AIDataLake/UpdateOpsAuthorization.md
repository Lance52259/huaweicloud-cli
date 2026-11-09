# UpdateOpsAuthorization

开启或关闭端点的运维人员访问授权。此接口为同步接口，无配套使用接口。开启后，服务运维人员可在设定的时间范围内，通过端点配置的存储委托访问用户作业日志进行问题定位。


- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`PUT /v2/workspaces/{{workspace_id}}/endpoints/{{endpoint_id}}/ops-authorization`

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
  --enabled
    required    boolean    body    **参数解释**：是否开启运维人员访问授权。
    **约束限制**：不涉及。
    **取值范围**：
      - true：开启。
      - false：关闭。
    **默认取值**：false。
  --expire_time
    optional    integer    body    **参数解释**：授权截止时间。
    **约束限制**：enabled=true时非必填；必须大于当前时间；最大不超过当前时间+1年。
    **取值范围**：时间戳，单位秒。默认为当前时间+1天。
    **默认取值**：当前时间 + 86400 秒（1天）。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake UpdateOpsAuthorization --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake UpdateOpsAuthorization --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "enabled": true,
    "expire_time": 1723622400
  },
  "path": {
    "endpoint_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake UpdateOpsAuthorization --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enabled
    boolean    **参数解释**：是否有效授权。
    **取值范围**：
      - true：授权有效。
      - false：未授权或授权已过期。
  expire_time
    integer    **参数解释**：授权截止时间。仅在enabled=true时返回该字段；当enabled=false时，该字段不返回。
    **取值范围**：时间戳，单位秒。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enabled": true,
  "expire_time": 1723622400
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
