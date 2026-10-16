# ListApplicationDeployments

查询应用部署列表，支持分页查询和条件过滤。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v3.0/applications/{{application_id}}/deployments`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言信息。
  --application_id
    required    string    path    应用ID。
  --id
    optional    string    query    应用部署ID，支持模糊查询。
  --limit
    optional    string    query    分页查询，每页查询数据条数的最大值，1~50 ，默认值：10。
  --name
    optional    string    query    应用部署名称，支持模糊查询。
  --start
    optional    string    query    起始分页，默认值为0。
  --status
    optional    string    query    应用部署状态，仅支持精确查询，合法取值：INIT, DEPLOYING, FINISHED, STOPPING, STOPPED, ABNORMAL
  --time_zone
    optional    string    query    当前用户的时区。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListApplicationDeployments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListApplicationDeployments --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "application_id": "value"
  },
  "query": {
    "id": "value",
    "limit": "value",
    "name": "value",
    "start": "value",
    "status": "value",
    "time_zone": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListApplicationDeployments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "actual_total": 1,
  "deployments": [
    {
      "app_id": "8DD7A8D55BE137A6974F5781617B514E",
      "create_at": "1587197508808",
      "description": "",
      "graph_content": null,
      "id": "70a18212-d387-4787-99dc-425e0ee74c16",
      "input_params": null,
      "latest_execute_info": {
        "end_at": null,
        "executor": null,
        "start_at": null,
        "status": "INIT"
      },
      "name": "test-dep1",
      "output_params": null,
      "update_at": "1587197508808",
      "user_id": "a7c309286c514e32807aa03ade688151"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
