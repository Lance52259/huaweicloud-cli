# PublishChat

发布助手。
发布前会校验当前助手最后一个阶段的文档是否已确认，确认后才可发布。


- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/chats/{{chat_id}}/publish`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud OptVerse PublishChat/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud OptVerse PublishChat/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "string",
    "name": "string",
    "type": "optverse"
  },
  "path": {
    "chat_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud OptVerse PublishChat/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
