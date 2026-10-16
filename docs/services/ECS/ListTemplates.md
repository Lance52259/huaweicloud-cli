# ListTemplates

根据用户请求条件从数据库筛选、查询启动模板相关信息。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v3/{{project_id}}/launch-templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --launch_template_id
    optional    array<string>    query    模板ID
  --limit
    optional    integer    query    max number of resources to return
  --marker
    optional    string    query    next page resource index id
  --name
    optional    array<string>    query    模板名称
```

## 请求示例

1. 执行 `hcloud ECS ListTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS ListTemplates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "launch_template_id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ]
  }
}
```

```bash
hcloud ECS ListTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  launch_templates.[N].id
    string    模板id
  launch_templates.[N].name
    string    模板名称
  launch_templates.[N].description
    string    模板描述
  launch_templates.[N].created_at
    string    创建时间
  launch_templates.[N].updated_at
    string    更新时间
  launch_templates.[N].default_version
    integer    模板默认版本号
  launch_templates.[N].latest_version
    integer    模板最新版本号
  page_info.next_marker
    string    -
  page_info.previous_marker
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "launch_templates": [
    {
      "created_at": "XXXXX-XX-XX",
      "default_version": 2,
      "description": "this template is used for XXXXXX",
      "id": "e6b99563-xxxx-xxxx-xxxx-1820d4fd2a67",
      "latest_version": 3,
      "name": "my-template",
      "updated_at": "XXXXX-XX-XX"
    }
  ],
  "page_info": {
    "next_marker": "string",
    "previous_marker": "string"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
