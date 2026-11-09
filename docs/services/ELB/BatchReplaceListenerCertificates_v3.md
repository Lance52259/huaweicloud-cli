# BatchReplaceListenerCertificates

批量替换监听器证书，包括CA证书、服务器证书和SNI证书。注意：同一证书在监听器同时作为服务器证书和SNI证书，则替换时会被同时替换。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/listeners/batch-replace-certificates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --listener_ids.[N]
    required    array<string>    body    **参数解释**：待替换的证书监听器id列表。
    **约束限制**：最多替换10个监听器的证书。
    **取值范围**：不涉及
    **默认取值**：不涉及
  --source_certificate_id
    required    string    body    **参数解释**：被替换的源证书id。
    **约束限制**：不涉及
    **取值范围**：不涉及
    **默认取值**：不涉及
  --target_certificate_id
    required    string    body    **参数解释**：将替换的目的证书id。
    **约束限制**：不涉及
    **取值范围**：不涉及
    **默认取值**：不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ELB BatchReplaceListenerCertificates/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB BatchReplaceListenerCertificates/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "listener_ids": [
      {}
    ],
    "source_certificate_id": "string",
    "target_certificate_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ELB BatchReplaceListenerCertificates/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    **参数解释**：批量替换监听器证书任务id。
  listener_ids.[N]
    array<string>    **参数解释**：待替换的监听器id列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "6b76f5cb-cab8-48e2-919a-0ff55d230051",
  "listener_ids": [
    "5b2513ca-3290-46ad-b723-e47afb83b4d2",
    "c2d6bfd6-4eae-4995-8e5d-711fa592744c"
  ],
  "request_id": "8812a7b1-4201-45e9-8346-f12bf9a78f04"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
