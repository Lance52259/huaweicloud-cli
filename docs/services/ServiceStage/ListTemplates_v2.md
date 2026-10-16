# ListTemplates

此API用来获取所有内置应用组件模板。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cas/metadata/templates`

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
hcloud ServiceStage ListTemplates/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  templates
    array    模板列表。
  templates.runtime
    string    -
  templates.source_repo_url
    string    源码仓库URL
  templates.source_type
    string    模板类别。
  templates.template_desc
    string    模板描述。
  templates.template_name
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "templates": [
    {
      "runtime": "Php7",
      "source_repo_url": "swr.cn-north-1.myhuaweicloud.com/op_svc_cse/magento:2.2-int-1.0",
      "source_type": "Swr",
      "template_desc": "Magento e-commerce application",
      "template_name": "magento"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
