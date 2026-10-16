# UpdateChat

更新对话。

- 云服务：OptVerse（OptVerse）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/chats/{{chat_id}}`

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
  --alias
    required    string    body    **参数解释**：
    对话别名。
    **约束限制**：
    不涉及
    **取值范围**：
    取值范围为[1-20]个字符。
    **默认取值**：
    不涉及
  --enable_top
    required    boolean    body    **参数解释**：
    是否置顶对话。
    **约束限制**：
    不涉及
    **取值范围**：
    * TRUE: 置顶
    * FALSE: 取消置顶
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud OptVerse UpdateChat/v1 --cli-profile=profileName --project_id=value --chat_id=value --alias=value --enable_top=true
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
