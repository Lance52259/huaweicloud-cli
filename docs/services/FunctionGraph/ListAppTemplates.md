# ListAppTemplates

查询应用程序模板列表（该功能目前仅支持华北-北京四、华东-上海一）

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/application/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    模板语言
  --category
    optional    string    query    模板类别
  --marker
    optional    string    query    本次查询起始位置，默认值0
  --maxitems
    optional    string    query    本次查询最大返回的数据条数，最大值500，默认值100
  --runtime
    optional    string    query    模板执行运行时
```

## 请求示例

1. 执行 `hcloud FunctionGraph ListAppTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph ListAppTemplates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "marker": "value",
    "maxitems": "value",
    "runtime": "value"
  }
}
```

```bash
hcloud FunctionGraph ListAppTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  templates.[N].id
    string    模板id
  templates.[N].name
    string    模板名称
  templates.[N].runtime
    string    模板执行运行时
  templates.[N].category
    string    模板使用场景
  templates.[N].description
    string    模板描述
  templates.[N].image
    string    模板镜像文件（base64编码）
  next_marker
    integer    下次读取位置
  count
    integer    应用程序模板总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 11,
  "next_marker": 11,
  "templates": [
    {
      "category": "AI",
      "description": "AI Drawing",
      "id": "5351xxxx-xxxx-xxxx-xxxx-xxxxxxfa2d27",
      "image": "iVBORw0KGgxxxxxx",
      "name": "AI Drawing Stable-Diffusion",
      "runtime": "http"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
