# ShowPipelineGroupTree

查询流水线分组树

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v5/{{project_id}}/api/pipeline-group/tree`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CodeArtsPipeline ShowPipelineGroupTree --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "children": null,
    "create_time": 1698487536000,
    "creator": "847a5317086c41798469d0868535943a",
    "domain_id": "ce8df55870164338a72d7e828a966a2a",
    "id": "894daf0db79c4ccb839490770fa06596",
    "name": "新建分组22",
    "ordinal": 2,
    "parent_id": "",
    "path_id": "894daf0db79c4ccb839490770fa06596",
    "project_id": "d80a8a6530324b7bac972cbb8a9f28ec",
    "update_time": null,
    "updater": null
  },
  {
    "children": null,
    "create_time": 1698487008000,
    "creator": "847a5317086c41798469d0868535943a",
    "domain_id": "ce8df55870164338a72d7e828a966a2a",
    "id": "2ca78947b25847a9ab68a07d8ef1347b",
    "name": "新建分组11",
    "ordinal": 1,
    "parent_id": "",
    "path_id": "2ca78947b25847a9ab68a07d8ef1347b",
    "project_id": "d80a8a6530324b7bac972cbb8a9f28ec",
    "update_time": null,
    "updater": null
  },
  {
    "children": [
      {
        "children": null,
        "create_time": 1698487527000,
        "creator": "847a5317086c41798469d0868535943a",
        "domain_id": "ce8df55870164338a72d7e828a966a2a",
        "id": "d805c90bf99049d3a49e83d2024df6b8",
        "name": "新建分组3",
        "ordinal": 1,
        "parent_id": "58d55f8a646443a984e7399632b3963e",
        "path_id": "58d55f8a646443a984e7399632b3963e.d805c90bf99049d3a49e83d2024df6b8",
        "project_id": "d80a8a6530324b7bac972cbb8a9f28ec",
        "update_time": 1698487868000,
        "updater": "847a5317086c41798469d0868535943a"
      },
      {
        "children": [
          {
            "children": null,
            "create_time": 1698487502000,
            "creator": "847a5317086c41798469d0868535943a",
            "domain_id": "ce8df55870164338a72d7e828a966a2a",
            "id": "1b80aa3df0984e9caffefdc4e557524e",
            "name": "新建分组4",
            "ordinal": 2,
            "parent_id": "ebb779b3b9f742e181b1f6829fa1aca0",
            "path_id": "58d55f8a646443a984e7399632b3963e.ebb779b3b9f742e181b1f6829fa1aca0.1b80aa3df0984e9caffefdc4e557524e",
            "project_id": "d80a8a6530324b7bac972cbb8a9f28ec",
            "update_time": null,
            "updater": null
          },
          {
            "children": null,
            "create_time": 1698486710000,
            "creator": "847a5317086c41798469d0868535943a",
            "domain_id": "ce8df55870164338a72d7e828a966a2a",
            "id": "6bc8a3cda52c41fe84d71c9ff86161ea",
            "name": "新建分组3",
            "ordinal": 1,
            "parent_id": "ebb779b3b9f742e181b1f6829fa1aca0",
            "path_id": "58d55f8a646443a984e7399632b3963e.ebb779b3b9f742e181b1f6829fa1aca0.6bc8a3cda52c41fe84d71c9ff86161ea",
            "project_id": "d80a8a6530324b7bac972cbb8a9f28ec",
            "update_time": null,
            "updater": null
          }
        ],
        "create_time": 1698485344000,
        "creator": "847a5317086c41798469d0868535943a",
        "domain_id": "ce8df55870164338a72d7e828a966a2a",
        "id": "ebb779b3b9f742e181b1f6829fa1aca0",
        "name": "新建分组",
        "ordinal": 0,
        "parent_id": "58d55f8a646443a984e7399632b3963e",
        "path_id": "58d55f8a646443a984e7399632b3963e.ebb779b3b9f742e181b1f6829fa1aca0",
        "project_id": "d80a8a6530324b7bac972cbb8a9f28ec",
        "update_time": null,
        "updater": null
      }
    ],
    "create_time": 1698484566000,
    "creator": "847a5317086c41798469d0868535943a",
    "domain_id": "ce8df55870164338a72d7e828a966a2a",
    "id": "58d55f8a646443a984e7399632b3963e",
    "name": "G2",
    "ordinal": 0,
    "parent_id": "",
    "path_id": "58d55f8a646443a984e7399632b3963e",
    "project_id": "d80a8a6530324b7bac972cbb8a9f28ec",
    "update_time": 1698485674000,
    "updater": "847a5317086c41798469d0868535943a"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
