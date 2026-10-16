# ShowTemplateVersionMetadata

获取模板版本元数据（ShowTemplateVersionMetadata）

此API用于展示某一版本模板的元数据

  * template_id是模板的唯一Id。此Id由资源编排服务在生成模板的时候生成，为UUID。由于模板名仅仅在同一时间下唯一，即用户允许先生成一个叫HelloWorld的模板，删除，再重新创建一个同名模板。对于团队并行开发，用户可能希望确保当前我操作的模板就是我认为的那个，而不是其他队友删除后创建的同名模板。因此，使用ID就可以做到强匹配。资源编排服务保证每次创建的模板所对应的ID都不相同，更新不会影响ID。如果给予的template_id和当前模板管理的ID不一致，则返回400

ShowTemplateVersionMetadata返回的信息只包含模板版本元数据信息（具体摘要信息见ShowTemplateVersionMetadataResponseBody），如果用户需要了解模板版本内容，请调用ShowTemplateVersionContent

- 云服务：RFS（RFS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/templates/{{template_name}}/versions/{{version_id}}/metadata`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --Client-Request-Id
    required    string    header    用户指定的，对于此请求的唯一ID，用于定位某个请求，推荐使用UUID
  --template_name
    required    string    path    模板（Template）的名字。此名字在domain_id+region下应唯一，可以使用中文、大小写英文、数字、下划线、中划线。首字符需为中文或者英文，区分大小写。
  --version_id
    required    string    path    模板版本ID，以大写V开头，每次创建模板版本，模板版本ID数字部分会自增加一
  --template_id
    optional    string    query    模板的ID。当template_id存在时，模板服务会检查template_id是否和template_name匹配，不匹配会返回400
```

## 请求示例

1. 执行 `hcloud RFS ShowTemplateVersionMetadata --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RFS ShowTemplateVersionMetadata --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "template_name": "value",
    "version_id": "value"
  },
  "query": {
    "template_id": "value"
  }
}
```

```bash
hcloud RFS ShowTemplateVersionMetadata --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  template_id
    string    模板的唯一ID，由模板服务随机生成
  template_name
    string    模板（Template）的名字。此名字在domain_id+region下应唯一，可以使用中文、大小写英文、数字、下划线、中划线。首字符需为中文或者英文，区分大小写。
  version_description
    string    模板版本的描述。可用于客户识别自己的模板版本
  create_time
    string    版本创建时间，格式遵循RFC3339，即yyyy-mm-ddTHH:MM:SSZ，如1970-01-01T00:00:00Z
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": "2023-05-09T08:00:00Z",
  "template_id": "1b15e005-bdbb-4bd7-8f9a-a09b6774b4b3",
  "template_name": "my_template",
  "version_description": "version description"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
