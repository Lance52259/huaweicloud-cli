# ListProject

获取空间列表

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/eihealth-projects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud eiHealth ListProject/v1 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    个数
  projects.[N].id
    string    项目id
  projects.[N].name
    string    项目名称
  projects.[N].creator
    string    项目所有者
  projects.[N].role
    string    当前用户在该项目上的角色
  projects.[N].size
    integer    项目桶存储量
  projects.[N].status
    string    项目状态
  projects.[N].tags.[N]
    array<string>    标签列表
  projects.[N].description
    string    项目描述
  projects.[N].create_time
    string    项目创建时间
  projects.[N].update_time
    string    项目更新时间
  projects.[N].top_time
    string    **参数解释**：
    空间置顶时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  projects.[N].delete_time
    string    **参数解释**：
    请求删除时间。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  projects.[N].is_core
    boolean    **参数解释**：
    核心空间标记。
    **约束限制**：
    不涉及
    **取值范围**：
    true 或 false。
    **默认取值**：
    不涉及
  projects.[N].storage_tenant
    string    **参数解释**：
    空间桶来源租户。
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "projects": [
    {
      "create_time": "2020-09-10T10:07:17Z",
      "creator": "demo-user",
      "description": "This is demo project 1",
      "id": "fce1376b-72f9-4d15-9f95-9b533cb96fd1",
      "name": "demo-project-1",
      "role": "Admin",
      "size": 1123243536,
      "status": "ACTIVE",
      "tags": [
        "tag1"
      ],
      "update_time": "2020-09-10T10:07:17Z"
    },
    {
      "create_time": "2020-09-10T10:07:17Z",
      "creator": "demo-user",
      "delete_time": "2020-09-10T10:07:17Z",
      "description": "This is demo project 2",
      "id": "fce1376b-72f9-4d15-9f95-9b533cb96fd2",
      "name": "demo-project-2",
      "role": "Admin",
      "size": 1123243536,
      "status": "TO_BE_DELETED",
      "tags": [
        "tag1"
      ],
      "update_time": "2020-09-10T10:07:17Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
