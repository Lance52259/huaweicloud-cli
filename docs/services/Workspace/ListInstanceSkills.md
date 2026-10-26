# ListInstanceSkills

查询实例绑定的技能列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/ai-agents/instances/{{instance_id}}/skills`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace ListInstanceSkills --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListInstanceSkills --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace ListInstanceSkills --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
