# ShowServerStatus

该 API 用于查询服务器概览、服务器开机状态和服务器运行状态

- 云服务：CloudDC（CloudDC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/physicalservers/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CloudDC ShowServerStatus --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  server_status.total.count
    integer    数量
  server_status.total.dc_stats.{*}
    integer    数据中心名称对应数量映射
  server_status.ok.count
    integer    数量
  server_status.ok.dc_stats.{*}
    integer    数据中心名称对应数量映射
  server_status.warning.count
    integer    数量
  server_status.warning.dc_stats.{*}
    integer    数据中心名称对应数量映射
  server_status.unknown.count
    integer    数量
  server_status.unknown.dc_stats.{*}
    integer    数据中心名称对应数量映射
  server_status.critical.count
    integer    数量
  server_status.critical.dc_stats.{*}
    integer    数据中心名称对应数量映射
  server_status.health.count
    integer    数量
  server_status.health.dc_stats.{*}
    integer    数据中心名称对应数量映射
  server_status.unHealth.count
    integer    数量
  server_status.unHealth.dc_stats.{*}
    integer    数据中心名称对应数量映射
  server_status.isolation.count
    integer    数量
  server_status.isolation.dc_stats.{*}
    integer    数据中心名称对应数量映射
  server_power_status.on
    integer    开机状态的数量
  server_power_status.off
    integer    关机状态的数量
  server_power_status.unknown
    integer    未知状态的数量
  server_manage_state
    object    **参数解释**：
    服务器的生命周期状态及对应的数量
    **约束限制**：
    格式为key: value
    state(生命周期状态): count(当前生命周期状态的服务器数量)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "server_manage_state": {},
  "server_power_status": {
    "off": 0,
    "on": 0,
    "unknown": 0
  },
  "server_status": {
    "critical": {
      "count": 0,
      "dc_stats": {
        "{*}": 0
      }
    },
    "health": {
      "count": 0,
      "dc_stats": {
        "{*}": 0
      }
    },
    "isolation": {
      "count": 0,
      "dc_stats": {
        "{*}": 0
      }
    },
    "ok": {
      "count": 0,
      "dc_stats": {
        "{*}": 0
      }
    },
    "total": {
      "count": 0,
      "dc_stats": {
        "{*}": 0
      }
    },
    "unHealth": {
      "count": 0,
      "dc_stats": {
        "{*}": 0
      }
    },
    "unknown": {
      "count": 0,
      "dc_stats": {
        "{*}": 0
      }
    },
    "warning": {
      "count": 0,
      "dc_stats": {
        "{*}": 0
      }
    }
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
