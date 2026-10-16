# ListResWorkspaces

用于查询当前用户具有操作权限的工作空间列表。

- 云服务：RES（RES）
- 接口版本：v1
- 请求方式：`GET /v2.0/{{project_id}}/workspaces`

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
hcloud RES ListResWorkspaces --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    是否成功。
  workspaces.[N].created_at
    integer    创建时间。
  workspaces.[N].description
    string    描述。
  workspaces.[N].enterprise_project_id
    string    企业项目id。
  workspaces.[N].enterprise_project_name
    string    企业项目名称。
  workspaces.[N].id
    string    工作空间id。
  workspaces.[N].name
    string    工作空间名称。
  workspaces.[N].owner
    string    创建者。
  workspaces.[N].status
    string    状态。
  workspaces.[N].update_at
    integer    更新时间。
  workspaces.[N].userId
    string    用户id。
  workspaces.[N].projectId
    string    调用账户的项目Id
  message
    string    返回消息（请求成功时，不返回此字段）。
  error_code
    string    错误码（请求成功时，不返回此字段）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "workspaces": [
    {
      "created_at": 1587090097881,
      "description": "--",
      "enterprise_project_id": "0",
      "enterprise_project_name": "default",
      "id": "06a7c49afc00d4972ff1c0113d8c49ba",
      "name": "default",
      "owner": "ei_res_01",
      "projectId": "06a7c49afc00d4972ff1c0113d8c49ba",
      "status": "NORMAL",
      "update_at": 1587090097881,
      "userId": "06a7c49bb080d3311f77c011850266e5"
    },
    {
      "created_at": 1585721614279,
      "description": "test",
      "enterprise_project_id": "0",
      "enterprise_project_name": "default",
      "id": "3b3c7f8a36614d359d919089d4805901",
      "name": "res_atuo-test",
      "owner": "ei_res_01",
      "projectId": "06a7c49afc00d4972ff1c0113d8c49ba",
      "status": "NORMAL",
      "update_at": 1585721614279,
      "userId": "06a7c49bb080d3311f77c011850266e5"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
