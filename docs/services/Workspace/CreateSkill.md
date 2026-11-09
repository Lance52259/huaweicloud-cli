# CreateSkill

创建企业自研技能，支持同时上传技能包。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/skills`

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
  --category
    required    string    body    技能分类枚举。
  --display_name
    required    string    body    技能名称。
  --slug
    required    string    body    技能slug，创建后不可修改。
  --alias_name
    optional    string    body    别名（业务界面可修改的名称）。
  --cover
    optional    string    body    封面图 base64 编码。
  --description
    optional    string    body    技能描述。
  --packages.[N].package_hash
    optional    string    body    技能包 SHA256 哈希值（前端上传前计算）。
  --packages.[N].package_name
    optional    string    body    技能包文件名（与 getUploadUrls 中的 packageName 一致），服务端据此构造 OBS 路径。
  --packages.[N].package_size
    optional    integer    body    技能包大小（字节），最大 104857600。
  --packages.[N].regions.[N].region
    optional    string    body    区域标识（如 cn-north-7）。
  --packages.[N].regions.[N].upload_status
    optional    string    body    上传状态枚举。
  --packages.[N].version
    optional    string    body    版本号。
  --source
    optional    string    body    技能来源枚举。
  --support_os_types.[N]
    optional    array<string>    body    支持的操作系统类型列表。
  --tags.[N]
    optional    array<string>    body    技能标签。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace CreateSkill --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateSkill --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "alias_name": "Doc Helper",
    "category": "WEB_SEARCH",
    "cover": "data:image/png;base64,iVBOR...",
    "description": "Enterprise internal document processing skill",
    "display_name": "Doc Helper",
    "packages": [
      {
        "package_hash": "sha256-abc123...",
        "package_name": "internal-doc-helper-1.0.0.zip",
        "package_size": 52428800,
        "regions": [
          {
            "region": "cn-north-7",
            "upload_status": "UPLOADED"
          }
        ],
        "version": "1.0.0"
      }
    ],
    "slug": "internal-doc-helper",
    "source": "CUSTOM",
    "support_os_types": [
      {}
    ],
    "tags": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace CreateSkill --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

```json
{
  "alias_name": "Doc Helper",
  "attach_instance_number": 0,
  "category": "DOC_KNOWLEDGE",
  "cover": "data:image/png;base64,iVBOR...",
  "create_time": "2026-05-13T08:00:00Z",
  "current_package_id": "pkg-uuid-010",
  "description": "Enterprise internal document processing skill",
  "display_name": "Doc Helper",
  "id": "skill-uuid-002",
  "owner_type": "TENANT",
  "packages": [
    {
      "id": "pkg-uuid-010",
      "package_status": "PUBLISHED",
      "regions": [
        "cn-north-7"
      ],
      "revision": 1,
      "version": "1.0.0"
    }
  ],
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
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
