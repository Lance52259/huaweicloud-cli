# SearchApplication

对指定区域下的组件和环境及其探针情况进行搜索。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/apm-service/app-mgr/search`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --business_id
    required    integer    body    应用id。
  --page
    required    integer    body    页码。
  --region
    required    string    body    区域名称。
  --keyword
    optional    string    body    关键字。
  --page_size
    optional    integer    body    每页条数。
```

## 请求示例

1. 执行 `hcloud APM SearchApplication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM SearchApplication --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "business_id": 1,
    "keyword": "value",
    "page": 1,
    "page_size": 1,
    "region": "value"
  }
}
```

```bash
hcloud APM SearchApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  app_info_list.[N].env_name
    string    环境名称。
  app_info_list.[N].env_id
    integer    环境id。
  app_info_list.[N].app_name
    string    组件名称。
  app_info_list.[N].app_id
    integer    组件id。
  app_info_list.[N].online_count
    integer    在线探针数。
  app_info_list.[N].disable_count
    integer    手动停止探针数。
  app_info_list.[N].offline_count
    integer    离线探针数。
  app_total_count
    integer    组件总数目。
  app_info_map.{*}.env_name
    string    环境名称。
  app_info_map.{*}.env_id
    integer    环境id。
  app_info_map.{*}.app_name
    string    组件名称。
  app_info_map.{*}.app_id
    integer    组件id。
  app_info_map.{*}.online_count
    integer    在线探针数。
  app_info_map.{*}.disable_count
    integer    手动停止探针数。
  app_info_map.{*}.offline_count
    integer    离线探针数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_info_list": [
    {
      "app_id": 2,
      "app_name": "application_name",
      "disable_count": 1,
      "env_id": 1,
      "env_name": "beta",
      "offline_count": 1,
      "online_count": 2
    }
  ],
  "app_info_map": {
    "additionalProp1": {
      "app_id": 0,
      "app_name": "string",
      "disable_count": 0,
      "env_id": 0,
      "env_name": "string",
      "offline_count": 0,
      "online_count": 0
    },
    "additionalProp2": {
      "app_id": 0,
      "app_name": "string",
      "disable_count": 0,
      "env_id": 0,
      "env_name": "string",
      "offline_count": 0,
      "online_count": 0
    },
    "additionalProp3": {
      "app_id": 0,
      "app_name": "string",
      "disable_count": 0,
      "env_id": 0,
      "env_name": "string",
      "offline_count": 0,
      "online_count": 0
    }
  },
  "app_total_count": 4
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
