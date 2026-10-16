# ShowCommonSkillPackage

企业租户查询公共技能的技能包详情（只读）。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v3/ai-agents/common-skills/{{skill_id}}/packages/{{package_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言，用于国际化。
    - en-us：英文
    - zh-cn：中文
  --package_id
    required    string    path    技能包标识。
  --skill_id
    required    string    path    技能标识。
```

## 请求示例

```bash
hcloud Workspace ShowCommonSkillPackage --cli-profile=profileName --package_id=value --skill_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    技能包id。
  skill_id
    string    所属技能id。
  version
    string    版本号。
  revision
    integer    版本修订号。
  package_hash
    string    技能包 SHA256 哈希值。
  package_size
    integer    技能包大小（字节）。
  package_status
    string    技能包状态枚举。
  uploaded_by
    string    上传者。
  uploaded_role
    string    上传者角色。
  regions.[N].region
    string    区域标识。
  regions.[N].obs_bucket
    string    OBS 桶名。
  regions.[N].obs_object_key
    string    OBS 对象键。
  regions.[N].upload_status
    string    上传状态枚举。
  remark
    string    备注。
  create_time
    string    创建时间（ISO8601格式，UTC时区）。
  update_time
    string    更新时间（ISO8601格式，UTC时区）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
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
  "skill_id": "skill-uuid-001",
  "update_time": "2026-05-12T10:00:00Z",
  "uploaded_by": "sre-admin",
  "uploaded_role": "HUAWEI_ADMIN",
  "version": "1.0.0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
