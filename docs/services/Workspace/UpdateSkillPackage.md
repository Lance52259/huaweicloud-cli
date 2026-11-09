# UpdateSkillPackage

更新企业自研技能的技能包信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`PUT /v3/ai-agents/skills/{{skill_id}}/packages/{{package_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言，用于国际化。
    - en-us：英文
    - zh-cn：中文
  --package_id
    required    string    path    技能包标识。
  --skill_id
    required    string    path    技能标识。
  --package_status
    optional    string    body    技能包状态枚举。
  --remark
    optional    string    body    备注。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace UpdateSkillPackage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace UpdateSkillPackage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "package_status": "PUBLISHED",
    "remark": "Updated remark"
  },
  "path": {
    "package_id": "value",
    "skill_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace UpdateSkillPackage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
  "create_time": "2026-05-13T08:00:00Z",
  "id": "pkg-uuid-010",
  "package_hash": "sha256-abc123...",
  "package_size": 52428800,
  "package_status": "DISABLED",
  "regions": [
    {
      "obs_bucket": "wks-skills-cn-north-7",
      "obs_object_key": "skills/internal-doc-helper/1.0.0/internal-doc-helper-1.0.0.zip",
      "region": "cn-north-7",
      "upload_status": "UPLOADED"
    }
  ],
  "remark": "Pause this version",
  "revision": 1,
  "skill_id": "skill-uuid-002",
  "update_time": "2026-05-13T09:00:00Z",
  "uploaded_by": "tenant-user",
  "uploaded_role": "TENANT_ADMIN",
  "version": "1.0.0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
