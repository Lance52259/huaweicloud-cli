# ListRules

查询规则

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/link/instances/{{instance_id}}/rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --app_id
    optional    string    query    应用ID
  --limit
    optional    integer    query    每页显示条目数量，最大数量999，超过999后只返回999
  --name
    optional    string    query    规则名称
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0
```

## 请求示例

1. 执行 `hcloud ROMA ListRules --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListRules --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "app_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud ROMA ListRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  size
    integer    本次返回数量
  items.[N].permissions.[N]
    array<string>    权限
  items.[N].rule_id
    integer    规则ID
  items.[N].name
    string    规则名称，支持英文大小写，数字，下划线和中划线,长度1-64
  items.[N].app_id
    string    应用ID
  items.[N].app_name
    string    应用名称
  items.[N].description
    string    描述
  items.[N].status
    integer    规则状态 0-启用 1-停用
  items.[N].data_parsing_status
    integer    数据解析状态，ENABLE时data_parsing必填 0-启用 1-停用
  items.[N].sql_field
    string    SQL查询字段
  items.[N].sql_where
    string    SQL查询条件
  items.[N].rule_express
    string    完整的规则表达式
  items.[N].created_user.user_id
    string    用户ID
  items.[N].created_user.user_name
    string    用户名
  items.[N].last_updated_user.user_id
    string    用户ID
  items.[N].last_updated_user.user_name
    string    用户名
  items.[N].created_datetime
    integer    创建时间，timestamp(ms)，使用UTC时区
  items.[N].last_updated_datetime
    integer    最后修改时间，timestamp(ms)，使用UTC时区
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
