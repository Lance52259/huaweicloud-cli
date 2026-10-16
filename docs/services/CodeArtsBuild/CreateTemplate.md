# CreateTemplate

创建构建模板

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`POST /v1/template/create`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --name
    required    string    body    模板命名
  --template.steps.[N].module_id
    required    string    body    构建模块id
  --description
    optional    string    body    模板说明
  --parameters.[N].name
    optional    string    body    参数定义名，默认为hudson.model.StringParameterDefinition
  --parameters.[N].params.[N].limits.[N].disable
    optional    string    body    是否生效，默认为"0"，为生效状态
  --parameters.[N].params.[N].limits.[N].display_name
    optional    string    body    参数展示的名字
  --parameters.[N].params.[N].limits.[N].name
    optional    string    body    参数名字
  --parameters.[N].params.[N].name
    optional    string    body    参数字段名
  --parameters.[N].params.[N].value
    optional    string    body    参数字段值
  --template.steps.[N].enable
    optional    boolean    body    是否开启
  --template.steps.[N].name
    optional    string    body    构建模块名称
  --template.steps.[N].properties.{*}
    optional    object    body    具体的构建步骤
  --template.steps.[N].version
    optional    string    body    构建版本
  --tool_type
    optional    string    body    工具类型
```

## 请求示例

1. 执行 `hcloud CodeArtsBuild CreateTemplate --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild CreateTemplate --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "parameters": [
      {
        "name": "value",
        "params": [
          {
            "limits": [
              {
                "disable": "value",
                "display_name": "value",
                "name": "value"
              }
            ],
            "name": "value",
            "value": "value"
          }
        ]
      }
    ],
    "template": {
      "steps": [
        {
          "enable": true,
          "module_id": "value",
          "name": "value",
          "properties": {
            "{*}": "value"
          },
          "version": "value"
        }
      ]
    },
    "tool_type": "value"
  }
}
```

```bash
hcloud CodeArtsBuild CreateTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    任务运行结果
  result.uuid
    string    uuid
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": {
    "uuid": "77176fe3a02c4a49af822360760a607d"
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
