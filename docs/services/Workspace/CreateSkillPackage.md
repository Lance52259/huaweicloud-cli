# CreateSkillPackage

为企业自研技能上传新版本技能包。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/skills/{{skill_id}}/packages`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Client-Token
    optional    string    header    幂等性标识，UUID格式。
    创建类接口携带该请求头，服务端据此实现幂等控制；响应头返回相同值。
  --X-Language
    optional    string    header    语言，用于国际化。
    - en-us：英文
    - zh-cn：中文
  --skill_id
    required    string    path    技能标识。
  --package_hash
    required    string    body    技能包 SHA256 哈希值（前端上传前计算）。
  --package_name
    required    string    body    技能包文件名（与 getUploadUrls 中的 packageName 一致），服务端据此构造 OBS 路径。
  --package_size
    required    integer    body    技能包大小（字节）。
  --regions.[N].region
    required    string    body    区域标识（如 cn-north-7）。
  --regions.[N].upload_status
    required    string    body    上传状态枚举。
  --version
    required    string    body    版本号。
  --remark
    optional    string    body    备注。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace CreateSkillPackage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateSkillPackage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "package_hash": "sha256-def456...",
    "package_name": "internal-doc-helper-2.0.0.zip",
    "package_size": 62914560,
    "regions": [
      {
        "region": "cn-north-7",
        "upload_status": "UPLOADED"
      }
    ],
    "remark": "New version upload",
    "version": "2.0.0"
  },
  "path": {
    "skill_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace CreateSkillPackage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

```json
{
  "create_time": "2026-06-01T10:00:00Z",
  "id": "pkg-uuid-011",
  "package_hash": "sha256-def456...",
  "package_size": 62914560,
  "package_status": "PUBLISHED",
  "regions": [
    {
      "obs_bucket": "wks-skills-cn-north-7",
      "obs_object_key": "skills/internal-doc-helper/2.0.0/internal-doc-helper-2.0.0.zip",
      "region": "cn-north-7",
      "upload_status": "UPLOADED"
    }
  ],
  "remark": "New version upload",
  "revision": 1,
  "skill_id": "skill-uuid-002",
  "update_time": "2026-06-01T10:00:00Z",
  "uploaded_by": "tenant-user",
  "uploaded_role": "TENANT_ADMIN",
  "version": "2.0.0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
