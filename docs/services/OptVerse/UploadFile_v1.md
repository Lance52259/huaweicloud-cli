# UploadFile

上传文件

- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/chats/file/upload`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Chat-Route-Id
    required    string    header    **参数解释**：
    对话路由ID。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-64]个字符。
    **默认取值**：
    不涉及
  --agent_type
    required    string    formData    **参数解释**：
    对话ID。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-128]个字符。
    **默认取值**：
    不涉及
  --file
    required    file    formData    **参数解释**：
    上传的文件。
    **约束限制**：
    不涉及
    **取值范围**：
    100MB 以内。
    **默认取值**：
    不涉及
  --chat_id
    optional    string    formData    **参数解释**：
    对话ID。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-128]个字符。
    **默认取值**：
    不涉及
  --domain_type
    optional    string    formData    **参数解释**：
    领域类型，仅agent_type为optverse时生效。
    **约束限制**：
    不涉及
    **取值范围**：
    * production-planning：生产计划
    * sequence-planning：生产排程
    * vrp：运输计划
    * optverse：通用数学规划
    **默认取值**：
    optverse
```

## 请求示例

1. 执行 `hcloud OptVerse UploadFile/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OptVerse UploadFile/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "formData": {
    "agent_type": "value",
    "chat_id": "value",
    "domain_type": "value",
    "file": "path/to/file"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud OptVerse UploadFile/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  chat_id
    string    参数解释：
    对话ID。
    约束限制：
    不涉及
    取值范围：
    不涉及
    默认取值：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "chat_id": "56e0f1b0-ac10-46a5-8fa7-b26831d7d488"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
