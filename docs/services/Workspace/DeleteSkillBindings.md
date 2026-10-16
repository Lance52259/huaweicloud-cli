# DeleteSkillBindings

批量解绑技能。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/skill-bindings/delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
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
```

## 请求示例

1. 执行 `hcloud Workspace DeleteSkillBindings --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace DeleteSkillBindings --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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
    ]
  }
}
```

```bash
hcloud Workspace DeleteSkillBindings --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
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

### 成功响应示例（HTTP 200）

```json
{
  "failed_count": 0,
  "failed_details": [],
  "success_count": 4,
  "total": 4
}
```
### 成功响应示例（HTTP 207）

```json
{
  "failed_count": 0,
  "failed_details": [
    {
      "error_code": "WKS.00311142",
      "error_msg": "Skill is not available in this region",
      "instance_id": "instance-001",
      "skill_id": "skill-uuid-003"
    }
  ],
  "success_count": 4,
  "total": 4
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
