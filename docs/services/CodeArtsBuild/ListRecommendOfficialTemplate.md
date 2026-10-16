# ListRecommendOfficialTemplate

获取官方推荐模板

- 云服务：CodeArtsBuild（CodeArtsBuild）
- 接口版本：v3
- 请求方式：`POST /v1/template/recommend`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --branch
    required    string    body    代码仓分支名称你
  --git_url
    required    string    body    代码仓地址
  --tags
    optional    string    body    代码仓TAG
```

## 请求示例

```bash
hcloud CodeArtsBuild ListRecommendOfficialTemplate --cli-profile=profileName --branch=value --git_url=value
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
    "items": [],
    "total_size": 0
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
