# ShowLogDiagnosisJobResult

查询日志诊断作业诊断结果接口用于获取指定日志诊断作业的详细诊断结果，包括问题原因、建议解决方案等信息。该接口适用于以下场景：用户需要了解日志诊断作业的分析结果、优化训练作业性能或解决问题。使用该接口的前提条件是用户已创建日志诊断作业且具有管理员权限，同时需提供正确的作业ID。调用该接口后，用户将获得日志诊断作业的详细诊断结果，便于进一步分析或处理。若作业ID不存在或用户无权限访问，接口将返回相应的错误信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/brain/log-diagnosis-jobs/{{job_id}}/result`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    **参数解释**：作业ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32的英文字符、数字的组合。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud ModelArts ShowLogDiagnosisJobResult --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  content
    string    **参数解释**：诊断结果。
    **取值范围**：[0,20000]。
  id
    string    **参数解释**：作业ID。
    **取值范围**：长度为[1,36]的英文字符、数字和中划线(-)的组合。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "content": "{\n    Version: 6.0.RC3\n    Build_Time: '2024-10-25'\n    job_id: XXXX\n    Root_Cluster:\n      analyze_success: true\n      fault_description:\n        code: 102\n        string: 所有有效节点的Plog都没有错误日志信息, 且所有节点Plog都没有心跳信息。无法定位根因节点。同时请确认是否为正常的作业？\n      root_cause_device:\n        - Unknown Device\n      device_link: []\n      remote_link: ''\n      first_error_device: null\n      last_error_device: null\n      note: 未诊断出根因节点，故障事件分析将尝试检测全部设备\n    Knowledge_Graph:\n      analyze_success: true\n      version_info: {}\n      note: ''\n      fault:\n        - code: NORMAL_OR_UNSUPPORTED\n          component: ''\n          module: ''\n          cause_zh: 故障事件分析模块无结果\n          description_zh: 故障事件分析模块无结果，可能为正常训练作业，无故障发生。如果训练作业异常中断，存在问题无法解决，请联系华为工程师处理。\n          suggestion_zh: 1. 若存在问题无法解决，请联系华为工程师定位排查\n          class: ''\n          fault_source:\n            - worker-0 device-Unknown\n          fault_chains: []\n}\n",
  "id": "f8ab3ae2-2111-4be9-a5a9-ddf84cadfd3e"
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "ModelArts.60600000",
  "error_msg": "resource not found",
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
