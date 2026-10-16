# PublishChat

发布助手。
发布前会校验当前助手最后一个阶段的文档是否已确认，确认后才可发布。


- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/chats/{{chat_id}}/publish`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --chat_id
    required    string    path    **参数解释**：
    对话ID。
    **约束限制**：
    不涉及
    **取值范围**：
    仅支持字母、数字、中划线和下划线，长度为[1-128]个字符。
    **默认取值**：
    不涉及
  --name
    required    string    body    **参数解释**：
    发布资产名称。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围为[1-128]个字符。
    **默认取值**：
    不涉及
  --type
    required    string    body    **参数解释**：
    助手类型。
    **约束限制**：
    不涉及
    **取值范围**：
    * optverse：天筹工具链
    * predict：预测工具链
    * vrp：路径规划工具链
    * demand：需求助手
    **默认取值**：
    不涉及
  --description
    optional    string    body    **参数解释**：
    发布资产描述。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围为[0-1024]个字符。
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud OptVerse PublishChat/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OptVerse PublishChat/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "type": "value"
  },
  "path": {
    "chat_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud OptVerse PublishChat/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释**：
    发布ID。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "e476996d-6028-480f-bdb3-b6d4245e4155"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
