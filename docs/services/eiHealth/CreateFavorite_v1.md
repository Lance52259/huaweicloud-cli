# CreateFavorite

添加收藏。

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/favorites`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --display_info
    required    string    body    展示信息。
  --location_info
    required    string    body    定位信息。
  --resource_id
    required    string    body    收藏的资源ID。
  --resource_name
    required    string    body    收藏的资源名称，正则匹配中文，英文字母和数字及下划线。
  --resource_type
    required    string    body    收藏的资源类型，正则匹配英文字母和数字及下划线。
  --type
    required    string    body    收藏类型。
```

## 请求示例

1. 执行 `hcloud eiHealth CreateFavorite/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CreateFavorite/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "display_info": "value",
    "location_info": "value",
    "resource_id": "value",
    "resource_name": "value",
    "resource_type": "value",
    "type": "value"
  },
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud eiHealth CreateFavorite/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    收藏记录ID。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "id": "baabcb56-5bb6-11eb-8a0d-fa163e3ddba1"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
