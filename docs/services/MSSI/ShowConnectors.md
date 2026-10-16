# ShowConnectors

查询Connector列表

- 云服务：MSSI（MSSI）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/connectors`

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
  --category
    optional    string    query    连接器种类（连接器市场的tab分类）
  --name
    optional    string    query    CustomConnectors的名字
  --operation_type
    optional    string    query    operation条件过滤
  --scope
    optional    string    query    连接器分类:onboard：查询所有的上架的、custom：自己创建的连接器
```

## 请求示例

1. 执行 `hcloud MSSI ShowConnectors --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MSSI ShowConnectors --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "operation_type": "value",
    "scope": "value"
  }
}
```

```bash
hcloud MSSI ShowConnectors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  connectors.[N].action_count
    integer    执行动作数量
  connectors.[N].actions.[N].action_type
    object    执行动作的类型
  connectors.[N].actions.[N].category
    string    分类
  connectors.[N].actions.[N].connector_action_html
    string    -
  connectors.[N].actions.[N].connector_created_type
    string    -
  connectors.[N].actions.[N].connector_id
    string    自定义连接器ID
  connectors.[N].actions.[N].connector_version
    string    连接器版本
  connectors.[N].actions.[N].created_time
    string    创建时间
  connectors.[N].actions.[N].definition
    object    操作or触发器的详细定义
  connectors.[N].actions.[N].description
    string    描述
  connectors.[N].actions.[N].id
    string    执行动作ID
  connectors.[N].actions.[N].name
    string    执行动作名称
  connectors.[N].actions.[N].operation_id
    string    执行动作ID
  connectors.[N].actions.[N].swagger
    object    swagger文档
  connectors.[N].actions.[N].test_result
    string    最近一次测试结果
  connectors.[N].actions.[N].updated_time
    string    修改时间
  connectors.[N].actions.[N].visibility
    string    标记动作在流编排是否可见
  connectors.[N].auth_content
    object    安全认证配置内容
  connectors.[N].auth_id
    string    认证配置ID
  connectors.[N].category
    string    自定义连接器种类（连接器市场的tab分类）
  connectors.[N].created_time
    string    创建时间
  connectors.[N].description
    string    自定义连接器描述
  connectors.[N].favorite
    boolean    是否收藏
  connectors.[N].icon
    string    logo base64编码
  connectors.[N].id
    string    自定义连接器ID
  connectors.[N].name
    string    自定义连接器名称
  connectors.[N].need_auth
    boolean    是否需要验证
  connectors.[N].provider_name
    string    服务提供商
  connectors.[N].release_version
    string    发布版本
  connectors.[N].runtime_permissions.[N].action
    string    动作列表
  connectors.[N].runtime_permissions.[N].action_list.[N]
    array<string>    动作列表
  connectors.[N].runtime_permissions.[N].name
    string    权限名称
  connectors.[N].runtime_permissions.[N].permission_name
    string    权限名称
  connectors.[N].runtime_permissions.[N].permission_type
    string    权限类型
  connectors.[N].status
    string    状态(dev：草稿、released：已发布、onboard：已上架)
  connectors.[N].swagger
    object    swagger文档（只包含基本信息+认证信息）
  connectors.[N].swagger_version_id
    string    版本id
  connectors.[N].trigger_count
    integer    触发事件数量
  connectors.[N].triggers.[N].category
    string    分类
  connectors.[N].triggers.[N].connector_action_html
    string    -
  connectors.[N].triggers.[N].connector_created_type
    string    -
  connectors.[N].triggers.[N].connector_id
    string    自定义连接器ID
  connectors.[N].triggers.[N].connector_version
    string    连接器版本
  connectors.[N].triggers.[N].created_time
    string    创建时间
  connectors.[N].triggers.[N].definition
    object    操作or触发器的详细定义
  connectors.[N].triggers.[N].description
    string    描述
  connectors.[N].triggers.[N].id
    string    触发事件ID
  connectors.[N].triggers.[N].name
    string    执行动作名称
  connectors.[N].triggers.[N].operation_id
    string    执行动作ID
  connectors.[N].triggers.[N].swagger
    object    swagger文档
  connectors.[N].triggers.[N].test_result
    string    最近一次测试结果
  connectors.[N].triggers.[N].trigger_type
    object    触发事件的类型
  connectors.[N].triggers.[N].type
    string    类型
  connectors.[N].triggers.[N].updated_time
    string    修改时间
  connectors.[N].type
    string    自定义连接器类型
  connectors.[N].updated_time
    string    修改时间
  connectors.[N].version
    object    版本号
  count
    integer    连接器数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connectors": "[]",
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
