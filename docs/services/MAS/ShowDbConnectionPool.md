# ShowDbConnectionPool

查询DB连接池

- 云服务：MAS（MAS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/monitors/{{monitor_id}}/db-connection-pool`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    -
  --monitor_id
    required    string    path    monitor_id
  --db
    optional    string    query    db
```

## 请求示例

```bash
hcloud MAS ShowDbConnectionPool --cli-profile=profileName --project_id=value --instance_id=value --monitor_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  datasource.{*}.cloud
    string    -
  datasource.{*}.region
    string    -
  datasource.{*}.schema
    string    -
  datasource.{*}.server
    string    -
  router.nodes.{*}.azs
    string    -
  router.nodes.{*}.cloud
    string    -
  router.nodes.{*}.load_balance
    string    -
  router.nodes.{*}.master
    string    -
  router.nodes.{*}.region
    string    -
  router.nodes.{*}.slaves.[N]
    array<string>    -
  router.retry.{*}
    string    -
  router.route-algorithm
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datasource": {
    "{*}": {
      "cloud": "string",
      "region": "string",
      "schema": "string",
      "server": "string"
    }
  },
  "router": {
    "nodes": {
      "{*}": {
        "azs": "string",
        "cloud": "string",
        "load_balance": "string",
        "master": "string",
        "region": "string",
        "slaves": [
          "string"
        ]
      }
    },
    "retry": {
      "{*}": "string"
    },
    "route-algorithm": "string"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
