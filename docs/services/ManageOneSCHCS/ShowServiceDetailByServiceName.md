# ShowServiceDetailByServiceName

查询服务详情

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -X GET "https://{endpoint}/silvan/rest/v1.0/services/vpn"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /silvan/rest/v1.0/services/{{service_name}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --service_name
    required    string    path    服务名称。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ShowServiceDetailByServiceName --cli-profile=profileName --service_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connect_timeout": 60000,
  "context_path": "/aaa",
  "create_time": 1550928712664,
  "host": null,
  "id": "31faf634-6ba0-440d-b07a-13ba4cb79205",
  "name": "aaa",
  "path": null,
  "port": 0,
  "protocol": null,
  "read_timeout": 60000,
  "retries": 0,
  "update_time": 1550928712664,
  "write_timeout": 60000
}
```

## 常见错误码

该云服务暂无内置错误码数据。
