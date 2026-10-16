# ListCommonSkillPackages

企业租户查询公共技能的技能包列表（只读）。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/ai-agents/common-skills/{{skill_id}}/packages`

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
```

## 请求示例

1. 执行 `hcloud Workspace ListCommonSkillPackages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace ListCommonSkillPackages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "skill_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud Workspace ListCommonSkillPackages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数。
  items.[N].id
    string    技能包id。
  items.[N].version
    string    版本号。
  items.[N].revision
    integer    版本修订号。
  items.[N].package_hash
    string    技能包 SHA256 哈希值。
  items.[N].package_size
    integer    技能包大小（字节）。
  items.[N].package_status
    string    技能包状态枚举。
  items.[N].uploaded_by
    string    上传者。
  items.[N].uploaded_role
    string    上传者角色。
  items.[N].regions.[N].region
    string    区域标识。
  items.[N].regions.[N].obs_bucket
    string    OBS 桶名。
  items.[N].regions.[N].obs_object_key
    string    OBS 对象键。
  items.[N].regions.[N].upload_status
    string    上传状态枚举。
  items.[N].remark
    string    备注。
  items.[N].create_time
    string    创建时间（ISO8601格式，UTC时区）。
  items.[N].update_time
    string    更新时间（ISO8601格式，UTC时区）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "create_time": "2026-05-12T10:00:00Z",
      "id": "pkg-uuid-001",
      "package_hash": "sha256-abc123...",
      "package_size": 52428800,
      "package_status": "PUBLISHED",
      "regions": [
        {
          "obs_bucket": "wks-skills-cn-north-7",
          "obs_object_key": "skills/web-search-v1/1.0.0/web-search-v1.tar.gz",
          "region": "cn-north-7",
          "upload_status": "UPLOADED"
        }
      ],
      "remark": "Initial version",
      "revision": 1,
      "update_time": "2026-05-12T10:00:00Z",
      "uploaded_by": "sre-admin",
      "uploaded_role": "HUAWEI_ADMIN",
      "version": "1.0.0"
    },
    {
      "create_time": "2026-05-15T09:30:00Z",
      "id": "pkg-uuid-002",
      "package_hash": "sha256-def456...",
      "package_size": 54525952,
      "package_status": "PUBLISHED",
      "regions": [
        {
          "obs_bucket": "wks-skills-cn-north-7",
          "obs_object_key": "skills/web-search-v1/2.0.0/web-search-v1.tar.gz",
          "region": "cn-north-7",
          "upload_status": "UPLOADED"
        }
      ],
      "remark": "New version release",
      "revision": 1,
      "update_time": "2026-05-15T09:30:00Z",
      "uploaded_by": "sre-admin",
      "uploaded_role": "HUAWEI_ADMIN",
      "version": "2.0.0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
