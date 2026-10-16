# BatchDeleteResourceTag

批量删除资源标签

- 云服务：DBSS（DBSS）
- 接口版本：v1
- 请求方式：`DELETE /v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --resource_id
    required    string    path    **参数解释**：
     资源ID。可在查询实例列表接口的resource_id字段获取。
    **约束限制**：
    不涉及
    **取值范围**：
    以查询实例列表接口获取值为准，字符长度32-64。
    **默认取值**：
    不涉及
  --resource_type
    required    string    path    **参数解释**：
     资源类型。
    **约束限制**：
    不涉及
    **取值范围**：
     - auditInstance：审计 
    **默认取值**：
    不涉及
  --sys_tags.[N].key
    optional    string    body    键。最大长度128个字符。
  --sys_tags.[N].value
    optional    string    body    值。每个值最大长度255个字符。
  --tags.[N].key
    optional    string    body    键。最大长度128个字符。
  --tags.[N].value
    optional    string    body    值。每个值最大长度255个字符。
```

## 请求示例

1. 执行 `hcloud DBSS BatchDeleteResourceTag --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DBSS BatchDeleteResourceTag --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "sys_tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud DBSS BatchDeleteResourceTag --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 204）字段：

```text
  
    string    无返回内容
```

## 输出示例

### 成功响应示例（HTTP 204）

```json
"string"
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
