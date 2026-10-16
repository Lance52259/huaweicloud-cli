# ListAllServices

查询服务信息

curl调用示例:
```
curl -i -H "Content-Type: application/json" -H "Accept: application/json" -H "X-Auth-Token: xxxxxxx" -X GET "https://{endpoint}/silvan/rest/v1.0/services?page=1&size=10"
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /silvan/rest/v1.0/services`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --page
    optional    integer    query    分页查询时的页数，参数范围1-999。
  --size
    optional    integer    query    分页查询时每页数据条数,0-99,为0时默认查全量
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListAllServices --cli-profile=profileName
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
      "connect_timeout": 0,
      "context_path": "/kkk",
      "create_time": 1548372697015,
      "host": null,
      "id": "43728bfa-8588-4598-90fa-f2e1b794c1d7",
      "name": "ooo1",
      "path": null,
      "port": 0,
      "protocol": null,
      "read_timeout": 0,
      "retries": 0,
      "update_time": 1548372697015,
      "write_timeout": 0
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
