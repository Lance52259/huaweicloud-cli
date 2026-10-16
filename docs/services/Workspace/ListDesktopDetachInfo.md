# ListDesktopDetachInfo

查询桌面解绑信息。

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/desktops/{{desktop_id}}/detach-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --desktop_id
    required    string    path    桌面ID。
```

## 请求示例

```bash
hcloud Workspace ListDesktopDetachInfo --cli-profile=profileName --project_id=value --desktop_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  desktop_detach_infos.[N].desktop_id
    string    桌面id。
  desktop_detach_infos.[N].desktop_name
    string    桌面名称。
  desktop_detach_infos.[N].user_id
    string    用户id。
  desktop_detach_infos.[N].user_name
    string    用户名称。
  desktop_detach_infos.[N].user_group
    string    用户权限。
  desktop_detach_infos.[N].detach_time
    string    解绑时间。
  desktop_detach_infos.[N].type
    string    对象类型，可选值为：
    - USER：用户。
    - GROUP：用户组。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "desktop_detach_infos": [
    {
      "desktop_id": "string",
      "desktop_name": "string",
      "detach_time": "string",
      "type": "USER",
      "user_group": "string",
      "user_id": "string",
      "user_name": "string"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
