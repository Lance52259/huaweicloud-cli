# ListSubscriptions

Querying the Shoppingcart List.
The sample for curl:
```
curl -i -k -H 'Accept:application/json' -H "X-Auth-Token:xxxx" -H 'Content-Type:application/json;charset=utf8' -X GET https://accessip:port/rest/shoppingcart/v3.0/subscriptions?start=0&limit=10
```


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/shoppingcart/v3.0/subscriptions`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-language
    optional    string    header    Indicates the language. The value can be zh-cn (Chinese) or en-us (English).
  --extend_params
    optional    string    query    Indicates the extend parameter for the project.
  --limit
    optional    string    query    Indicates the maximum number of data records displayed on each page during a pagination query. The value ranges from 1 to 50. The default value is 10.
  --service_type
    optional    string    query    Indicates the service type. The value can contain a maximum of 32 characters.
  --sort_dir
    optional    string    query    Indicates the sorting criterion. The value can be asc or desc.
  --sort_key
    optional    string    query    Indicates the keyword used for sorting. values:add_time.
  --start
    optional    string    query    Indicates the start value for a pagination query. The value ranges from 0 to 1000000.The default value is 0.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListSubscriptions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListSubscriptions --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListSubscriptions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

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

## Common Error Codes

No built-in error code data for this service.
