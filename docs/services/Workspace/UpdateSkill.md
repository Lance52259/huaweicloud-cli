# UpdateSkill

更新企业自研技能信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v3/ai-agents/skills/{{skill_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言，用于国际化。
    - en-us：英文
    - zh-cn：中文
  --skill_id
    required    string    path    技能标识。
  --alias_name
    optional    string    body    别名（业务界面可修改的名称）。
  --category
    optional    string    body    技能分类枚举。
  --cover
    optional    string    body    封面图 base64 编码。
  --description
    optional    string    body    技能描述。
  --display_name
    optional    string    body    技能名称。
  --source
    optional    string    body    技能来源枚举。
  --status
    optional    string    body    技能状态枚举。
  --support_os_types.[N]
    optional    array<string>    body    支持的操作系统类型列表。
  --tags.[N]
    optional    array<string>    body    技能标签。
```

## 请求示例

1. 执行 `hcloud Workspace UpdateSkill --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateSkill --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alias_name": "value",
    "category": "value",
    "cover": "value",
    "description": "value",
    "display_name": "value",
    "source": "value",
    "status": "value",
    "support_os_types": [
      {}
    ],
    "tags": [
      {}
    ]
  },
  "path": {
    "skill_id": "value"
  }
}
```

```bash
hcloud Workspace UpdateSkill --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    技能id。
  slug
    string    技能slug。
  display_name
    string    技能名称。
  alias_name
    string    别名。
  description
    string    技能描述。
  category
    string    技能分类枚举。
  tags.[N]
    array<string>    技能标签。
  owner_type
    string    技能所有者类型枚举。
  visibility_scope
    string    可见性范围枚举。
  visible_domain_ids.[N]
    array<string>    可见租户 ID 列表，仅 visibility_scope=SPECIFIC_TENANTS 时返回。
  status
    string    技能状态枚举。
  current_package_id
    string    当前生效的技能包id。
  cover
    string    技能封面图 base64 编码。
  source
    string    技能来源枚举。
  support_os_types.[N]
    array<string>    支持的操作系统类型列表。
  packages.[N].id
    string    技能包id。
  packages.[N].version
    string    版本号。
  packages.[N].revision
    integer    版本修订号。
  packages.[N].package_status
    string    技能包状态枚举。
  packages.[N].regions.[N]
    array<string>    已部署的区域标识列表。
  create_time
    string    创建时间（ISO8601格式，UTC时区）。
  update_time
    string    更新时间（ISO8601格式，UTC时区）。
  attach_instance_number
    integer    已绑定实例数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alias_name": "Doc Helper",
  "attach_instance_number": 5,
  "category": "DOC_KNOWLEDGE",
  "create_time": "2026-05-13T08:00:00Z",
  "current_package_id": "pkg-uuid-010",
  "description": "Updated description",
  "display_name": "Doc Helper (Updated)",
  "id": "skill-uuid-002",
  "owner_type": "TENANT",
  "slug": "internal-doc-helper",
  "source": "CUSTOM",
  "status": "ACTIVE",
  "support_os_types": [
    "Windows",
    "Linux"
  ],
  "tags": [
    "document",
    "knowledge"
  ],
  "update_time": "2026-05-13T08:30:00Z",
  "visibility_scope": "OWNER_ONLY"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
