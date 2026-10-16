# DeleteAgency

删除独享引擎的代理

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/premium-waf/agency`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --purged
    optional    boolean    query    **参数解释：**
    purged取值为true时，会同步删除在IAM处创建的premium_waf_svc_trust委托，purged取值为false时，不会同步删除在IAM处创建的premium_waf_svc_trust委托
    **约束限制：**
    不涉及
    **取值范围：**
    - true
    - false
    **默认取值：**
    不涉及
  --role_id_list
    optional    array<string>    query    **参数解释：**
    待删除的代理id
    **约束限制：**
    不涉及
    **取值范围：**
    从 “查询独享引擎代理”接口的返回结果中，选取需要删除代理的id值
    **默认取值：**
    不涉及
```

## 请求示例

1. 执行 `hcloud WAF DeleteAgency --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF DeleteAgency --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "purged": true,
    "role_id_list": [
      "value1"
    ]
  }
}
```

```bash
hcloud WAF DeleteAgency --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    代理id
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  name
    string    **参数解释：**
    代理名称
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  version
    string    **参数解释：**
    版本
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  duration
    string    **参数解释：**
    代理存在时间段
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  domain_id
    string    **参数解释：**
    使用代理的domainid
    **约束限制：**
    不涉及
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及
  is_valid
    boolean    **参数解释：**
    代理是否合法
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
  "domain_id": "0ee78615ca08419f81f539d97c9ee353",
  "duration": "FOREVER",
  "id": "dec6f38f0cdf4592a326a4e8c7cf78f0",
  "is_valid": true,
  "name": "premium_waf_svc_trust",
  "version": "V1"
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
