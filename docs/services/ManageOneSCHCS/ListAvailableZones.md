# ListAvailableZones

查询资源池中的可用分区列表。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/orchestration/v3.0/fcserviceaccess/available-zones`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --cloud_infra_id
    optional    string    query    云资源池ID。
  --limit
    optional    string    query    分页查询参数，单页数据的个数。
  --name
    optional    string    query    可用分区名称，支持通过可用分区名称进行模糊搜索，可选。
  --start
    optional    string    query    分页查询参数，页数的开始。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListAvailableZones --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListAvailableZones --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "cloud_infra_id": "value",
    "limit": "value",
    "name": "value",
    "start": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListAvailableZones --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "available_zones": [
    {
      "az_id": "3B2796AB138C3F818902A7755E438382",
      "cloud_infra_id": "FC_fc-te-1_",
      "extend_param": null,
      "has_clusters": true,
      "name": "az01",
      "status": "normal",
      "type": "FC"
    },
    {
      "az_id": "7E4DB7FEDF46321093CB39CA90CE4AA2",
      "cloud_infra_id": "FC_fc-te-1_",
      "extend_param": null,
      "has_clusters": true,
      "name": "az02",
      "status": "normal",
      "type": "FC"
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
