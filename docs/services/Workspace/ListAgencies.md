# ListAgencies

查询委托功能。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/agencies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    optional    string    query    操作类型。
    - CREATE 创建
    - FIX 修复
  --scene
    optional    string    query    委托场景，多个用英文逗号分隔。
    - WORKSPACE：云桌面。
    - CLOUD_GAME：云游戏。
    - CLOUD_STORAGE 云存储。
    - SCREEN_RECORD：录屏审计。
```

## 请求示例

```bash
hcloud Workspace ListAgencies --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  existing_agencies.[N].name
    string    名称。
  existing_agencies.[N].id
    string    委托ID。
  existing_agencies.[N].scene
    string    委托场景。
  existing_agencies.[N].permissions.[N].system_permission_display_names.[N]
    array<string>    权限显示名称。
  existing_agencies.[N].permissions.[N].wanted_system_permission_display_names.[N]
    array<string>    权限显示名称。
  existing_agencies.[N].permissions.[N].should_have_system_permission_display_names.[N]
    array<string>    权限显示名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "existing_agencies": [
    {
      "name": "ServiceLinkedAgencyForWorkspace",
      "permissions": [
        {
          "should_have_system_permission_display_names": [
            "WorkspaceServiceLinkedAgencyPolicy"
          ],
          "system_permission_display_names": [
            "WorkspaceServiceLinkedAgencyPolicy"
          ],
          "wanted_system_permission_display_names": []
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
