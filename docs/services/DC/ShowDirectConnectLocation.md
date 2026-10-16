# ShowDirectConnectLocation

查询指定的专线接入点详情

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/direct-connect-locations/{{direct_connect_location_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --direct_connect_location_id
    required    string    path    direct-connect-locationID。
```

## 请求示例

```bash
hcloud DC ShowDirectConnectLocation --cli-profile=profileName --project_id=value --direct_connect_location_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  direct_connect_location
    string    -
  direct_connect_location.address
    string    -
  direct_connect_location.address.en_us
    string    英文名称。
  direct_connect_location.address.zh_cn
    string    中文信息。
  direct_connect_location.available_port_speeds
    array    接入点内设备可选的端口类型
  direct_connect_location.created_time
    string    创建时间。
  direct_connect_location.description
    string    描述信息。
  direct_connect_location.id
    string    专线接入站点资源的ID
  direct_connect_location.latitude
    string    地理位置纬度
  direct_connect_location.locales
    string    -
  direct_connect_location.locales.en_us
    string    区域英文名称。
  direct_connect_location.locales.zh_cn
    string    区域中文名称。
  direct_connect_location.longitude
    string    地理位置经度
  direct_connect_location.name
    string    专线接入点的名称
  direct_connect_location.provider_list
    string    -
  direct_connect_location.provider_list.description
    string    运营商说明
  direct_connect_location.provider_list.id
    string    运营商id
  direct_connect_location.provider_list.provider_value
    string    -
  direct_connect_location.provider_list.provider_value.en_us
    string    英文名称。
  direct_connect_location.provider_list.provider_value.zh_cn
    string    中文信息。
  direct_connect_location.provider_list.short_name
    string    运营商简写
  direct_connect_location.provider_list.type
    string    运营商类型
  direct_connect_location.public_border_group
    string    专线接入点所属public_border_group
  direct_connect_location.region_id
    string    Location所属Region
  direct_connect_location.site_code
    string    专线接入点对应的站点编码
  direct_connect_location.updated_time
    string    更新时间。
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "direct_connect_location": {
    "address": {
      "en_us": "china-jiangsu-suzhou-A21",
      "zh_cn": "中国江苏苏州AZ1"
    },
    "available_port_speeds": [
      "40GE",
      "10GE"
    ],
    "created_time": "string",
    "description": "direct-connect-location-description",
    "id": "deddb081-a65b-4d3f-881a-c6a60114e9ad",
    "latitude": "170.1",
    "locales": {
      "en_us": "hangzhou-Odin",
      "zh_cn": "杭州奥丁"
    },
    "longitude": "100.2",
    "name": "cn-north-beijing-langfang",
    "provider_list": [
      {
        "description": "中国移动",
        "id": "cef6293371db41929ffd7459d5fd6e01",
        "provider_value": {
          "en_us": "hangzhou-Odin",
          "zh_cn": "杭州奥丁"
        },
        "short_name": "cmcc",
        "type": "LEVEL_ONE"
      }
    ],
    "public_border_group": "center",
    "region_id": "d8215fcf-becf-edf7-8649-260ed504b226",
    "site_code": "area-subArea-city",
    "updated_time": "string"
  },
  "request_id": "e09daf2d-7689-4815-812e-bd9e12a53906"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
