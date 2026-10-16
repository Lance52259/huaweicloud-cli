# BatchDeletePolicies

批量删除防护策略

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/waf/policies/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    您可以通过调用企业项目管理服务（EPS)的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id
  --policy_ids.[N]
    optional    array<string>    body    **参数解释：**
    策略id数组，包含待批量删除的防护策略唯一标识，从查询防护策略列表接口获取。
    **约束限制：**
    不能为空
    **取值范围：**
    数组内元素为字符串类型，每个元素对应一个防护策略ID
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud WAF BatchDeletePolicies --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF BatchDeletePolicies --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "policy_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud WAF BatchDeletePolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_ids.[N]
    array<string>    **参数解释：**
    策略id数组，返回已成功批量删除的防护策略唯一标识。
    **约束限制：**
    不涉及
    **取值范围：**
    数组内元素为字符串类型，与请求体中传入的有效策略ID对应
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policy_ids": [
    "policy-123456"
  ]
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
