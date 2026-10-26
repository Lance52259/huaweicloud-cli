# ListCloudPhoneServers

This API is used to query cloud phone servers by page and list them by creation time in descending order. You can specify **offset** and **limit**. If no cloud phone server is found, an empty list will be returned.

- Service: CPH (CPH)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cloud-phone/servers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --create_since
    optional    integer    query    Specifies the start time of the query.
  --create_until
    optional    integer    query    Specifies the end time of the query.
  --limit
    optional    integer    query    Specifies the number of resources returned on each page. The value ranges from **1** to **100** (default). Generally, this parameter is set to **10**, **20**, or **50**.
  --network_version
    optional    string    query    Specifies whether the cloud phone server is a user-defined network ID.
    - v1: cloud phone server on the system-defined network
    - v2: cloud phone server on a user-defined network
  --offset
    optional    integer    query    If the offset is **0** (default value) or an integer greater than 0, all resources after the offset will be queried.
  --phone_model_name
    optional    string    query    Specifies the cloud phone specifications name.
  --server_id
    optional    string    query    Specifies the unique identifier of the cloud phone server.
  --server_name
    optional    string    query    Specifies the name of the cloud phone server. Fuzzy query is supported.
  --status
    optional    integer    query    Specifies the cloud phone server status.
    - **0**, **1**, **3**, and **4**: creating
    - **2**: abnormal
    - **5**: normal
    - **8**: frozen
    - **10**: stopped
    - **11**: being stopped
    - **12**: stop failed
    - **13**: starting
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPH ListCloudPhoneServers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPH ListCloudPhoneServers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "create_since": 1,
    "create_until": 1,
    "limit": 1,
    "network_version": "value",
    "offset": 1,
    "phone_model_name": "value",
    "server_id": "value",
    "server_name": "value",
    "status": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPH ListCloudPhoneServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the unique request ID.
  count
    integer    Specifies the total number of cloud phone servers.
  servers.[N].server_name
    string    Specifies the name of the cloud phone server. The name can contain a maximum of 65 characters, including only letters, digits, underscores (_), and hyphens (-).
  servers.[N].availability_zone
    string    AZ where the cloud phone server is located. [For example, the name for AZ 1 in the CN East-Shanghai1 region is **cn-east-3a**.](tag:hws,hws_hk,cmcc,ctc)
  servers.[N].server_id
    string    Specifies the unique identifier of the cloud phone server. The identifier can contain a maximum of 32 bytes.
  servers.[N].server_model_name
    string    Specifies the flavor of the cloud phone server. The flavor can contain a maximum of 64 bytes.
  servers.[N].phone_model_name
    string    Specifies the cloud phone flavor. The value can contain a maximum of 64 bytes.
  servers.[N].keypair_name
    string    Specifies the name of the key pair used to connect to the cloud phone. The value can contain a maximum of 64 bytes.
  servers.[N].status
    integer    Specifies the ECS status.
    - 0, 1, 3, 4: creating
    - 2: abnormal
    - 5: normal
    - 8: frozen
    - 10: powered off
    - 11: powering off
    - 12: Failed to shut down the VM.
    - 13: being started
  servers.[N].vpc_id
    string    Specifies the ID of the VPC to which the cloud phone server belongs. If network_version is set to v1, this parameter indicates the VPC ID of the resource tenant to which the cloud phone server belongs. If network_version is set to v2, this parameter indicates the VPC ID specified by the tenant during server creation.
  servers.[N].cidr
    string    Specifies the network segment of the VPC to which the cloud phone server belongs. If network_version is set to v1, this parameter indicates the VPC CIDR of the resource tenant to which the cloud phone server belongs. If network_version is set to v2, this parameter indicates the VPC CIDR of the VPC specified by the tenant during server creation.
  servers.[N].vpc_cidr
    string    Specifies the CIDR block of the VPC where the cloud phone server is deployed. When **network_version** is set to **v1**, this parameter indicates the CIDR block of a resource tenant VPC. When **network_version** is set to **v2**, this parameter indicates the CIDR block of a tenant VPC.
  servers.[N].subnet_id
    string    Specifies the ID of the subnet to which the cloud phone server belongs. If network_version is set to v2, this parameter indicates the subnet ID specified when a tenant creates a server. If network_version is set to v1, this parameter indicates the subnet ID of the resource tenant to which the cloud phone server belongs.
  servers.[N].subnet_cidr
    string    Specifies the subnet segment to which the cloud phone server belongs. If network_version is set to v2, this parameter indicates the CIDR of the subnet specified when a tenant creates a server. If network_version is set to v1, this parameter indicates the CIDR of the subnet of the resource tenant to which the cloud phone server belongs.
  servers.[N].addresses.[N].intranet_ip
    string    (Expired) Specifies the private IP address of the cloud phone server.
  servers.[N].addresses.[N].access_ip
    string    (Expired) Specifies the public IP address of the cloud phone server.
  servers.[N].addresses.[N].server_ip
    string    (New) Specifies the private IP address of the cloud phone server.
  servers.[N].addresses.[N].public_ip
    string    (New) Specifies the public IP address of the cloud phone server.
  servers.[N].resource_project_id
    string    Specifies the project ID of the cloud phone server. This parameter is used to create VPC peering connections for servers that use system-defined networks. It is not the project ID of the tenant.
  servers.[N].metadata.product_id
    string    Product ID. The value can contain a maximum of 64 characters.
  servers.[N].metadata.order_id
    string    Order ID. The value can contain a maximum of 64 characters.
  servers.[N].metadata.charging_mode
    integer    Billing mode.
    [- **0**: yearly/monthly] (tag:hws,hws_hk,cmcc,ctc)
    [- **1**: pay-per-use](tag:fcs)
  servers.[N].network_version
    string    Specifies whether the cloud phone server is a user-defined network. v1: cloud phone server on a non-user-defined network. v2: cloud phone server on a user-defined network. Data can be filtered by network version.
  servers.[N].enterprise_project_id
    string    Specifies the ID of the enterprise project to which the cloud phone server belongs.
  servers.[N].create_time
    string    Creation Time,
    The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
  servers.[N].update_time
    string    Update Time,
    The UTC time is in YYYY-MM-DDTHH:MM:SSZ format.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 2,
  "request_id": "4336f6c61d2048c6b58b4368d9d95ecd",
  "servers": [
    {
      "addresses": [
        {
          "access_ip": "10.246.175.190",
          "intranet_ip": "192.168.0.62",
          "public_ip": "10.246.175.190",
          "server_ip": "192.168.0.62"
        },
        {
          "access_ip": "10.246.171.245",
          "intranet_ip": "192.168.0.169",
          "public_ip": "10.246.171.245",
          "server_ip": "192.168.0.169"
        }
      ],
      "availability_zone": "xxxxxx",
      "cidr": "192.168.0.0/16",
      "create_time": "2021-11-11T08:33:40Z",
      "keypair_name": "keypair01",
      "metadata": {
        "charging_mode": 0,
        "order_id": "CS21111116336E8RX",
        "product_id": "00301-221014-0--0"
      },
      "network_version": "v2",
      "phone_model_name": "rx1.cp.c105.d6.e5v5",
      "resource_project_id": "06a5b529fa80d28b2f53c014024bed44",
      "server_id": "4aff349ab539452a85ac5d7442b39377",
      "server_model_name": "physical.rx1.xlarge",
      "server_name": "cph-edgr-1",
      "status": 2,
      "subnet_cidr": "192.168.0.0/24",
      "subnet_id": "c7f9983d-03ca-4a2e-a0e1-d6bd97174669",
      "update_time": "2021-11-11T09:28:30Z",
      "vpc_cidr": "192.168.0.0/16",
      "vpc_id": "9a11e291-967f-4dd6-99bd-9be54f10583c"
    },
    {
      "addresses": [
        {
          "access_ip": "88.88.48.151",
          "intranet_ip": "172.31.185.82",
          "public_ip": "88.88.48.151",
          "server_ip": "172.31.185.82"
        }
      ],
      "availability_zone": "xxxxxx",
      "cidr": "172.31.0.0/16",
      "create_time": "2021-08-30T07:17:40Z",
      "keypair_name": "KeyPair-2",
      "metadata": {
        "charging_mode": 0,
        "order_id": "CS21083015171L1CA",
        "product_id": "OFFI635412973496623104"
      },
      "network_version": "v1",
      "phone_model_name": "kg1m.cg.c60.d20SSD.e1v1",
      "resource_project_id": "06a5b529fa80d28b2f53c014024bed44",
      "server_id": "6d74b672216d40f39377a99e7f95aa95",
      "server_model_name": "physical.kg1m.4xlarge.cg",
      "server_name": "cph-igfp-2",
      "status": 2,
      "subnet_cidr": "172.31.0.0/16",
      "subnet_id": "92cf2447-163c-4fe8-897b-fd262ab6b134",
      "update_time": "2021-11-05T09:07:57Z",
      "vpc_cidr": "172.31.0.0/16",
      "vpc_id": "12021c68-730f-41fa-9884-11c616f4c9ad"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
