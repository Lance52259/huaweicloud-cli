# UpdateBandwidth

更新带宽。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`PUT /v1/bandwidths/{{bandwidth_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --bandwidth_id
    required    string    path    带宽id。
  --bandwidth.name
    optional    string    body    带宽名称。
  --bandwidth.size
    optional    integer    body    带宽大小。
```

## 请求示例

```bash
hcloud IEC UpdateBandwidth --cli-profile=profileName --bandwidth_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bandwidth.bandwidth_type
    string    带宽类型。
    取值范围：
    share：共享类型
  bandwidth.charge_mode
    string    计费模式，当前只支持峰值95计费。
    
    取值范围：
     - 95peak_plus：峰值95计费
  bandwidth.create_time
    string    创建时间。
  bandwidth.id
    string    带宽ID。
  bandwidth.name
    string    带宽名称。
  bandwidth.operator.id
    string    运营商ID。
  bandwidth.operator.name
    string    运营商名称。
    
    取值范围：
    - chinamobile：中国移动；
    - chinaunicom：中国联通；
    - chinatelecom：中国电信。
  bandwidth.operator.i18n_name
    string    运营商国际化名称。
  bandwidth.operator.sa
    string    运营商的简写。
  bandwidth.publicip_info.[N].ip_version
    integer    IP版本的信息
  bandwidth.publicip_info.[N].publicip_address
    string    弹性公网IP
  bandwidth.publicip_info.[N].publicip_id
    string    弹性公网IP的ID。
  bandwidth.publicip_info.[N].publicip_type
    string    功能说明：弹性公网IP的类型
  bandwidth.share_type
    string    共享带宽类型，标识是否是共享带宽。
    
    取值范围：
     - WHOLE：共享带宽
  bandwidth.site_id
    string    边缘站点ID。
  bandwidth.site_info
    string    站点信息。
  bandwidth.size
    integer    带宽大小。
  bandwidth.status
    string    带宽的状态。
    
    取值范围：
     - FREEZED：冻结
     - NORMAL：正常
  bandwidth.update_time
    string    更新时间。
  bandwidth.pool_id
    string    线路ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bandwidth": {
    "bandwidth_type": "share",
    "charge_mode": "95peak_plus",
    "create_time": "0001-01-01T00:00:00Z",
    "id": "1b0ec107-f6d4-4507-a1f4-7d7721bdbc7b",
    "name": "Bandwidth_test",
    "operator": {
      "i18n_name": "bgp",
      "id": "99",
      "sa": "BGP"
    },
    "publicip_info": [
      {
        "ip_version": 4,
        "publicip_address": "122.9.251.60",
        "publicip_id": "39daeb51-3ea9-4c75-86b9-8298fec7018c",
        "publicip_type": "5_bgp_900e"
      }
    ],
    "share_type": "WHOLE",
    "site_id": "db175dab-acb5-11ea-9310-fa165cf67eaf",
    "site_info": "中国/华东地区/浙江/杭州市",
    "size": 300,
    "status": "NORMAL",
    "update_time": "0001-01-01T00:00:00Z"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
