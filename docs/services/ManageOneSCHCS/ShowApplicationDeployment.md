# ShowApplicationDeployment

查询应用部署详情。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v3.0/applications/{{application_id}}/deployments/{{id}}`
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
    required    string    path    应用部署ID。
  --time_zone
    optional    string    query    当前用户的时区。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ShowApplicationDeployment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ShowApplicationDeployment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "application_id": "value",
    "id": "value"
  },
  "query": {
    "time_zone": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ShowApplicationDeployment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "8DD7A8D55BE137A6974F5781617B514E",
  "create_at": "1587197508808",
  "description": "",
  "graph_content": "{\"graph_info\":[{\"type\":\"standard.CircleStart\",\"position\":{\"x\":190,\"y\":220},\"id\":1,\"text\":\"开始\"},{\"type\":\"standard.CircleEnd\",\"position\":{\"x\":800,\"y\":220},\"id\":2,\"text\":\"结束\"},{\"type\":\"CustomLink\",\"source\":{\"id\":1,\"direction\":\"right\"},\"target\":{\"id\":\"c7013241-755a-47de-96dd-2d76bd11a09d\",\"direction\":\"\"}},{\"type\":\"CustomLink\",\"source\":{\"id\":\"c7013241-755a-47de-96dd-2d76bd11a09d\",\"direction\":\"top\"},\"target\":{\"id\":2,\"direction\":\"\"},\"status\":\"success\"},{\"type\":\"standard.Circle\",\"position\":{\"x\":469,\"y\":231},\"id\":\"c7013241-755a-47de-96dd-2d76bd11a09d\",\"taskCode\":\"task0\",\"text\":\"执行命令-2919\"}],\"flow_info\":{\"task0\":{\"name\":\"执行命令-2919\",\"id\":\"c7013241-755a-47de-96dd-2d76bd11a09d\",\"success\":[],\"error\":[],\"target\":{\"source_type\":\"ecs\",\"value\":[{\"id\":\"3B3BCB9AA9113E84840459142DF68C3D\",\"name\":\"ecs-chenyanjia-0414-0001\"}]},\"module_id\":\"9DC8C506120733A4AC72D8854E2208D7\",\"module_name\":\"模块1\",\"type\":\"implement\",\"executive_user\":null,\"script\":{\"script_language\":\"python\",\"script_content\":\"print(\\\"start\\\")\"},\"input_params\":[],\"output_params\":[]}}}",
  "id": "70a18212-d387-4787-99dc-425e0ee74c16",
  "input_params": "[]",
  "latest_execute_info": {
    "end_at": null,
    "executor": null,
    "start_at": null,
    "status": "INIT"
  },
  "name": "test-dep1",
  "output_params": "[]",
  "update_at": "1587197508808",
  "user_id": "a7c309286c514e32807aa03ade688151"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
