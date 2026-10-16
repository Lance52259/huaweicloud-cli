# BatchDeleteCompositeHosts

批量删除租户域名

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/composite-waf/hosts/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --host_ids.[N]
    optional    array<string>    body    **参数解释：**
    域名id数组，包含待批量删除的租户域名唯一标识，从查询租户域名列表接口获取。
    **约束限制：**
    不涉及
    **取值范围：**
    数组内元素为字符串类型，每个元素对应一个域名ID
    **默认取值：**
    不涉及
  --keep_policy_enable
    optional    boolean    body    **参数解释：**
    保留域名的防护策略，标识删除域名后是否保留其关联的防护策略（true表示保留，false表示不保留）。
    **约束限制：**
    不涉及
    **取值范围：**
    仅支持true、false两个布尔值
    **默认取值：**
    false
```

## 请求示例

1. 执行 `hcloud WAF BatchDeleteCompositeHosts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF BatchDeleteCompositeHosts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "host_ids": [
      {}
    ],
    "keep_policy_enable": true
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
hcloud WAF BatchDeleteCompositeHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  host_ids.[N]
    array<string>    **参数解释：**
    域名id数组，返回已成功批量删除的租户域名唯一标识。
    **约束限制：**
    不涉及
    **取值范围：**
    数组内元素为字符串类型，与请求体中传入的有效域名ID对应
    **默认取值：**
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "host_ids": [
    "210e84cea71c4eff96c31c334947d451"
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
