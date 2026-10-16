# CreateTemplateVersion

创建模板版本（CreateTemplateVersion）

此API用于创建新的模板版本

  * 请求中必须包括template_uri或template_body。前者为模板内容obs链接，后者为模板内容
  * 新创建的模板版本版本ID会自动在当前最大模板版本ID的基础上加1
  * 创建模板版本需要的具体信息详见：CreateTemplateVersionRequestBody
  * template_id是模板的唯一Id。此Id由资源编排服务在生成模板的时候生成，为UUID。由于模板名仅仅在同一时间下唯一，即用户允许先生成一个叫HelloWorld的模板，删除，再重新创建一个同名模板。对于团队并行开发，用户可能希望确保当前我操作的模板就是我认为的那个，而不是其他队友删除后创建的同名模板。因此，使用ID就可以做到强匹配。资源编排服务保证每次创建的模板所对应的ID都不相同，更新不会影响ID。如果给予的template_id和当前模板管理的ID不一致，则返回400

- 云服务：RFS（RFS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/templates/{{template_name}}/versions`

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
  --template_id
    optional    string    query    模板的ID。当template_id存在时，模板服务会检查template_id是否和template_name匹配，不匹配会返回400
  --template_body
    optional    string    body    HCL模板，描述了模板中使用的资源 template_body 和 template_uri 有且仅有一个存在
  --template_uri
    optional    string    body    HCL模板的obs链接，该模板描述了资源的目标状态
    
    对应的文件应该是纯tf文件或zip压缩包
    
    纯tf文件需要以`.tf`或者`.tf.json`结尾，并遵守hcl语法
    
    压缩包目前只支持zip格式，文件需要以".zip"结尾。解压后的文件不得包含".tfvars"文件
    
    template_body 和 template_uri 有且仅有一个存在
  --version_description
    optional    string    body    模板版本的描述。可用于客户识别自己的模板版本
```

## 请求示例

1. 执行 `hcloud RFS CreateTemplateVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RFS CreateTemplateVersion --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "template_body": "value",
    "template_uri": "value",
    "version_description": "value"
  },
  "path": {
    "project_id": "value",
    "template_name": "value"
  },
  "query": {
    "template_id": "value"
  }
}
```

```bash
hcloud RFS CreateTemplateVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  version_id
    string    模板模板版本ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "version_id": "V10"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
