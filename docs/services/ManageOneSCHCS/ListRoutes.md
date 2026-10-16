# ListRoutes

查询路由信息

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -X GET "https://{endpoint}/silvan/rest/v1.0/routes?page=1&size=10"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /silvan/rest/v1.0/routes`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --page
    optional    integer    query    分页查询时的页数，参数范围1~1000。
  --service_id
    optional    string    query    服务id。
  --size
    optional    integer    query    分页查询时每页数据条数，参数范围0~100。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListRoutes --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "createTime": 1550954021970,
      "hosts": [],
      "id": "94615b7b-f492-447b-9836-bbd1b5eee3ad",
      "methods": [],
      "paths": [
        "/mocoswebsite"
      ],
      "preserve_host": false,
      "protocols": [
        "https",
        "http"
      ],
      "regex_priority": 0,
      "service": {
        "id": "ada7caaf-f635-4190-8628-66b449e36ec4"
      },
      "strip_path": false,
      "updateTime": 1550954021970
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
