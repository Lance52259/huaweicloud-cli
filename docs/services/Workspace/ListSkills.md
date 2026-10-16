# ListSkills

查询企业自研技能列表，支持按分类、状态过滤。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/ai-agents/skills`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言，用于国际化。
    - en-us：英文
    - zh-cn：中文
  --category
    optional    string    query    技能分类。
  --limit
    optional    integer    query    分页大小，默认20。
  --offset
    optional    integer    query    偏移量，默认0。
  --skill_name
    optional    string    query    技能名称（模糊匹配slug、display_name和alias_name）。
  --status
    optional    string    query    技能状态。
```

## 请求示例

1. 执行 `hcloud Workspace ListSkills --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListSkills --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "category": "value",
    "limit": 1,
    "offset": 1,
    "skill_name": "value",
    "status": "value"
  }
}
```

```bash
hcloud Workspace ListSkills --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数。
  items.[N].id
    string    技能id。
  items.[N].slug
    string    技能slug。
  items.[N].display_name
    string    技能名称。
  items.[N].alias_name
    string    别名。
  items.[N].category
    string    技能分类枚举。
  items.[N].description
    string    技能描述。
  items.[N].tags.[N]
    array<string>    技能标签。
  items.[N].status
    string    技能状态枚举。
  items.[N].visibility_scope
    string    可见性范围枚举。
  items.[N].current_package_id
    string    当前生效的技能包id。
  items.[N].current_version
    string    当前生效版本号。
  items.[N].current_revision
    integer    当前生效版本修订号。
  items.[N].cover
    string    技能封面图 base64 编码。
  items.[N].source
    string    技能来源枚举。
  items.[N].support_os_types.[N]
    array<string>    支持的操作系统类型列表。
  items.[N].create_time
    string    创建时间（ISO8601格式，UTC时区）。
  items.[N].update_time
    string    更新时间（ISO8601格式，UTC时区）。
  items.[N].attach_instance_number
    integer    已绑定实例数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "alias_name": "Doc Helper",
      "attach_instance_number": 5,
      "category": "DOC_KNOWLEDGE",
      "create_time": "2026-05-13T08:00:00Z",
      "current_package_id": "pkg-uuid-010",
      "current_revision": 1,
      "current_version": "1.0.0",
      "description": "Enterprise internal document processing skill",
      "display_name": "Doc Helper",
      "id": "skill-uuid-002",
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
      "update_time": "2026-05-13T08:00:00Z",
      "visibility_scope": "OWNER_ONLY"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
