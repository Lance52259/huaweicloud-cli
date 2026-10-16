# ListNetworkDiagnosisJobProxyResponseDelimit

查询网络诊断作业超时代答列表接口用于获取指定网络诊断作业中超时的告警信息，适用于用户需要监控网络诊断任务执行状态、及时发现和处理超时问题的场景。使用该接口的前提条件是用户具备查询权限，并提供有效的项目ID和诊断作业ID。调用该接口后，系统将返回与诊断作业相关的超时告警信息，包括告警级别、时间、描述等内容，帮助用户快速定位和处理问题。若用户无权限、作业ID无效或网络资源不可用，接口将返回相应的错误提示。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/brain/network-diagnosis-jobs/{{job_id}}/proxy-response-delimit`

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
  --limit
    optional    integer    query    **参数解释**：指定每一页返回的最大条目数。
    **约束限制**：不涉及。
    **取值范围**：[1,100]。
    **默认取值**：10。
  --offset
    optional    integer    query    **参数解释**：偏移量，表示从此偏移量开始查询。
    **约束限制**：不涉及。
    **取值范围**：[0,1000000000]。
    **默认取值**：0。
```

## 请求示例

```bash
hcloud ModelArts ListNetworkDiagnosisJobProxyResponseDelimit --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].node_list.[N].node_id
    string    **参数解释**：超时代答节点id。
    **取值范围**：不涉及。
  items.[N].node_list.[N].node_index
    integer    **参数解释**：超时代答节点所在超节点序号。
    **取值范围**：不涉及。
  items.[N].node_list.[N].rate
    string    **参数解释**：根因概率。
    **取值范围**：不涉及。
  items.[N].plane_list.[N].plane_id
    string    **参数解释**：超平面。
    **取值范围**：不涉及。
  items.[N].plane_list.[N].rate
    string    **参数解释**：根因概率。
    **取值范围**：不涉及。
  items.[N].rate
    string    **参数解释**：根因概率。
    **取值范围**：不涉及。
  items.[N].xpod_id
    string    **参数解释**：超节点id。
    **取值范围**：不涉及。
  summarize
    string    **参数解释**：超时代答诊断总结。
    **取值范围**：不涉及。
  total
    integer    **参数解释**：超时代答总数。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "node_list": [
        {
          "node_id": "c2bfa639-359e-4a0a-bf4b-fee9f1e46f0c",
          "node_index": 1,
          "rate": "72.10%"
        }
      ],
      "plane_list": [
        {
          "plane_id": "c2bfa639-359e-4a0a-bf4b-fee9f1e46f0c",
          "rate": "72.10%"
        }
      ],
      "rate": "72.10%",
      "xpod_id": "c2bfa639-359e-4a0a-bf4b-fee9f1e46f0c"
    }
  ],
  "summarize": "节点**上有丢包，请检查 1.该节点 L1 1520在平面上行口是否有故障  2. 该节点内是否有故障",
  "total": 0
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
