# ShowTemplateVersionContent

获取模板版本内容（ShowTemplateVersionContent）

此API用于获取用户的模板版本内容

  * template_id是模板的唯一Id。此Id由资源编排服务在生成模板的时候生成，为UUID。由于模板名仅仅在同一时间下唯一，即用户允许先生成一个叫HelloWorld的模板，删除，再重新创建一个同名模板。对于团队并行开发，用户可能希望确保当前我操作的模板就是我认为的那个，而不是其他队友删除后创建的同名模板。因此，使用ID就可以做到强匹配。资源编排服务保证每次创建的模板所对应的ID都不相同，更新不会影响ID。如果给予的template_id和当前模板管理的ID不一致，则返回400
  * 此api会以临时重定向形式返回模板内容的下载链接，用户通过下载获取模板版本内容（OBS Pre Signed地址，有效期为5分钟）
  * 如果手动访问重定向的obs下载链接，请求时不可以携带任何的Request-Header，否则会导致签名失败

ShowTemplateVersionContent返回的信息只包含模板版本内容，如果想知道模板版本的元数据，请调用ShowTemplateVersionMetadata

- 云服务：AOS（AOS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/templates/{{template_name}}/versions/{{version_id}}`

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
  --access_control_source_ips
    optional    array<string>    query    允许访问资源栈模板的source ip列表，source ip应是具有CIDR表示法且带有子网掩码的IPv4地址。
  --access_control_source_vpc_ids
    optional    array<string>    query    允许访问资源栈模板的source vpc id列表， source vpc id应仅包含小写字母、数字或中划线。
  --template_id
    optional    string    query    模板的ID。当template_id存在时，模板服务会检查template_id是否和template_name匹配，不匹配会返回400
```

## 请求示例

1. 执行 `hcloud AOS ShowTemplateVersionContent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOS ShowTemplateVersionContent --skeleton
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
    "access_control_source_ips": [
      "value1"
    ],
    "access_control_source_vpc_ids": [
      "value1"
    ],
    "template_id": "value"
  }
}
```

```bash
hcloud AOS ShowTemplateVersionContent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
