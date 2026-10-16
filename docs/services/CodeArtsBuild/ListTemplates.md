# ListTemplates

查询构建模板

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v3/templates/query`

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
hcloud CodeArtsBuild ListTemplates --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.total_size
    integer    返回模板数量
  result.items.[N].favourite
    boolean    是否收藏模板
  result.items.[N].nick_name
    string    昵称
  result.items.[N].id
    string    数据库中id
  result.items.[N].uuid
    string    uuid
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
  result.items.[N].template.actions
    object    构建步骤中的action。
  result.items.[N].template.auto_update_sub_module
    boolean    是否自动更新子模块。
  result.items.[N].template.image
    string    配置镜像地址。
  result.items.[N].template.image_source
    string    配置镜像源的地址。
  result.items.[N].type
    string    模板类别
  result.items.[N].public
    boolean    模板是否公开
  result.items.[N].name
    string    模板命名
  result.items.[N].create_time
    string    创建时间
  result.items.[N].domain_id
    string    domainId
  result.items.[N].weight
    number    权重
  result.items.[N].user_id
    string    用户id
  result.items.[N].user_name
    string    用户名
  result.items.[N].domain_name
    string    domain名字
  result.items.[N].scope
    string    模板范围，自定义模板默认为custom
  result.items.[N].description
    string    模板说明
  result.items.[N].tool_type
    string    构建工具类型，yaml构建还是action构建
  result.items.[N].intl_description
    object    intl说明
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
  result.items.[N].i18n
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
    "items": [
      {
        "create_time": "2023-11-25T08:39:42.098+00:00",
        "description": "123",
        "domain_id": "60021bab32fd450aa2cb89226f425e06",
        "domain_name": "devcloud_codeci_z00485259_02",
        "favourite": false,
        "i18n": {},
        "id": "6561b2ced7a6751941fdc8cd",
        "intl_description": {},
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
      {
        "create_time": "2023-11-16T03:57:21.333+00:00",
        "description": "oych_test_sdk_template",
        "domain_id": "60021bab32fd450aa2cb89226f425e06",
        "domain_name": "devcloud_codeci_z00485259_02",
        "favourite": false,
        "i18n": {},
        "id": "655593217c95e62ccee22799",
        "intl_description": {},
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
        "uuid": "e6e1ac0c94254534bd6c952f201d621d",
        "weight": 0
      }
    ],
    "total_size": 172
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
