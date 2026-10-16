# ShowAppTemplate

查询应用程序模板详情（该功能目前仅支持华北-北京四、华东-上海一）

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/application/templates/{{id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id
    required    string    path    应用模板ID。
```

## 请求示例

```bash
hcloud FunctionGraph ShowAppTemplate --cli-profile=profileName --project_id=value --id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  name
    string    模板名称
  description
    string    模板描述
  runtime
    string    模板执行运行时
  category
    string    模板使用场景
  params
    string    模板参数
  image
    string    模板镜像文件（base64编码）
  deploy_count
    integer    模板部署次数
  version
    integer    模板版本
  template_guide
    string    模板指南
  create_time
    integer    模板创建时间
  update_time
    integer    模板更新时间
  resources.[N].resource_name
    string    资源名称
  resources.[N].icon
    string    图标文件（base64编码）
  resources.[N].href
    string    超链接地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "category": "AI",
  "create_time": 1699328406899,
  "deploy_count": 0,
  "description": "AI Drawing",
  "image": "iVBORw0KGgxxxxxx",
  "name": "AI Drawing Stable-Diffusion",
  "params": "",
  "resources": [
    {
      "href": "/console/?region=%s\u0026locale=zh-cn#/obs/manage/%s/object/list",
      "icon": "iVBORw0KGgoAAAANSUhEUgAAAGAAAABgCAYAAADixxxx",
      "resource_name": "Object Storage Service (OBS)"
    }
  ],
  "runtime": "http",
  "template_guide": "Stable Diffusion AI Drawing...",
  "update_time": 1699328406899,
  "version": 20231103
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
