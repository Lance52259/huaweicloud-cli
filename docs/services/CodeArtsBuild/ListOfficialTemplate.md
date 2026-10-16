# ListOfficialTemplate

查询官方模版

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/template/officialtemplates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --name
    optional    string    query    检索的模板的名字模糊查询
  --page
    optional    string    query    分页页码， 表示从此页开始查询
  --page_size
    optional    string    query    每页显示的条目数量，page_size小于等于100
```

## 请求示例

```bash
hcloud CodeArtsBuild ListOfficialTemplate --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.total_size
    number    总数
  result.items.[N].language
    string    模版支持的语言
  result.items.[N].favourite
    boolean    是否收藏模板
  result.items.[N].uuid
    string    uuid
  result.items.[N].type
    string    模板类别
  result.items.[N].name
    string    模板命名
  result.items.[N].weight
    number    权重
  result.items.[N].scope
    string    模板范围，自定义模板默认为：custom,官方模版为：official
  result.items.[N].description
    string    模板说明
  result.items.[N].nick_name
    string    昵称
  result.items.[N].public
    boolean    模板是否公开
  result.items.[N].tool_type
    string    构建工具类型，mono、npm、maven等
  result.items.[N].template.steps.[N].properties.{*}
    object    具体的构建步骤
  result.items.[N].template.steps.[N].module_id
    string    构建模块id
  result.items.[N].template.steps.[N].name
    string    构建模块名称
  result.items.[N].template.steps.[N].version
    string    构建版本
  result.items.[N].template.steps.[N].enable
    boolean    是否开启
  result.items.[N].parameters.[N].name
    string    参数定义名，默认为hudson.model.StringParameterDefinition
  result.items.[N].parameters.[N].params.[N].name
    string    参数字段名
  result.items.[N].parameters.[N].params.[N].value
    string    参数字段值
  result.items.[N].parameters.[N].params.[N].limits.[N].disable
    string    是否生效，默认为"0"，为生效状态
  result.items.[N].parameters.[N].params.[N].limits.[N].display_name
    string    参数展示的名字
  result.items.[N].parameters.[N].params.[N].limits.[N].name
    string    参数名字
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
    "items": [
      {
        "description": "123",
        "favourite": false,
        "name": "oych_test_temp_ladadad12122313",
        "nick_name": "021",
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
                "value": "Code branch, predefined parameters"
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
        "uuid": "2d9031c079624376824fe1e2731615dc",
        "weight": 0
      },
      {
        "description": "oych_test_sdk_template",
        "favourite": false,
        "name": "oych_test_sdk_template",
        "nick_name": "021",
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
                "value": "Code branch, predefined parameters"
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
        "uuid": "e6e1ac0c94254534bd6c952f201d621d",
        "weight": 0
      }
    ],
    "total_size": 41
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
