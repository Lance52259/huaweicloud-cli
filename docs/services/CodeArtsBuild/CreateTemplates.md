# CreateTemplates

创建构建模板

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`POST /v3/templates/create`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsBuild CreateTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsBuild CreateTemplates --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "This is a description",
    "name": "example_name",
    "parameters": [
      {
        "name": "hudson.model.StringParameterDefinition",
        "params": [
          {
            "limits": [
              {
                "disable": "string",
                "display_name": "string",
                "name": "string"
              }
            ],
            "name": "name",
            "value": "codeBranch"
          }
        ]
      }
    ],
    "template": {
      "steps": [
        {
          "enable": true,
          "module_id": "devcloud2018.codeci_action_20043.action",
          "name": "Maven构建",
          "properties": {
            "{*}": "value"
          },
          "version": 20231001.6
        }
      ]
    },
    "tool_type": "example_tool_type"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsBuild CreateTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.favourite
    boolean    是否收藏模板
  result.id
    string    数据库中id
  result.uuid
    string    uuid
  result.template.steps.[N].properties.{*}
    object    具体的构建步骤
  result.template.steps.[N].module_id
    string    构建模块id
  result.template.steps.[N].name
    string    构建模块名称
  result.template.steps.[N].version
    string    构建版本
  result.template.steps.[N].enable
    boolean    是否开启
  result.type
    string    模板类别
  result.public
    boolean    模板是否公开
  result.name
    string    模板命名
  result.create_time
    string    创建时间
  result.domain_id
    string    domainId
  result.weight
    number    权重
  result.user_id
    string    用户id
  result.user_name
    string    用户名
  result.domain_name
    string    domain名字
  result.scope
    string    模板范围，自定义模板默认为custom
  result.description
    string    模板说明
  result.tool_type
    string    构建工具类型，yaml构建还是action构建
  result.intl_description
    object    intl说明
  result.parameters.[N].name
    string    参数定义名，默认为hudson.model.StringParameterDefinition
  result.parameters.[N].params.[N].name
    string    参数字段名
  result.parameters.[N].params.[N].value
    string    参数字段值
  result.parameters.[N].params.[N].limits.[N].disable
    string    是否生效，默认为"0"，为生效状态
  result.parameters.[N].params.[N].limits.[N].display_name
    string    参数展示的名字
  result.parameters.[N].params.[N].limits.[N].name
    string    参数名字
  result.i18n
    object    i18n
  error
    string    返回错误信息
  status
    string    返回状态信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": null,
  "result": {
    "create_time": "2023-11-25T08:39:42.098+00:00",
    "description": "123",
    "domain_id": "60021bab32fd450aa2cb89226f425e06",
    "domain_name": "devcloud_codeci_z00485259_02",
    "favourite": false,
    "i18n": {},
    "id": "6561b2ced7a6751941fdc8cd",
    "intl_description": {},
    "name": "oych_test_temp_ladadad12122313",
    "parameters": [
      {
        "name": "hudson.model.StringParameterDefinition",
        "params": [
          {
            "limits": null,
            "name": "name",
            "value": "codeBranch"
          },
          {
            "limits": null,
            "name": "type",
            "value": "normalparam"
          },
          {
            "limits": null,
            "name": "defaultValue",
            "value": "master"
          },
          {
            "limits": null,
            "name": "description",
            "value": "代码分支,系统预定义参数"
          },
          {
            "limits": null,
            "name": "deletion",
            "value": "false"
          },
          {
            "limits": null,
            "name": "defaults",
            "value": "true"
          },
          {
            "limits": null,
            "name": "staticVar",
            "value": "false"
          },
          {
            "limits": null,
            "name": "sensitiveVar",
            "value": "false"
          }
        ]
      }
    ],
    "public": true,
    "scope": "custom",
    "template": {
      "steps": null
    },
    "type": "codeci",
    "user_id": "ae22fd035f354cfa8d82a3f1c8940446",
    "user_name": "devcloud_codeci_z00485259_02",
    "uuid": "2d9031c079624376824fe1e2731615dc",
    "weight": 0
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
