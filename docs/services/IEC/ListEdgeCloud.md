# ListEdgeCloud

查询边缘业务列表。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/edgeclouds`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --id
    optional    string    query    边缘业务ID。
  --limit
    optional    integer    query    查询返回边缘业务列表当前页面的数量。
    取值范围：0~1000。
  --name
    optional    string    query    边缘业务名称。
  --offset
    optional    integer    query    偏移量。
    当前偏移量，默认为0。
```

## 请求示例

1. 执行 `hcloud IEC ListEdgeCloud --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC ListEdgeCloud --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

```bash
hcloud IEC ListEdgeCloud --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    边缘业务数量。
  edgeclouds.[N].id
    string    边缘业务ID。
  edgeclouds.[N].name
    string    边缘业务名称。
    取值范围：只能由中文字符、大小写英文字母、数字及中划线、下划线组成，且长度为[1-32]个字符。
  edgeclouds.[N].description
    string    边缘业务描述。最大支持255字节。
  edgeclouds.[N].coverage.coverage_policy
    string    区域调度策略，只支持centralize/discrete。
    
    - centralize：代表城市集中策略，指定该策略，边缘业务创建时会保证将所有实例都发放在同一个站点。
    - discrete：代表城市分散，指定该策略，边缘业务创建时，尽量保证所有实例都分散发放在不同站点。
  edgeclouds.[N].coverage.coverage_level
    string    区域分布层级，只支持area/prov/city/site。
    
    - area:大区，用户的资源会在指定大区下发放。
    - prov:省份，用户的资源会在指定省份下发放。
    - city:城市，用户的资源会在指定城市下发放。
    - site:站点级别。
    
    约束：
    
    站点层级，coverage_policy上仅支持'centralize'，coverage_sites中'site'字段仅支持使用ID(站点ID，通过“查询边缘站点列表”获取)，不支持name。
  edgeclouds.[N].coverage.coverage_sites.[N].site
    string    站点名称。
    具体信息可通过调用“查询边缘站点列表”来查询(注意：本字段区分大小写)。
  edgeclouds.[N].coverage.coverage_sites.[N].demands.[N].demand_count
    integer    站点需要发放的资源(组)总数。 
    > 实际发放实例数量为count*demand_count。
  edgeclouds.[N].coverage.coverage_sites.[N].demands.[N].pool_id
    string    线路ID。
    多线路场景下，将在该线路下创建弹性公网IP。
    > 覆盖规则为省级/大区时不支持指定线路ID创建边缘业务。
  edgeclouds.[N].coverage.coverage_sites.[N].demands.[N].pool_id_v6
    string    指定IPv6线路，使用该线路下的子网分配IPv6端口。
    如果该线路下没有关联启用IPv6的子网，则创建新的子网。
  edgeclouds.[N].coverage.coverage_sites.[N].demands.[N].ipv6_bandwidth_enable
    boolean    使用IPv6带宽。
    边缘实例是否开启IPv6公网访问能力。如果该IPv6线路下没有带宽，则创建新的带宽。
  edgeclouds.[N].coverage.coverage_sites.[N].i18n_site
    string    覆盖区域的国际化信息。
  edgeclouds.[N].failed_num
    integer    创建失败的虚拟机
  edgeclouds.[N].status
    string    边缘业务状态，现存状态有：
    - creating/scheduling/updating：部署中
    - inService：运行中
    - failed：创建失败
    - deleting：删除中
    - delFailed：删除失败
  edgeclouds.[N].success_num
    integer    成功创建的虚拟机
  edgeclouds.[N].edge_regions
    integer    边缘业务支持的边缘区域数目。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "edgeclouds": [
    {
      "coverage": {
        "coverage_level": "city",
        "coverage_policy": "centralize",
        "coverage_sites": [
          {
            "demands": [
              {
                "demand_count": 1
              }
            ],
            "i18n_site": "西安市",
            "site": "xi'an"
          }
        ]
      },
      "edge_regions": 1,
      "failed_num": 1,
      "id": "27101e92-49a7-11eb-8a8a-fa1640495574",
      "name": "edgecloud1",
      "status": "failed",
      "success_num": 0
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
