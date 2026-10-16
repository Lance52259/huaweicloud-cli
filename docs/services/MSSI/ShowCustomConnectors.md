# ShowCustomConnectors

查询CustomConnector列表

- 云服务：MSSI（MSSI）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/connectors/custom-connectors`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    每页显示的条目数量
  --offset
    required    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
  --name
    optional    string    query    CustomConnectors的名字
```

## 请求示例

```bash
hcloud MSSI ShowCustomConnectors --cli-profile=profileName --project_id=value --limit=1 --offset=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  connector_infos.[N].authContent.auth_config
    object    -
  connector_infos.[N].authContent.auth_dynamic
    object    -
  connector_infos.[N].authContent.auth_info.{*}
    string    -
  connector_infos.[N].authContent.auth_prop
    object    -
  connector_infos.[N].authContent.auth_type
    string    -
  connector_infos.[N].authContent.cdm_params_config
    object    -
  connector_infos.[N].authContent.host_config
    object    -
  connector_infos.[N].authId
    string    认证id
  connector_infos.[N].auth_type
    string    判断方式
  connector_infos.[N].category
    string    内置连接器查询
  connector_infos.[N].created_time
    string    创建时间
  connector_infos.[N].definitionRef
    string    连接器
  connector_infos.[N].description
    string    连接器描述
  connector_infos.[N].icon
    string    logo base64编码
  connector_infos.[N].id
    string    连接器ID
  connector_infos.[N].name
    string    连接器名称
  connector_infos.[N].needAuth
    boolean    是否需要验证
  connector_infos.[N].operations.[N]
    array<object>    视图数据
  connector_infos.[N].provider
    string    供应商
  connector_infos.[N].swagger
    string    swagger文档，大文本
  connector_infos.[N].triggers.[N]
    array<object>    操作json
  connector_infos.[N].type
    string    连接器类型
  connector_infos.[N].updated_time
    string    修改时间
  count
    integer    连接器数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connector_infos": "[]",
  "count": 50
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "500",
  "error_msg": "failed"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "500",
  "error_msg": "failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
