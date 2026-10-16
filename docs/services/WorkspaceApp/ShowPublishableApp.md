# ShowPublishableApp

查询应用组下可发布的应用。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/app-groups/{{app_group_id}}/publishable-app`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_group_id
    required    string    path    应用组ID。
```

## 请求示例

```bash
hcloud WorkspaceApp ShowPublishableApp --cli-profile=profileName --project_id=value --app_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数。
  group_images.[N]
    array<string>    组下面的镜像ID列表。
  items.[N]
    array<string>    可发布应用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "group_images": [
    "ad38efc4-113d-4ddc-bdbe-679fa50f0a58"
  ],
  "items": [
    {
      "command_param": "",
      "description": "",
      "execute_path": "C:\\Program Files (x86)\\Internet Explorer\\iexplore.exe",
      "icon_index": 0,
      "icon_path": "C:\\Program Files (x86)\\Internet Explorer\\iexplore.exe",
      "name": "Internet Explorer (x86)",
      "publishable": true,
      "publisher": "Microsoft Corporation",
      "source_image_ids": [
        "ad38efc4-113d-4ddc-bdbe-679fa50f0a58"
      ],
      "version": "11.0.14393.0",
      "work_path": ""
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
