# ListBandwidths

查询带宽列表。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/bandwidths`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    查询的数目，取值范围：0~1000。
  --offset
    optional    integer    query    查询的偏移量。
  --site_id
    optional    string    query    边缘站点ID。
```

## 请求示例

```bash
hcloud IEC ListBandwidths --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bandwidths.[N].bandwidth_type
    string    带宽类型。
    取值范围：
    share：共享类型
  bandwidths.[N].charge_mode
    string    计费模式，当前只支持峰值95计费。
    
    取值范围：
     - 95peak_plus：峰值95计费
  bandwidths.[N].create_time
    string    创建时间。
  bandwidths.[N].id
    string    带宽ID。
  bandwidths.[N].name
    string    带宽名称。
  bandwidths.[N].operator.id
    string    运营商ID。
  bandwidths.[N].operator.name
    string    运营商名称。
    
    取值范围：
    - chinamobile：中国移动；
    - chinaunicom：中国联通；
    - chinatelecom：中国电信。
  bandwidths.[N].operator.i18n_name
    string    运营商国际化名称。
  bandwidths.[N].operator.sa
    string    运营商的简写。
  bandwidths.[N].publicip_info.[N].ip_version
    integer    IP版本的信息
  bandwidths.[N].publicip_info.[N].publicip_address
    string    弹性公网IP
  bandwidths.[N].publicip_info.[N].publicip_id
    string    弹性公网IP的ID。
  bandwidths.[N].publicip_info.[N].publicip_type
    string    功能说明：弹性公网IP的类型
  bandwidths.[N].share_type
    string    共享带宽类型，标识是否是共享带宽。
    
    取值范围：
     - WHOLE：共享带宽
  bandwidths.[N].site_id
    string    边缘站点ID。
  bandwidths.[N].site_info
    string    站点信息。
  bandwidths.[N].size
    integer    带宽大小。
  bandwidths.[N].status
    string    带宽的状态。
    
    取值范围：
     - FREEZED：冻结
     - NORMAL：正常
  bandwidths.[N].update_time
    string    更新时间。
  bandwidths.[N].pool_id
    string    线路ID。
  count
    integer    带宽数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bandwidths": [
    {
      "bandwidth_type": "share",
      "charge_mode": "95peak_plus",
      "create_time": "2021-01-19T02:21:17.213934Z",
      "id": "f123b229-8755-4a9d-a050-7d30ee63afab",
      "name": "bandwidth-3bvf",
      "operator": {
        "i18n_name": "中国联通",
        "id": "2",
        "sa": "CUCC"
      },
      "pool_id": "5_bgp_site3",
      "publicip_info": [
        {
          "ip_version": 4,
          "publicip_address": "122.xxx.xxx.xxx",
          "publicip_id": "6aa7c090-d111-40e2-ba2a-2985c833e859",
          "publicip_type": "5_bgp_site3"
        }
      ],
      "share_type": "WHOLE",
      "site_id": "6813be76-7322-11ea-9ce0-286ed488d287",
      "site_info": "中国/华南地区/广东/中山市",
      "size": 500,
      "status": "NORMAL",
      "update_time": "2021-03-30T01:22:01.679039Z"
    }
  ],
  "count": 12
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
