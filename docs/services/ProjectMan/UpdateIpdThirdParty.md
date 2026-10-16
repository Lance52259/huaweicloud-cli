# UpdateIpdThirdParty

需要修改IPD项目下的工作项对应的外部链接时，可调用此接口，用户可以通过项目ID和工作项ID确定工作项，传入需要修改的外部链接唯一标识ID，此ID可以通过查询外部链接接口获得，以及修改后的名称和地址，修改该工作项的某条外部链接的名称和地址。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`PUT /v2/projects/{{project_id}}/issues/{{issue_id}}/associate-third-party`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    string    path    工作项唯一ID。可以通过查询工作项列表或者查询树状工作项获取，响应消息体中的ID字段的值就是工作项ID。
  --id
    required    string    body    新关联外部链接时会创建一条数据，该数据的唯一标识ID，可以在查询外部链接接口以及关联外部链接接口响应体中找到。
  --title
    required    string    body    工作项下关联外部链接的名称。
  --url
    required    string    body    工作项下关联外部链接的地址。
```

## 请求示例

1. 执行 `hcloud ProjectMan UpdateIpdThirdParty --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ProjectMan UpdateIpdThirdParty --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "id": "value",
    "title": "value",
    "url": "value"
  },
  "path": {
    "issue_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud ProjectMan UpdateIpdThirdParty --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    响应状态。
  message
    string    修改工作项下外部链接失败的原因。
  result.fail.[N]
    array<string>    修改失败的字段列表。
  result.success.[N].[N]
    array<string>    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": null,
  "result": {
    "fail": [],
    "success": [
      [
        "modified_by",
        "title",
        "modified_date",
        "url"
      ]
    ]
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.02171202",
  "error_msg": "关联工作项类型参数错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
