# UpdatePremiumInstanceProgress

返回独享接入进度

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/premium-waf/host/{{host_id}}/access-progress`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id
    required    string    path    **参数解释：**
    独享模式域名Id，通过 查询独享模式域名列表(ListPremiumHost) 接口获取
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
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
  --status
    required    integer    body    **参数解释：**
    完成情况
    **约束限制：**
    不涉及
    **取值范围：**
    - 0:未完成
    - 1:完成
    - 2:跳过
    **默认取值：**
    不涉及
  --step
    required    integer    body    **参数解释：**
    接入步骤
    **约束限制：**
    不涉及
    **取值范围：**
    - 1 : 回源IP加白步骤
    - 2 : 本地验证步骤
    - 3 : 修改DNS解析步骤
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud WAF UpdatePremiumInstanceProgress --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF UpdatePremiumInstanceProgress --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "status": 1,
    "step": 1
  },
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud WAF UpdatePremiumInstanceProgress --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  step
    integer    **参数解释：**
    接入步骤
    **约束限制：**
    不涉及
    **取值范围：**
    - 1 : 回源IP加白步骤
    - 2 : 本地验证步骤
    - 3 : 修改DNS解析步骤
    **默认取值：**
    不涉及
  status
    integer    **参数解释：**
    完成情况
    **约束限制：**
    不涉及
    **取值范围：**
    - 0:未完成
    - 1:完成
    - 2:跳过
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": 0,
  "step": "1,"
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
