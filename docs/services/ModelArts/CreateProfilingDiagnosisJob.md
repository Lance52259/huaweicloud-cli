# CreateProfilingDiagnosisJob

创建profiling诊断作业用于通过分析profiling性能数据文件*_ascend_pt或*_ascend_ms目录，提升性能问题定位效率。该接口适用于以下场景：用户需要快速分析profiling性能文件以定位慢卡慢节点等性能问题。使用该接口的前提条件是用户将profiling性能数据文件按指定格式组织，同时组织路径可访问。调用该接口后，系统将创建一个profiling诊断作业，开始分析profiling性能数据。若路径不存在、权限不足或诊断作业创建失败，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/brain/profiling-diagnosis-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    **参数解释**：profiling诊断作业名称。
    **约束限制**：不涉及。
    **取值范围**：只允许输入长度为 1 到 64 位由数字、中文、英文、下划线（_）或中划线（-）组成的字符。
    **默认取值**：不涉及。
  --obs_path
    required    string    body    **参数解释**：profiling诊断输入profiling性能数据obs路径。
    **约束限制**：不涉及。
    **取值范围**：[0,2048]。
    **默认取值**：不涉及。
  --description
    optional    string    body    **参数解释**：添加的对作业的描述。
    **约束限制**：不涉及。
    **取值范围**：字符串,长度为0到256之间。
    **默认取值**：
  --workspace_id
    optional    string    body    **参数解释**：工作空间ID。
    **约束限制**：不涉及。
    **取值范围**：0或长度为32的字符串。
    **默认取值**：0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts CreateProfilingDiagnosisJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateProfilingDiagnosisJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "description of job",
    "name": "profiling-diagnosis-job1",
    "obs_path": "obs://bucket/path/",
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
hcloud ModelArts CreateProfilingDiagnosisJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  create_time
    string    **参数解释**：作业创建时间。
    **取值范围**：不涉及。
  creator
    string    **参数解释**：创建者。
    **取值范围**：[0,50]。
  description
    string    **参数解释**：添加的对作业的描述。
    **约束限制**：不涉及。
    **取值范围**：字符串,长度为0到256之间。
    **默认取值**：
  id
    string    **参数解释**：作业ID。
    **取值范围**：长度为[1,36]的英文字符、数字和中划线(-)的组合。
  job_status
    string    **参数解释**：作业状态。
    **取值范围**：
      - CREATING：创建中
      - CREATE_FAILED: 创建失败
      - PENDING：排队中
      - RUNNING：运行中
      - FAILED：作业失败
      - SUCCEEDED：作业成功
      - TIMEOUT：作业超时
      - TERMINATING：终止中
      - TERMINATED：作业终止
  update_time
    string    **参数解释**：作业更新时间。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "create_time": "2025-03-25T21:47:00Z",
  "creator": "creator-1",
  "description": "description of job",
  "id": "f8ab3ae2-2111-4be9-a5a9-ddf84cadfd3e",
  "job_status": "CREATING",
  "update_time": "2025-03-25T21:47:00Z"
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
