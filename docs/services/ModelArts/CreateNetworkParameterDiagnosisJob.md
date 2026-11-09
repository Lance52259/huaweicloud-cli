# CreateNetworkParameterDiagnosisJob

创建网络大脑参数面诊断作业接口用于启动网络诊断任务，支持通过作业ID或选择特定节点进行网络拓扑还原、交换机告警筛选、KPI分析，从而定位网络问题并查看相关信息。该接口适用于以下场景：用户需要诊断网络性能问题、排查网络连接异常或分析网络设备告警。使用该接口的前提条件是用户已具备诊断权限，并提供有效的作业ID或节点信息。调用该接口后，系统将生成诊断报告，帮助用户快速定位问题。若作业ID无效或节点信息错误，接口将返回相应的错误提示。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/brain/network-diagnosis-jobs/parameter-plane`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_time
    required    string    body    **参数解释**：网络诊断作业诊断结束时间。
    **约束限制**：使用UTC时间格式。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --name
    required    string    body    **参数解释**：作业名称。
    **约束限制**：不涉及。
    **取值范围**：只允许输入长度为 1 到 64 位由数字、中文、英文、下划线（_）或中划线（-）组成的字符。
    **默认取值**：不涉及。
  --offering
    required    string    body    **参数解释**：ModelArts产品形态。
    **约束限制**：不涉及。
    **取值范围**：
      - STANDARD：ModelArts Standard
      - LITE-CLUSTER：ModelArts Lite-Cluster
      - LITE-DEVSERVER：ModelArts Lite-Server（过时，由LITE-SERVER代替）
      - LITE-SERVER：ModelArts Lite-Server
    **默认取值**：不涉及。
  --start_time
    required    string    body    **参数解释**：网络诊断作业诊断开始时间。
    **约束限制**：使用UTC时间格式。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --nodes.[N]
    optional    array<string>    body    **参数解释**：作业对象，AI专属资源池/弹性集群中节点名称。
    **约束限制**：offering取值为STANDARD，LITE-CLUSTER时生效。
    **取值范围**：长度为[4,255]的英文字符、数字、下划线(_)和中划线(-)的组合。
    **默认取值**：不涉及。
  --pool_name
    optional    string    body    **参数解释**：作业对象，AI专属资源池/弹性集群名称。
    **约束限制**：offering取值为STANDARD，LITE-CLUSTER时生效。
    **取值范围**：长度为[4,255]的英文字符、数字、下划线(_)和中划线(-)的组合。
    **默认取值**：不涉及。
  --server_ids.[N]
    optional    array<string>    body    **参数解释**：服务器id。
    **约束限制**：offering取值为LITE-CLUSTER，LITE-DEVSERVER时生效。
    **取值范围**：长度为[4,255]的英文字符、数字、下划线(_)和中划线(-)的组合。
    **默认取值**：不涉及。
  --train_job_id
    optional    string    body    **参数解释**：作业对象，训练作业ID。
    **约束限制**：offering取值为STANDARD时生效。
    **取值范围**：仅允许输入合法的UUID字符串，且开头和结尾不能有空格。
    **默认取值**：不涉及。
  --workspace_id
    optional    string    body    **参数解释**：工作空间ID。
    **约束限制**：不涉及。
    **取值范围**：0或长度为32的字符串。
    **默认取值**：0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts CreateNetworkParameterDiagnosisJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateNetworkParameterDiagnosisJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_time": "2025-03-25T21:47:00Z",
    "name": "InspectionJob-1",
    "nodes": [
      {}
    ],
    "offering": "STANDARD",
    "pool_name": "pool-1",
    "server_ids": [
      {}
    ],
    "start_time": "2025-03-25T21:47:00Z",
    "train_job_id": "train-job-id",
    "workspace_id": "0"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts CreateNetworkParameterDiagnosisJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  create_time
    string    **参数解释**：作业创建时间。
    **取值范围**：不涉及。
  creator
    string    **参数解释**：作业创建者名称。
    **取值范围**：不涉及。
  estimated_time
    integer    预估时间（分钟）
  id
    string    **参数解释**：网络诊断作业ID。
    **取值范围**：不涉及。
  name
    string    **参数解释**：作业名称。
    **取值范围**：只允许输入长度为 1 到 64 位由数字、中文、英文、下划线（_）或中划线（-）组成的字符。
  result
    string    **参数解释**：网络诊断作业结果。
    **取值范围**：
      - NORMAL：正常
      - ERROR：异常
  status
    string    **参数解释**：网络诊断作业状态。
    **取值范围**：
      - CREATING：创建中
      - RUNNING：诊断中
      - FAILED：作业失败
      - SUCCEEDED：作业成功
      - TIMEOUT：作业超时
  status_message
    string    **参数解释**：作业状态信息，如运行失败的失败信息
    **取值范围**：不涉及。
  type
    string    **参数解释**：网络大脑作业诊断类型。
    **取值范围**：
      - PARAMETER_PLANES：参数面诊断
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "create_time": "2025-03-25T21:47:00Z",
  "creator": "creator-1",
  "estimated_time": 10,
  "id": "f8ab3ae2-2111-4be9-a5a9-ddf84cadfd3e",
  "name": "InspectionJob-1",
  "result": "NORMAL",
  "status": "CREATING",
  "status_message": "作业执行成功",
  "type": "PARAMETER_PLANE"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "param error",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "Incorrect token or token resolution failed",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "X-Auth-Token is invalid in the request",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "internal error",
  "request_id": "52ddc05511cba830947205b703171ee7",
  "solution_msg": "Please take a rest and obtain it again.If you need more help, provide X-Request-Id=xxx and contact O\u0026M personnel."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
