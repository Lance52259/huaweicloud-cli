# CreateDbConnectionPool

创建DB连接池

- 云服务：MAS（MAS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/monitors/{{monitor_id}}/db-connection-pool`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud MAS CreateDbConnectionPool --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud MAS CreateDbConnectionPool --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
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
              {}
            ]
          }
        },
        "retry": {
          "{*}": "value"
        },
        "route-algorithm": "string"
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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud MAS CreateDbConnectionPool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
