# ListSubscriptions

查询购物车中产品列表。
curl调用示例：
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxxx" -H 'Content-Type:application/json;charset=utf8' -X GET https://accessip:port/rest/shoppingcart/v3.0/subscriptions?start=0&limit=10
```


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/shoppingcart/v3.0/subscriptions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-language
    optional    string    header    语言类型：中文zh-cn、英文en-us。
  --extend_params
    optional    string    query    扩展参数，用于企业项目。
  --limit
    optional    string    query    分页查询，每页查询数据条数的最大值，1~50 ，默认值：10。
  --service_type
    optional    string    query    订单对应的服务类型，最大长度32。
  --sort_dir
    optional    string    query    排序方式升序降序 asc或者desc。
  --sort_key
    optional    string    query    排序关键字,取值：add_time。
  --start
    optional    string    query    分页查询，起始值，0~1000000，默认值：0。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS ListSubscriptions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS ListSubscriptions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "extend_params": "value",
    "limit": "value",
    "service_type": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListSubscriptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "shoppingcarts": [
    {
      "add_time": "2020-06-13 03:38:53",
      "cloud_infra_id": null,
      "comments": "",
      "id": "20200613033853324368645",
      "is_update_tenancy": true,
      "operate_type": "apply",
      "order_type": "presave",
      "params": {
        "action": "create_volume",
        "count": 1,
        "display": {
          "en_US": [
            {
              "label": "Region",
              "type": "string",
              "value": "NorthChina"
            },
            {
              "label": "AZ",
              "type": "string",
              "value": "Huawei Technologies Co., Ltd."
            },
            {
              "label": "Data Source",
              "type": "string",
              "value": "None"
            },
            {
              "label": "Disk",
              "type": "string",
              "value": "Data disk"
            },
            {
              "label": "Image",
              "type": "string",
              "value": "--"
            },
            {
              "label": "Capacity(GB)",
              "type": "string",
              "value": 10
            },
            {
              "label": "IOPS Upper Limit of the Disk",
              "type": "string",
              "value": "--"
            },
            {
              "label": "Bandwidth Upper Limit of the Disk (MB/s)",
              "type": "string",
              "value": "--"
            },
            {
              "label": "Disk Type",
              "type": "string",
              "value": "IPSAN"
            },
            {
              "label": "Device Type",
              "type": "string",
              "value": "VBD"
            },
            {
              "label": "Disk Sharing",
              "type": "string",
              "value": "No"
            },
            {
              "label": "Disk Name",
              "type": "string",
              "value": "volume-634b"
            }
          ],
          "zh_CN": [
            {
              "label": "Region",
              "type": "string",
              "value": "NorthChina"
            },
            {
              "label": "Availability Zone",
              "type": "string",
              "value": "Huawei Technologies Co., Ltd."
            },
            {
              "label": "Data Source",
              "type": "string",
              "value": "None"
            },
            {
              "label": "Disk",
              "type": "string",
              "value": "Data Disk"
            },
            {
              "label": "Image",
              "type": "string",
              "value": "--"
            },
            {
              "label": "Capacity(GB)",
              "type": "string",
              "value": 10
            },
            {
              "label": "IOPS upper limit of the disk",
              "type": "string",
              "value": "--"
            },
            {
              "label": "Bandwidth upper limit of the disk(MB/s)",
              "type": "string",
              "value": "--"
            },
            {
              "label": "Disk Type",
              "type": "string",
              "value": "IPSAN"
            },
            {
              "label": "Disk Mode",
              "type": "string",
              "value": "VBD"
            },
            {
              "label": "Sharing Disk",
              "type": "string",
              "value": "No"
            },
            {
              "label": "Disk Name",
              "type": "string",
              "value": "volume-634b"
            }
          ]
        },
        "region_id": "cn-global-1",
        "volumes": [
          {
            "OS-SCH-HNT:scheduler_hints": {},
            "availability_zone": "fsp106.type1",
            "backup_id": null,
            "count": 1,
            "description": "",
            "imageRef": null,
            "metadata": {
              "hw:passthrough": false
            },
            "multiattach": 0,
            "name": "volume-634b",
            "size": 10,
            "snapshot_id": null,
            "source_volid": null,
            "volume_type": "IPSAN"
          }
        ]
      },
      "product_definition_params": {
        "en_US": "EVS",
        "zh_CN": "EVS"
      },
      "product_id": "90a9d438f0264cca8a38ba1277208c20",
      "project_id": "95d03eba84bd4faa8f58442a3b03066a",
      "rate_params": [
        {
          "params": [
            {
              "accumulate_factor_name": "Duration",
              "accumulate_factor_value": "3600",
              "az_id": "fsp106.type1",
              "begin_time": "20200613030000",
              "cloud_service_type_code": "hws.service.type.ebs",
              "end_time": "20200613040000",
              "extend_params": 10,
              "region_id": "cn-global-1",
              "resource_spec_code": "IPSAN",
              "resource_type_code": "hws.resource.type.volume"
            }
          ],
          "unit": {
            "en_US": "h",
            "zh_CN": "h"
          }
        }
      ],
      "region_id": "cn-global-1",
      "secret_params": null,
      "service_type": "evs",
      "tenancy": "2020-06-14 15:59:59",
      "time_zone": "GMT+08:00"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务暂无内置错误码数据。
