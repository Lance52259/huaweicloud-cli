# ListSites

查询边缘站点列表。

- 边缘站点：靠近终端应用的位置，基于一个或多个运营商建立的一个城市级站点。边缘站点提供物理隔离的资源池，提供多元算力、存储和网络的能力。用户可以将业务灵活就近部署在边缘站点上，以降低网络时延和成本。
- 边缘区域：为依据边缘站点的物理位置划分的区域，一个边缘区域包含多个相靠近的边缘站点的集合。IEC当前提供城市级、省级和大区级三个分布层级的边缘区域。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/sites`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --area
    optional    string    query    边缘实例所在大区。
    
     大小写通用，皆支持。
    支持多个查询，中间使用','分隔。
  --city
    optional    string    query    边缘实例所在城市。
    
    大小写通用，皆支持。
    支持多个查询，中间使用“,”分隔。
  --flavor
    optional    string    query    边缘实例规格。
  --id
    optional    string    query    查询条件，站点ID。
  --limit
    optional    integer    query    查询返回边缘站点列表当前页面的数量。
    取值范围：0~1000。
  --offset
    optional    integer    query    查询的偏移量。默认为0。
  --province
    optional    string    query    边缘实例所在省份。
    
    大小写通用，皆支持。
    支持多个查询，中间使用“,”分隔。
  --volume_type
    optional    string    query    过滤支持磁盘类型的站点，多个类型之间用“,”分割。
```

## 请求示例

1. 执行 `hcloud IEC ListSites --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC ListSites --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "area": "value",
    "city": "value",
    "flavor": "value",
    "id": "value",
    "limit": 1,
    "offset": 1,
    "province": "value",
    "volume_type": "value"
  }
}
```

```bash
hcloud IEC ListSites --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    边缘站点总数。
  sites.[N].id
    string    边缘站点ID。
  sites.[N].name
    string    边缘站点名称。
  sites.[N].city
    string    站点所在城市。
  sites.[N].i18n_city
    string    城市的国际化名称。
  sites.[N].province
    string    站点所在省份。
  sites.[N].i18n_province
    string    省份的国际化名称。
  sites.[N].area
    string    所在大区。
  sites.[N].i18n_area
    string    大区的国际化名称。
  sites.[N].country
    string    站点所在的国家。
  sites.[N].i18n_country
    string    国家的国际化名称。
  sites.[N].status
    string    站点当前的状态。
    
    取值范围：
    - Normal(正常商用)
    - Obt(公测)
    - Gray(灰度)
    - Offline(下线)
    - Promotion(推荐，也是商用)
    - sellout(售罄)
  sites.[N].pools.[N].id
    string    线路的ID。
  sites.[N].pools.[N].site_id
    string    线路所属站点ID。
  sites.[N].pools.[N].pool_id
    string    线路标识。
  sites.[N].pools.[N].ip_version
    string    IPv4或IPv6线路。
    
    取值范围：
    - 4：IPv4线路
    - 6：IPv6线路
  sites.[N].pools.[N].operator.id
    string    运营商ID。
  sites.[N].pools.[N].operator.name
    string    运营商名称。
    
    取值范围：
    - chinamobile：中国移动；
    - chinaunicom：中国联通；
    - chinatelecom：中国电信。
  sites.[N].pools.[N].operator.i18n_name
    string    运营商国际化名称。
  sites.[N].pools.[N].operator.sa
    string    运营商的简写。
  sites.[N].pools.[N].display_name
    string    线路的显示名称。
  sites.[N].pools.[N].allow_share_bandwidth_types.[N]
    array<string>    功能说明：表示此线路可以使用的带宽类型列表，如果列表为空，则表示该线路不能使用任何带宽
    
    约束：线路下的ip只能加入到带宽类型在allow_share_bandwidth_types中带宽
  sites.[N].city_short_name
    string    城市名称缩写。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "sites": [
    {
      "area": "central",
      "city": "changsha",
      "city_short_name": "CS",
      "country": "China",
      "i18n_area": "华中地区",
      "i18n_city": "长沙市",
      "i18n_country": "China",
      "i18n_province": "湖南",
      "id": "705da43d-fa20-11ea-9fb2-fa1640495574",
      "name": "changsha",
      "pools": [
        {
          "display_name": "",
          "id": "705ed516-fa20-11ea-9fb2-fa1640495574",
          "ip_version": "4",
          "operator": {
            "i18n_name": "中国电信",
            "id": "1",
            "name": "chinatelecom",
            "sa": "CTCC"
          },
          "pool_id": "5_sbgp_site1",
          "site_id": "705da43d-fa20-11ea-9fb2-fa1640495574"
        },
        {
          "display_name": "",
          "id": "705ed56a-fa20-11ea-9fb2-fa1640495574",
          "ip_version": "4",
          "operator": {
            "i18n_name": "中国联通",
            "id": "2",
            "name": "chinaunicom",
            "sa": "CUCC"
          },
          "pool_id": "5_unicon_site1",
          "site_id": "705da43d-fa20-11ea-9fb2-fa1640495574"
        },
        {
          "display_name": "iec-changsha-pool2",
          "id": "fcd8beaa-fd71-11ea-9594-00d861bad499",
          "ip_version": "4",
          "operator": {
            "i18n_name": "中国移动",
            "id": "3",
            "name": "chinamobile",
            "sa": "CMCC"
          },
          "pool_id": "5_mobile_site1",
          "site_id": "705da43d-fa20-11ea-9fb2-fa1640495574"
        }
      ],
      "province": "hunan",
      "status": "Normal"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
