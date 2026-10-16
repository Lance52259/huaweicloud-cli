# CreateRaySession

创建一个交互式会话。本接口为同步接口，用于Notebook等交互式工具连接Ray集群。联邦用户认证场景下，会返回含联邦用户身份对应的凭据名称。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/ray-sessions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workspace_id
    required    string    path    **参数解释**：工作空间的ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --endpoint_name
    required    string    body    **参数解释**：端点名称。
    **约束限制**：遵循RFC 1035规范，字母开头，字母或数字结尾。
    **取值范围**：长度为1~63个字符，包含小写字母、数字、中划线的组合。
    **默认取值**：不涉及。
  --name
    required    string    body    **参数解释**：会话名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1~47的中文、字母、数字、中划线、半角句号、空格的组合。
    **默认取值**：不涉及。
  --description
    optional    string    body    **参数解释**：描述信息。
    **约束限制**：不涉及。
    **取值范围**：0~1024字符。
    **默认取值**：不涉及。
```

## 请求示例

1. 执行 `hcloud AIDataLake CreateRaySession --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake CreateRaySession --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "endpoint_name": "value",
    "name": "value"
  },
  "path": {
    "workspace_id": "value"
  }
}
```

```bash
hcloud AIDataLake CreateRaySession --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
