# ListSkills

查询企业自研技能列表，支持按分类、状态过滤。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/ai-agents/skills`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ListSkills --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListSkills --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ListSkills --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
