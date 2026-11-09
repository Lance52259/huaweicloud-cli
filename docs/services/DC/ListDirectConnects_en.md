# ListDirectConnects

This API is used to query all direct connections created by a tenant.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dcaas/direct-connects`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    array    query    Specifies the enterprise project ID for querying instances.
  --fields
    optional    array    query    Specifies the list of fields to be displayed.
  --hosting_id
    optional    array    query    Specifies operations connection ID for querying hosted connections.
  --id
    optional    array    query    Specifies the resource ID for querying instances.
  --limit
    optional    integer    query    Specifies the number of records returned on each page.
    Value range: 1 to 2000
  --marker
    optional    string    query    Specifies the ID of the last resource record on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with **limit**.
  --name
    optional    array    query    Specifies the resource name for querying instances. You can specify multiple names.
  --sort_dir
    optional    array    query    Specifies the sorting order of returned results. There are two options: **asc** (default) and **desc**.
  --sort_key
    optional    string    query    Specifies the sorting field.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC ListDirectConnects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ListDirectConnects --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": [
      "value1"
    ],
    "fields": [
      "value1"
    ],
    "hosting_id": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "name": [
      "resourceA"
    ],
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "id"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC ListDirectConnects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID.
  direct_connects.[N].id
    string    Specifies the connection ID.
  direct_connects.[N].tenant_id
    string    Specifies the ID of the project that the instance belongs to.
  direct_connects.[N].name
    string    Specifies the connection name.
  direct_connects.[N].description
    string    Provides supplementary information about the connection.
  direct_connects.[N].port_type
    string    Specifies the type of the port used by the connection. The value can be **1G**, **10G**, **40G**, or **100G**.
  direct_connects.[N].bandwidth
    integer    Specifies the connection bandwidth in Mbit/s.
  direct_connects.[N].location
    string    Specifies information about the Direct Connect location.
  direct_connects.[N].peer_location
    string    Specifies the location of the on-premises facility at the other end of the connection, specific to the street or data center name.
  direct_connects.[N].device_id
    string    Specifies the ID of the device connected to the connection.
  direct_connects.[N].type
    string    Specifies the type of a connection.
    
    - **standard**: a standard connection
    - **hosting**: an operations connection
    - [**onestop_standard**: a standard full-service connection](tag:hws)
    - [**onestop_hosted**: an operations full-service connection](tag:hws)
    - **hosted**: a hosted connection
  direct_connects.[N].hosting_id
    string    Specifies the ID of the operations connection on which the hosted connection is created.
  direct_connects.[N].charge_mode
    string    Specifies the billing mode, which can be **prepayment**, **bandwidth**, or **traffic**.
  direct_connects.[N].provider
    string    Specifies the line carrier of a connection. [It can be China Telecom, China Unicom, China Mobile, or any other carrier that provides the lines.](tag:hws,hws_hk)
  direct_connects.[N].admin_state_up
    boolean    Specifies the administrative status, which can be **true** or **false**.
  direct_connects.[N].vlan
    integer    Specifies the VLAN allocated to the hosted connection.
  direct_connects.[N].status
    string    Specifies the resource status. The options are as follows:
    
    - **ACTIVE**: The connection is in the normal state.
    - **DOWN**: The port for the connection is in the down state, which may cause line faults.
    - **BUILD**: Operations related to the connection are being performed.
    - **ERROR**: The connection configuration is incorrect. Contact customer service to rectify the fault.
    - **PENDING_DELETE**: The connection is being deleted.
    - **DELETED**: The connection has been deleted.
    - **APPLY**: A request for a connection is submitted.
    - **DENY**: A site survey is rejected because customer requirements cannot be met.
    - **PENDING_PAY**: The order for the connection is to be paid.
    - **PAID**: The order for the connection has been paid.
    - **PENDING_SURVEY**: A site survey is required for the connection.
    - **LEASED_LINE_DELIVERY**: The carrier is delivering the leased line.
  direct_connects.[N].apply_time
    string    Specifies when the connection was requested. The UTC time format is *yyyy-MM-ddTHH:mm:ss.SSSZ*.
  direct_connects.[N].create_time
    string    Specifies when the connection was created. The UTC time format is *yyyy-MM-ddTHH:mm:ss.SSSZ*.
  direct_connects.[N].provider_status
    string    Specifies the status of the carrier's leased line. The status can be **ACTIVE** or **DOWN**.
  direct_connects.[N].peer_port_type
    string    Specifies the peer port type.
  direct_connects.[N].peer_provider
    string    Specifies the carrier connected to the connection.
  direct_connects.[N].order_id
    string    Specifies the connection order ID, which is used to support duration-based billing and identify user orders.
  direct_connects.[N].product_id
    string    Specifies the product ID corresponding to the connection's order, which is used to custom billing policies such as duration-based packages.
  direct_connects.[N].spec_code
    string    Specifies the product specifications corresponding to the connection's order, which is used to custom billing policies such as duration-based packages.
  direct_connects.[N].period_type
    integer    Specifies whether a connection in a specified order is billed by year or month.
  direct_connects.[N].period_num
    integer    Specifies the required service duration of a yearly/monthly connection.
  direct_connects.[N].vgw_type
    string    Specifies the gateway type required by a direct connection.
  direct_connects.[N].lag_id
    string    Specifies the ID of the LAG that the connection belongs to.
  direct_connects.[N].signed_agreement_status
    string    Specifies the signing status of the Direct Connect Disclaimers.
  direct_connects.[N].signed_agreement_time
    string    Specifies when the line agreement was signed. The UTC time format is yyyy-MM-ddTHH:mm:ss.SSSZ.
  direct_connects.[N].enterprise_project_id
    string    Specifies the ID of the enterprise project that the connection belongs to.
  direct_connects.[N].tags.[N].key
    string    Specifies the tag key. Each key cannot start or end with a space, or start with _sys_. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  direct_connects.[N].tags.[N].value
    string    Specifies the tag value. The value can contain letters, digits, spaces, and the following special characters: _.:/=+-@
  direct_connects.[N].locales.en_us
    string    Specifies the region name in English.
  direct_connects.[N].locales.zh_cn
    string    Specifies the region name in Chinese.
  direct_connects.[N].support_feature.[N]
    array<string>    Lists the features supported by the connection. [(This parameter is not supported currently.)](tag:dt)
  direct_connects.[N].ies_id
    string    Specifies the ID of a CloudPond site. [(This parameter is not supported currently.)](tag:dt)
  direct_connects.[N].reason
    string    Displays error information if the status of a line is **Error**. [(This parameter is not supported currently.)](tag:dt)
  direct_connects.[N].email
    string    Specifies the customer email information. [(This parameter is not supported currently.)](tag:dt)
  direct_connects.[N].onestop_product_id
    string    Specifies the product ID of a full-service connection. This parameter is used in line sales scenarios. [(This parameter is not supported currently.)](tag:dt)
  direct_connects.[N].building_line_product_id
    string    Specifies the product ID of the line resource used in the equipment room. This parameter is used in line sales scenarios. [(This parameter is not supported currently.)](tag:dt)
  direct_connects.[N].last_onestop_product_id
    string    Specifies the product ID of a full-service connection before the change. This parameter is used in line sales scenarios and used to save the last record when the line bandwidth is changed. [(This parameter is not supported currently.)](tag:dt)
  direct_connects.[N].last_building_line_product_id
    string    Specifies the product ID of the line resource used in the equipment room before the change. This parameter is used in line sales scenarios and used to save the last record when the line bandwidth is changed. [(This parameter is not supported currently.)](tag:dt)
  direct_connects.[N].modified_bandwidth
    integer    Specifies the new bandwidth after the line bandwidth is changed. [(This parameter is not supported currently.)](tag:dt)
  direct_connects.[N].change_mode
    integer    Specifies the status of a renewal change. [(This parameter is not supported currently.)](tag:dt)
  direct_connects.[N].onestopdc_status
    string    Specifies the status of a full-service connection. [(This parameter is not supported currently.)](tag:dt)
  direct_connects.[N].public_border_group
    string    Specifies the public border group of the AZ, indicating whether the site is a HomeZones site. [(This parameter is not supported currently.)](tag:dt)
  direct_connects.[N].auto_renew
    integer    Specifies whether to automatically renew a yearly/monthly subscription. [(This parameter is not supported currently.)](tag:dt)
  direct_connects.[N].ratio_95peak
    integer    Specifies the percentage of the minimum bandwidth for 95th percentile billing. [(This parameter is not supported currently.)](tag:dt)
  page_info.previous_marker
    string    Specifies the marker of the previous page. The value is the resource UUID.
  page_info.current_count
    integer    Specifies the number of resources in the current list.
  page_info.next_marker
    string    Specifies the marker of the next page. The value is the resource UUID. If the value is empty, the resource is on the last page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "direct_connects": [
    {
      "admin_state_up": true,
      "apply_time": "2022-04-22T06:36:06.000Z",
      "auto_renew": 0,
      "bandwidth": 1000,
      "building_line_product_id": "string",
      "change_mode": 0,
      "charge_mode": "bandwidth",
      "create_time": "2022-04-22T06:36:06.000Z",
      "description": "direct to ExampleLocation",
      "device_id": "10.200.1.20",
      "email": "cloud@example.com",
      "enterprise_project_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "hosting_id": "41a30e95-3589-4cf9-b489-270b95ad64b3",
      "id": "4673e339-8412-4ee1-b73e-2ba9cdfa54c1",
      "ies_id": "string",
      "lag_id": "string",
      "last_building_line_product_id": "string",
      "last_onestop_product_id": "string",
      "locales": {
        "en_us": "hangzhou-Odin",
        "zh_cn": "Hangzhou Odin"
      },
      "location": "BJ-ZJ",
      "modified_bandwidth": 0,
      "name": "client-dc-80bd",
      "onestop_product_id": "string",
      "onestopdc_status": "string",
      "order_id": "string",
      "peer_location": "**Beitaipingzhuang, Haidian District, Beijing**",
      "peer_port_type": "string",
      "peer_provider": "string",
      "period_num": 0,
      "period_type": 0,
      "port_type": "10G",
      "product_id": "string",
      "provider": "china telecom",
      "provider_status": "ACTIVE",
      "public_border_group": "string",
      "ratio_95peak": 0,
      "reason": "string",
      "signed_agreement_status": "signed",
      "signed_agreement_time": "2022-04-22T06:36:06.000Z",
      "spec_code": "string",
      "status": "BUILD",
      "support_feature": [
        "string"
      ],
      "tags": [
        {
          "key": "key",
          "value": "value"
        }
      ],
      "tenant_id": "32f7402e18154ce5861c9989df956394",
      "type": "hosted",
      "vgw_type": "default",
      "vlan": 0
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string",
    "previous_marker": "string"
  },
  "request_id": "183717507e98ad335d5d93bac47f66a1"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
