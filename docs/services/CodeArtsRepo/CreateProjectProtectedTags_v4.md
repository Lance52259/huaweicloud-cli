# CreateProjectProtectedTags

创建项目下的保护tag

- 云服务：CodeArtsRepo（CodeArtsRepo）
- 接口版本：v4
- 请求方式：`POST /v4/projects/{{project_id}}/protected-tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    **参数解释：**
    保护tag名称。
    **取值范围**
    字符串长度不少于1，不超过1000。
  --actions.[N].action
    optional    string    body    **参数解释：**
    事件名称。
    **取值范围：read 查询,create-delete 增删,create 创建**
    字符串长度不少于1，不超过1000。
  --actions.[N].enable
    optional    boolean    body    **参数解释：**
    是否启用。
  --actions.[N].related_role_ids.[N]
    optional    array<string>    body    **参数解释：**
    关联角色ID列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --actions.[N].user_ids.[N]
    optional    array<integer>    body    **参数解释：**
    用户ID列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    Integer
    **默认取值：**
    不涉及。
  --actions.[N].user_names.[N]
    optional    array<string>    body    **参数解释：**
    用户name列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --actions.[N].user_team_ids.[N]
    optional    array<integer>    body    **参数解释：**
    成员组ID列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --actions.[N].user_team_names.[N]
    optional    array<string>    body    **参数解释：**
    成员组name列表。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsRepo CreateProjectProtectedTags/v4 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsRepo CreateProjectProtectedTags/v4 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "actions": [
      {
        "action": "value",
        "enable": true,
        "related_role_ids": [
          {}
        ],
        "user_ids": [
          {}
        ],
        "user_names": [
          {}
        ],
        "user_team_ids": [
          {}
        ],
        "user_team_names": [
          {}
        ]
      }
    ],
    "name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud CodeArtsRepo CreateProjectProtectedTags/v4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "actions": [
    {
      "action": "create",
      "enable": true,
      "related_role_ids": [
        "6115a3ddd9044e288c558d1ae827a732",
        "8425999e92974f2980b76b08ad423aa1",
        "f2464b129b064a6a988734a73c3f366b",
        "24f72d0b611746c3a43da596ea5065f5"
      ],
      "user_ids": [
        9124
      ],
      "user_names": [],
      "user_team_ids": [
        247
      ],
      "user_team_names": []
    }
  ],
  "name": "123"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
