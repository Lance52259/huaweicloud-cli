# ListInstanceSkills

查询实例绑定的技能列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/ai-agents/instances/{{instance_id}}/skills`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言，用于国际化。
    - en-us：英文
    - zh-cn：中文
  --instance_id
    required    string    path    实例标识。
  --limit
    optional    integer    query    分页大小，默认20。
  --offset
    optional    integer    query    偏移量，默认0。
```

## 请求示例

1. 执行 `hcloud Workspace ListInstanceSkills --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListInstanceSkills --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud Workspace ListInstanceSkills --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数。
  items.[N].skill_id
    string    技能id。
  items.[N].display_name
    string    技能名称。
  items.[N].slug
    string    技能slug。
  items.[N].alias_name
    string    别名。
  items.[N].description
    string    技能描述。
  items.[N].owner_type
    string    技能所有者类型枚举。
  items.[N].install_status
    string    安装状态枚举。
  items.[N].package_id
    string    安装的技能包id。
  items.[N].version
    string    安装的技能包版本号。
  items.[N].installed_at
    string    安装时间（ISO8601格式，UTC时区）。
  items.[N].cover
    string    技能封面图 base64 编码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "alias_name": "Web Search",
      "cover": "data:image/png;base64,iVBOR...",
      "description": "Web search for real-time information",
      "display_name": "Web Search",
      "install_status": "INSTALLED",
      "installed_at": "2026-05-12T10:30:00Z",
      "owner_type": "COMMON",
      "package_id": "pkg-uuid-001",
      "skill_id": "skill-uuid-001",
      "slug": "web-search-v1",
      "version": "1.0.0"
    },
    {
      "alias_name": "Doc Helper",
      "cover": "data:image/png;base64,iVBOR...",
      "description": "Enterprise internal document processing skill",
      "display_name": "Doc Helper",
      "install_status": "INSTALLED",
      "installed_at": "2026-05-13T08:30:00Z",
      "owner_type": "TENANT",
      "package_id": "pkg-uuid-010",
      "skill_id": "skill-uuid-002",
      "slug": "internal-doc-helper",
      "version": "1.0.0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
