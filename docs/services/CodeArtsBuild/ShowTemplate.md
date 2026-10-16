# ShowTemplate

根据模板uuid查询特定模板

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`GET /v1/template/{{uuid}}/custom`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --uuid
    required    string    path    uuid
```

## 请求示例

```bash
hcloud CodeArtsBuild ShowTemplate --cli-profile=profileName --uuid=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.favourite
    boolean    是否收藏模板
  result.nick_name
    string    昵称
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
  result.template.actions
    object    构建步骤中的action。
  result.template.auto_update_sub_module
    boolean    是否自动更新子模块。
  result.template.image
    string    配置镜像地址。
  result.template.image_source
    string    配置镜像源的地址。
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
    "create_time": "2025-05-19T15:00:40.000+00:00",
    "description": "",
    "domain_id": "764f03980afc4e5c97a1a9a73c1d707a",
    "domain_name": "hwstaff_codeci_gray",
    "favourite": true,
    "i18n": {},
    "id": "1772",
    "intl_description": {},
    "name": "test-123",
    "nick_name": "gray1",
    "parameters": [
      {
        "name": "hudson.model.StringParameterDefinition",
        "params": [
          {
            "name": "name",
            "value": "codeBranch"
          },
          {
            "name": "type",
            "value": "normalparam"
          },
          {
            "name": "defaultValue",
            "value": "master"
          },
          {
            "name": "description",
            "value": "代码分支,系统预定义参数"
          },
          {
            "name": "deletion",
            "value": "false"
          },
          {
            "name": "defaults",
            "value": "true"
          },
          {
            "name": "staticVar",
            "value": "false"
          },
          {
            "name": "sensitiveVar",
            "value": "false"
          }
        ]
      }
    ],
    "public": true,
    "scope": "custom",
    "template": {
      "auto_update_sub_module": false,
      "image": false,
      "image_source": false,
      "steps": [
        {
          "enable": true,
          "module_id": "devcloud2018.codeci_action_20018.action",
          "name": "上传软件包到软件发布库",
          "properties": {},
          "version": null
        }
      ]
    },
    "tool_type": "",
    "type": "codeci",
    "user_id": "6d7a54d45bf44a0684a7a682f719ffd9",
    "user_name": "hwstaff_codeci_gray",
    "uuid": "f79b7d8a71b34bd8b3f2bb5fabf06f5c",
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
