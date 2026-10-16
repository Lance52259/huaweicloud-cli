# CreatePipelineGroup

新建流水线分组

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v5/{{project_id}}/api/pipeline-group/create`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    **参数解释**：
    流水线分组名。
    **约束限制**：
    不涉及。
    **取值范围**：
    1到128位字符，不能全为空白字符。
    **默认取值**：
    不涉及。
  --project_id
    required    string    body    **参数解释**：
    CodeArts项目ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，由数字和字母组成。
    **默认取值**：
    不涉及。
  --parent_id
    optional    string    body    **参数解释**：
    父分组ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，由数字和字母组成。不指定父分组时为空字符串。
    **默认取值**：
    空字符串。
```

## 请求示例

```bash
hcloud CodeArtsPipeline CreatePipelineGroup --cli-profile=profileName --project_id=value --name=value --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "children": null,
  "create_time": null,
  "creator": "847a5317086c41798469d0868535943a",
  "domain_id": "ce8df55870164338a72d7e828a966a2a",
  "id": "58d55f8a646443a984e7399632b3963e",
  "name": "G1",
  "ordinal": 0,
  "parent_id": "",
  "path_id": "58d55f8a646443a984e7399632b3963e",
  "project_id": "d80a8a6530324b7bac972cbb8a9f28ec",
  "update_time": null,
  "updater": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
