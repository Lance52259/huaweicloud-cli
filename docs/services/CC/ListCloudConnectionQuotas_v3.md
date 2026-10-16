# ListCloudConnectionQuotas

查询云连接配额。

- 云服务：CC（CC）
- 接口版本：v3
- 请求方式：`GET /v3/{{domain_id}}/ccaas/quotas`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    账号ID。
  --cloud_connection_id
    optional    string    query    云连接ID。当查询cloud_connection_region、cloud_connection_route、region_network_instance三种类型的配额时需要填写此参数。
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    翻页信息，从上次API调用返回的翻页数据中获取，可填写前一页marker或者后一页marker，填入前一页previous_marker就向前翻页，后一页next_marker就向后翻页。 翻页过程中，查询条件不能修改，包括过滤条件、排序条件、limit。
  --quota_type
    optional    string    query    配额类型：
    - cloud_connection: 可加载的云连接实例数
    - cloud_connection_region: 某云连接实例下可加载的Region数
    - cloud_connection_route: 某云连接实例下可加载的路由数
    - region_network_instance: 某云连接实例下某个Region下可加载的网络实例数
  --region_id
    optional    string    query    区域ID。当查询region_network_instance类型的配额时需要填写此参数。
```

## 请求示例

1. 执行 `hcloud CC ListCloudConnectionQuotas/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CC ListCloudConnectionQuotas/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "cloud_connection_id": "value",
    "limit": 1,
    "marker": "value",
    "quota_type": "value",
    "region_id": "value"
  }
}
```

```bash
hcloud CC ListCloudConnectionQuotas/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "quotas": [
    {
      "domain_id": "XXX",
      "quota_number": 6,
      "quota_type": "cloud_connection",
      "quota_used": 3
    }
  ],
  "request_id": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
