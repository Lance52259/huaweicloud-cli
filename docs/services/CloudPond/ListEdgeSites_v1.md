# ListEdgeSites

查询边缘小站列表。

- 云服务：CloudPond（CloudPond）
- 接口版本：v1
- 请求方式：`GET /v1/{{domain_id}}/edge-sites`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    path中租户的账号ID
  --availability_zone_id.[N]
    optional    array<string>    query    根据边缘可用区ID查询
  --enterprise_project_id.[N]
    optional    array<string>    query    企业项目ID。可以使用该字段过滤某个企业项目下的边缘小站。
    最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。“0”表示默认企业项目。
    若需要查询当前用户所有企业项目绑定的边缘小站，请传参all_granted_eps。
    不传则查询全部。
  --id.[N]
    optional    array<string>    query    根据边缘小站ID查询，支持排序
  --limit
    optional    integer    query    每页的数量
  --marker
    optional    string    query    分页标识
  --name.[N]
    optional    array<string>    query    根据边缘小站名称查询（精确），支持排序
  --sort_dir.[N]
    optional    array<string>    query    排序方向，取值范围：
    - desc：降序
    - acs：升序
  --sort_key.[N]
    optional    array<string>    query    排序字段
  --status.[N]
    optional    array<string>    query    根据边缘小站部署状态查询
```

## 请求示例

1. 执行 `hcloud CloudPond ListEdgeSites/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudPond ListEdgeSites/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "availability_zone_id.[N]": [
      "value1"
    ],
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name.[N]": [
      "value1"
    ],
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ],
    "status.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud CloudPond ListEdgeSites/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "edge_sites": [
    {
      "availability_zone_id": null,
      "created_at": "2022-04-15T07:59:20.641Z",
      "description": "测试站点：位于安徽",
      "domain_id": "2b76febbe5d34eac85d26435c1f15809",
      "id": "cc89b1e5-521d-4a85-be83-e6f7217fc63e",
      "location": {
        "address": "安徽省 合肥市 瑶海区",
        "city": "合肥市",
        "condition": {
          "environment": 0,
          "installation": "SUPPORT",
          "space": 0,
          "transport": 0
        },
        "description": "站点场地信息",
        "district": "瑶海区",
        "province": "安徽省",
        "zone_code": "CN"
      },
      "name": "测试站点",
      "project_id": "060576838600d5762f2dc000470eb164",
      "region_id": "cn-north-4",
      "status": "initial",
      "updated_at": null
    }
  ],
  "page_info": {
    "current_count": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
