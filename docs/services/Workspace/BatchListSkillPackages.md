# BatchListSkillPackages

根据技能ID列表批量查询当前生效的技能包信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v3/ai-agents/skill-packages/batch-query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    语言，用于国际化。
    - en-us：英文
    - zh-cn：中文
  --skill_ids.[N]
    required    array<string>    body    技能 ID 列表。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Workspace BatchListSkillPackages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace BatchListSkillPackages --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "skill_ids": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Workspace BatchListSkillPackages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    返回的技能包结果总数。
  items.[N].skill_id
    string    技能 ID。
  items.[N].current_package.id
    string    技能包id。
  items.[N].current_package.version
    string    版本号。
  items.[N].current_package.revision
    integer    版本修订号。
  items.[N].current_package.package_status
    string    技能包状态枚举。
  items.[N].current_package.regions.[N]
    array<string>    已部署的区域标识列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "items": [
    {
      "current_package": {
        "id": "pkg-uuid-001",
        "package_status": "PUBLISHED",
        "regions": [
          "cn-north-7",
          "cn-south-1"
        ],
        "revision": 1,
        "version": "1.0.0"
      },
      "skill_id": "skill-uuid-001"
    },
    {
      "current_package": {
        "id": "pkg-uuid-010",
        "package_status": "PUBLISHED",
        "regions": [
          "cn-north-7"
        ],
        "revision": 1,
        "version": "1.0.0"
      },
      "skill_id": "skill-uuid-002"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
