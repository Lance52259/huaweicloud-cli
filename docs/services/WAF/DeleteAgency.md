# DeleteAgency

删除独享引擎的代理

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/premium-waf/agency`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud WAF DeleteAgency --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF DeleteAgency --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WAF DeleteAgency --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
