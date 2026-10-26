# DeleteDocument

删除自定义作业。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`DELETE /v1/documents/{{document_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --document_id
    required    string    path    作业uuid
```

## 请求示例

```bash
hcloud COC DeleteDocument --cli-profile=profileName --document_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释：**
    删除作业，系统返回的作业id。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "DM20250607181512xxxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
