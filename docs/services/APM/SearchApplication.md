# SearchApplication

对指定区域下的组件和环境及其探针情况进行搜索。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/apm-service/app-mgr/search`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud APM SearchApplication --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM SearchApplication --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "business_id": 0,
    "keyword": "string",
    "page": 0,
    "page_size": 0,
    "region": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud APM SearchApplication --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
