# ListAddedToAppResources

查询可添加到应用的所有资源。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v3.0/applications/basic-resource`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resource_type
    required    string    query    资源类型（具体值请在这个接口查询：/rest/application/v3.0/application-configs）。
  --app_id
    optional    string    query    应用ID（长度32）。
  --filter
    optional    string    query    过滤参数（格式为：{"name":"123", "id":123"}，并且需要url加密）。
  --limit
    optional    string    query    分页查询，每页查询数据条数的最大值，1~100 ，默认值：10。
  --project_id
    optional    string    query    资源空间 ID。
  --start
    optional    string    query    起始分页，默认值为0。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListAddedToAppResources --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListAddedToAppResources --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "app_id": "value",
    "filter": "value",
    "limit": "value",
    "project_id": "value",
    "resource_type": "value",
    "start": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListAddedToAppResources --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources": [
    {
      "id": "64f74bf0-486c-4bfb-9f4a-71992addfcf1",
      "name": "resourceName",
      "service_id": "ecs"
    }
  ],
  "total": 10
}
```
### 错误响应示例（HTTP 400）

```json
{
  "msg": "错误原因"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
