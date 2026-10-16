# CreateQuickAccessDomain

快速接入，直接去修改用户的DNS记录，使域名快速接入WAF

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{projectid}}/waf/dns-domain/{{instanceid}}/access`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instanceid
    required    string    path    **参数解释：**
    域名id。
    **约束限制：**
    不涉及
    **取值范围：**
    只能由英文字母、数字组成，且长度为32个字符。
    **默认取值：**
    不涉及
  --projectid
    required    string    path    **参数解释：**
    项目ID，对应控制台用户名->我的凭证->项目列表->项目ID。
    **约束限制：**
    不涉及
    **取值范围：**
    只能由英文字母、数字组成，且长度为32个字符。
    **默认取值：**
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释：**
    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目ID。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：代表default企业项目
     - all_granted_eps：代表所有企业项目
     - 其它企业项目ID：长度为36个字符
    
    **默认取值：**
    0
```

## 请求示例

```bash
hcloud WAF CreateQuickAccessDomain --cli-profile=profileName --instanceid=value --projectid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释：**
    异步任务的状态，如RUNNING（运行中）、SUCCESS（成功）、FAILED（失败）
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  message
    string    **参数解释：**
    异步任务的描述，说明当前任务的进展或结果
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  job_id
    string    **参数解释：**
    异步任务的ID，用于查询任务进度或结果的唯一标识
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "ee335384e4b24c1daf698756c274132e",
  "message": "防护事件数据转储中",
  "status": "RUNNING"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
