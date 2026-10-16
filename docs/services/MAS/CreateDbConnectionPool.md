# CreateDbConnectionPool

创建DB连接池

- 云服务：MAS（MAS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/monitors/{{monitor_id}}/db-connection-pool`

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
  --{*}.datasource.{*}.cloud
    optional    string    body    -
  --{*}.datasource.{*}.region
    optional    string    body    -
  --{*}.datasource.{*}.schema
    optional    string    body    -
  --{*}.datasource.{*}.server
    optional    string    body    -
  --{*}.router.nodes.{*}.azs
    optional    string    body    -
  --{*}.router.nodes.{*}.cloud
    optional    string    body    -
  --{*}.router.nodes.{*}.load_balance
    optional    string    body    -
  --{*}.router.nodes.{*}.master
    optional    string    body    -
  --{*}.router.nodes.{*}.region
    optional    string    body    -
  --{*}.router.nodes.{*}.slaves.[N]
    optional    array<string>    body    -
  --{*}.router.retry.{*}
    optional    string    body    -
  --{*}.router.route-algorithm
    optional    string    body    -
```

## 请求示例

1. 执行 `hcloud MAS CreateDbConnectionPool --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MAS CreateDbConnectionPool --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "{*}": {
      "datasource": {
        "{*}": {
          "cloud": "value",
          "region": "value",
          "schema": "value",
          "server": "value"
        }
      },
      "router": {
        "nodes": {
          "{*}": {
            "azs": "value",
            "cloud": "value",
            "load_balance": "value",
            "master": "value",
            "region": "value",
            "slaves": [
              {}
            ]
          }
        },
        "retry": {
          "{*}": "value"
        },
        "route-algorithm": "value"
      }
    }
  },
  "path": {
    "instance_id": "value",
    "monitor_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud MAS CreateDbConnectionPool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  {*}.datasource.{*}.cloud
    string    -
  {*}.datasource.{*}.region
    string    -
  {*}.datasource.{*}.schema
    string    -
  {*}.datasource.{*}.server
    string    -
  {*}.router.nodes.{*}.azs
    string    -
  {*}.router.nodes.{*}.cloud
    string    -
  {*}.router.nodes.{*}.load_balance
    string    -
  {*}.router.nodes.{*}.master
    string    -
  {*}.router.nodes.{*}.region
    string    -
  {*}.router.nodes.{*}.slaves.[N]
    array<string>    -
  {*}.router.retry.{*}
    string    -
  {*}.router.route-algorithm
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "{*}": {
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
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
