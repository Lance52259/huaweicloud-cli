# RunActionsPipeline

运行gitcode流水线

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v6/{{domain_id}}/api/pac/pipelines/actions/run`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    **参数解释**：
    租户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，由数字和字母组成。
    **默认取值**：
    不涉及。
  --access_token
    optional    string    body    **参数解释**：
    代码源访问权限token。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --branch
    optional    string    body    **参数解释**：
    代码源分支名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --commit_id
    optional    string    body    **参数解释**：
    代码源提交记录id。
    **约束限制**：
    不涉及。
    **取值范围**：
    40位字符。
    **默认取值**：
    不涉及。
  --encoding
    optional    string    body    **参数解释**：
    文件编码方式。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --file_content
    optional    string    body    **参数解释**：
    文件详情。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --file_path
    optional    string    body    **参数解释**：
    文件存储路径。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --https_url
    optional    string    body    **参数解释**：
    触发URL。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --tag
    optional    string    body    **参数解释**：
    代码源标签。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsPipeline RunActionsPipeline --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline RunActionsPipeline --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "access_token": "value",
    "branch": "value",
    "commit_id": "value",
    "encoding": "value",
    "file_content": "value",
    "file_path": "value",
    "https_url": "value",
    "tag": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsPipeline RunActionsPipeline --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    -
  error_msg
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
