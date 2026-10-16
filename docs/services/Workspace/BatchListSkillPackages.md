# BatchListSkillPackages

根据技能ID列表批量查询当前生效的技能包信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/skill-packages/batch-query`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言，用于国际化。
    - en-us：英文
    - zh-cn：中文
  --skill_ids.[N]
    required    array<string>    body    技能 ID 列表。
```

## 请求示例

1. 执行 `hcloud Workspace BatchListSkillPackages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace BatchListSkillPackages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "skill_ids": [
      {}
    ]
  }
}
```

```bash
hcloud Workspace BatchListSkillPackages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    返回的技能包结果总数。
  items.[N].skill_id
    string    技能 ID。
  items.[N].current_package.id
    string    技能包id。
  items.[N].current_package.version
    string    版本号。
  items.[N].current_package.revision
    integer    版本修订号。
  items.[N].current_package.package_status
    string    技能包状态枚举。
  items.[N].current_package.regions.[N]
    array<string>    已部署的区域标识列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "items": [
    {
      "current_package": {
        "id": "pkg-uuid-001",
        "package_status": "PUBLISHED",
        "regions": [
          "cn-north-7",
          "cn-south-1"
        ],
        "revision": 1,
        "version": "1.0.0"
      },
      "skill_id": "skill-uuid-001"
    },
    {
      "current_package": {
        "id": "pkg-uuid-010",
        "package_status": "PUBLISHED",
        "regions": [
          "cn-north-7"
        ],
        "revision": 1,
        "version": "1.0.0"
      },
      "skill_id": "skill-uuid-002"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
