# CreateSkillBindings

批量绑定技能到实例。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/skill-bindings`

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
  --instance_ids.[N]
    required    array<string>    body    实例 ID 列表。
  --skill_ids.[N]
    required    array<string>    body    技能 ID 列表。
  --tags.[N]
    optional    array<string>    body    标签列表，格式为 key:value，通过标签查询 tbl_desktop_tags 表获取关联实例ID，与 instance_ids 合并后去重。
  --versions.[N]
    optional    array<string>    body    技能版本列表，与 skill_ids 一一对应。不传或对应位置为空时使用技能当前版本。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace CreateSkillBindings --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CreateSkillBindings --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "skill_ids": [
      {}
    ],
    "tags": [
      {}
    ],
    "versions": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace CreateSkillBindings --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  job_id
    string    批量绑定操作的 TaskFlow 任务 ID。
  total
    integer    请求总数。
  success_count
    integer    成功数量。
  failed_count
    integer    失败数量。
  failed_details.[N].instance_id
    string    实例 ID。
  failed_details.[N].skill_id
    string    技能 ID。
  failed_details.[N].error_code
    string    错误码，格式 WKS.XXXXXXXX。
  failed_details.[N].error_msg
    string    错误信息。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "failed_count": 2,
  "failed_details": [
    {
      "error_code": "WKS.00311142",
      "error_msg": "Skill is not available in this region",
      "instance_id": "instance-001",
      "skill_id": "skill-uuid-001"
    },
    {
      "error_code": "WKS.00311143",
      "error_msg": "Instance does not exist",
      "instance_id": "instance-002",
      "skill_id": "skill-uuid-002"
    }
  ],
  "job_id": "job-uuid-001",
  "success_count": 4,
  "total": 6
}
```
### 成功响应示例（HTTP 207）

```json
{
  "failed_count": 2,
  "failed_details": [
    {
      "error_code": "WKS.00311142",
      "error_msg": "Skill is not available in this region",
      "instance_id": "instance-001",
      "skill_id": "skill-uuid-003"
    }
  ],
  "job_id": "job-uuid-001",
  "success_count": 4,
  "total": 6
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
