# ListCloudConnectionRoutes

查询云连接路由条目列表。
分页查询使用的参数为marker、limit。marker和limit一起使用时才会生效，单独使用无效。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/ccaas/cloud-connection-routes`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID。
  --cloud_connection_id.[N]
    optional    array<string>    query    根据云连接的ID过滤列表。
  --id
    optional    string    query    根据id查询。
  --instance_id.[N]
    optional    array<string>    query    根据网络实例ID过滤云连接路由条目列表。
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    翻页信息，从上次API调用返回的翻页数据中获取，可填写前一页marker或者后一页marker，填入前一页previous_marker就向前翻页，后一页next_marker就向后翻页。 翻页过程中，查询条件不能修改，包括过滤条件、排序条件、limit。
  --region_id
    optional    string    query    根据Region ID过滤云连接路由条目列表。
```

## 请求示例

1. 执行 `hcloud CC ListCloudConnectionRoutes/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListCloudConnectionRoutes/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "cloud_connection_id.[N]": [
      "value1"
    ],
    "id": "value",
    "instance_id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "region_id": "value"
  }
}
```

```bash
hcloud CC ListCloudConnectionRoutes/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cloud_connection_routes": [
    {
      "cloud_connection_id": "XXX",
      "destination": "192.168.1.0/24",
      "domain_id": "XXX",
      "id": "XXX",
      "instance_id": "XXX",
      "project_id": "XXX",
      "region_id": "region-abc",
      "type": "vpc"
    }
  ],
  "page_info": {
    "current_count": 1,
    "previous_marker": "XXX"
  },
  "request_id": "844d75196c487081d2a32187ea9d3757"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
