# ListDirectConnectLocations

查询本区域下所有专线的接入点的信息，分页查询使用的参数为marker、limit。marker和limit一起使用时才会生效，单独使用无效

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/direct-connect-locations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --id.[N]
    optional    array<string>    query    根据资源ID过滤实例
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    上一页最后一条资源记录的ID，为空时为查询第一页。
    使用说明：必须与limit一起使用。
  --name.[N]
    optional    array<string>    query    根据名字过滤查询，可查询多个名字。
  --sort_dir.[N]
    optional    array<string>    query    返回结果按照升序(asc)或降序(desc)排列，默认为asc
  --sort_key
    optional    string    query    排序字段。
  --status.[N]
    optional    array<string>    query    根椐资源状态过滤实例
```

## 请求示例

1. 执行 `hcloud DC ListDirectConnectLocations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ListDirectConnectLocations --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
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
    "sort_key": "value",
    "status.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud DC ListDirectConnectLocations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  direct_connect_locations
    array    专线接入点列表
  direct_connect_locations.address
    string    -
  direct_connect_locations.address.en_us
    string    英文名称。
  direct_connect_locations.address.zh_cn
    string    中文信息。
  direct_connect_locations.available_port_speeds
    array    接入点内设备可选的端口类型
  direct_connect_locations.created_time
    string    创建时间。
  direct_connect_locations.description
    string    描述信息。
  direct_connect_locations.id
    string    专线接入站点资源的ID
  direct_connect_locations.latitude
    string    地理位置纬度
  direct_connect_locations.locales
    string    -
  direct_connect_locations.locales.en_us
    string    区域英文名称。
  direct_connect_locations.locales.zh_cn
    string    区域中文名称。
  direct_connect_locations.longitude
    string    地理位置经度
  direct_connect_locations.name
    string    专线接入点的名称
  direct_connect_locations.provider_list
    string    -
  direct_connect_locations.provider_list.description
    string    运营商说明
  direct_connect_locations.provider_list.id
    string    运营商id
  direct_connect_locations.provider_list.provider_value
    string    -
  direct_connect_locations.provider_list.provider_value.en_us
    string    英文名称。
  direct_connect_locations.provider_list.provider_value.zh_cn
    string    中文信息。
  direct_connect_locations.provider_list.short_name
    string    运营商简写
  direct_connect_locations.provider_list.type
    string    运营商类型
  direct_connect_locations.public_border_group
    string    专线接入点所属public_border_group
  direct_connect_locations.region_id
    string    Location所属Region
  direct_connect_locations.site_code
    string    专线接入点对应的站点编码
  direct_connect_locations.updated_time
    string    更新时间。
  page_info
    string    -
  page_info.current_count
    integer    当前列表中资源数量
  page_info.next_marker
    string    下一页的marker，值为资源的uuid，为空时表示最后一页
  page_info.previous_marker
    string    上一页的marker，值为资源的uuid
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "direct_connect_locations": [
    {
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
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string",
    "previous_marker": "string"
  },
  "request_id": "4ad3ef5a-5598-49ba-ab91-7c488cfe5723"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
