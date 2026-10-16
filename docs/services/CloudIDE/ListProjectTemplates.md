# ListProjectTemplates

查询技术栈模板工程

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`GET /v2/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --stack_id
    required    string    query    技术栈ID，通过技术栈管理ListStacks接口获取。
  --arch
    optional    string    query    cpu架构 x86|arm
```

## 请求示例

```bash
hcloud CloudIDE ListProjectTemplates --cli-profile=profileName --stack_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  templates.[N].description
    string    描述
  templates.[N].display_name
    string    显示名
  templates.[N].logo
    string    图标
  templates.[N].name
    string    模板名
  templates.[N].path
    string    路径
  templates.[N].project_type
    string    项目类型
  templates.[N].region
    string    区域
  templates.[N].source.location
    string    位置
  templates.[N].source.parameters.{*}
    string    参数值
  templates.[N].source.type
    string    类型
  templates.[N].tags.[N]
    array<string>    tags
  templates.[N].template_id
    integer    模板id
  templates.[N].arch
    string    cpu架构
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "success",
  "templates": [
    {
      "arch": "x86,arm",
      "description": "A basic example using Spring servlets. The app returns\nvalues entered into a submit form.",
      "display_name": "web-java-spring",
      "name": "web-java-spring",
      "path": "/web-java-spring",
      "project_type": "maven",
      "region": "cn-north-7",
      "source": {
        "location": "git@codehub.alpha.devcloud.inhuawei.com:Demo00226/JavaWeb.git",
        "parameters": {},
        "type": "git"
      },
      "tags": [
        "maven",
        "spring",
        "java",
        "web"
      ],
      "template_id": 5
    }
  ]
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 406）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
