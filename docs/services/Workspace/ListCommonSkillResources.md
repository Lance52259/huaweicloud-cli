# ListCommonSkillResources

查询公共技能绑定的资源列表。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/ai-agents/common-skills/{{skill_id}}/resources`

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
  --limit
    optional    integer    query    分页大小，默认20。
  --offset
    optional    integer    query    偏移量，默认0。
  --version
    optional    string    query    技能版本号。
```

## 请求示例

1. 执行 `hcloud Workspace ListCommonSkillResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListCommonSkillResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "skill_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "version": "value"
  }
}
```

```bash
hcloud Workspace ListCommonSkillResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数。
  items.[N].id
    string    资源记录ID。
  items.[N].resource_type
    string    资源类型，DESKTOP或DESKTOP_TAG。
  items.[N].resource_id
    string    资源ID（DESKTOP时为instance_id，DESKTOP_TAG时为key:value）。
  items.[N].resource_name
    string    资源名称（DESKTOP时为实例名称，DESKTOP_TAG时为标签）。
  items.[N].skill_version
    string    技能版本号。
  items.[N].create_time
    string    创建时间（ISO8601格式，UTC时区）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "create_time": "2026-06-29T11:11:36Z",
      "id": "132",
      "resource_id": "6498e59f-8b7a-4b75-b73f-c12a7dc9b525",
      "resource_name": "ydc00002",
      "resource_type": "DESKTOP",
      "skill_version": "1.0.0"
    },
    {
      "create_time": "2026-06-30T08:00:00Z",
      "id": "145",
      "resource_id": "env:production",
      "resource_name": "env:production",
      "resource_type": "DESKTOP_TAG",
      "skill_version": "1.0.0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
