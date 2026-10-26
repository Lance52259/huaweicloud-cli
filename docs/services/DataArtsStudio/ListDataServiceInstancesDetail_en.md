# ListDataServiceInstancesDetail

This API is used to query the list of cluster details.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/service/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --Dlm-Type
    optional    string    header    Specifies the version type of the data service. The value can be SHARED or EXCLUSIVE.
  --create_user
    optional    string    query    Creator name.
  --limit
    optional    integer    query    Maximum number of records that can be queried.
  --name
    optional    string    query    Cluster name
  --offset
    optional    integer    query    Start coordinate of the query.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListDataServiceInstancesDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListDataServiceInstancesDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "create_user": "value",
    "limit": 1,
    "name": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListDataServiceInstancesDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of clusters
  instances.[N].id
    string    Cluster ID
  instances.[N].name
    string    Cluster name
  instances.[N].description
    string    Provides supplementary information about the cluster.
  instances.[N].external_address
    string    External IP address.
  instances.[N].intranet_address
    string    Internal IPv4 address.
  instances.[N].intranet_address_ipv6
    string    Internal IPv6 address.
  instances.[N].public_zone_id
    string    Public zone ID.
  instances.[N].public_zone_name
    string    Specifies the public zone name.
  instances.[N].private_zone_id
    string    Specifies the private zone ID.
  instances.[N].private_zone_name
    string    Specifies the private zone name.
  instances.[N].enterprise_project_id
    string    Enterprise project ID
  instances.[N].create_time
    integer    Creation time.
  instances.[N].create_user
    string    Creator.
  instances.[N].current_namespace_publish_api_num
    integer    Number of APIs that have been published in the current workspace.
  instances.[N].all_namespace_publish_api_num
    integer    Number of APIs that have been published in all workspaces.
  instances.[N].api_publishable_num
    integer    Specifies the total API quota of a cluster.
  instances.[N].deletable
    boolean    Specifies whether a cluster can be deleted.
  instances.[N].charge_status
    string    Charging status of a cluster. The options are as follows: NO_CHARGE: not charged; CHARGED: charged; GRACE: grace period; RETENTION: retention period.
  instances.[N].order_id
    string    Order ID
  instances.[N].order_type
    string    Order type. The options are as follows: PERIOD: yearly/monthly; ON_DEMAND: pay-per-use.
  instances.[N].period_type
    string    Cluster subscription period type.
  instances.[N].instance_status
    string    Cluster status.
  instances.[N].node_num
    integer    Number of nodes.
  instances.[N].flavor.id
    string    Specifies the flavor ID.
  instances.[N].flavor.name
    string    Flavor name
  instances.[N].flavor.disk
    integer    Disk size.
  instances.[N].flavor.cpu
    integer    Number of vCPUs.
  instances.[N].flavor.mem
    integer    Memory size.
  instances.[N].gateway_version
    string    Cluster version.
  instances.[N].availability_zone
    string    Code of the AZ where the cluster is located.
  instances.[N].availability_zone_name
    string    Name of the AZ where the cluster is located.
  instances.[N].vpc_id
    string    ID of the VPC to which the cluster belongs.
  instances.[N].subnet_id
    string    ID of the subnet where the cluster is located.
  instances.[N].security_group_id
    string    ID of the security group to which the cluster belongs.
  instances.[N].nodes.[N].id
    string    Node ID.
  instances.[N].nodes.[N].name
    string    Node name.
  instances.[N].nodes.[N].private_ip
    string    IP addresses of the nodes
  instances.[N].nodes.[N].status
    string    Indicates the node status.
  instances.[N].nodes.[N].create_user
    string    Node creator.
  instances.[N].nodes.[N].create_time
    string    Time when a node is created
  instances.[N].nodes.[N].gateway_version
    string    Node version number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "all_namespace_publish_api_num": null,
      "api_publishable_num": null,
      "availability_zone": "cn-north-7c",
      "availability_zone_name": "AZ3",
      "charge_status": "CHARGED",
      "create_time": 1708400912000,
      "create_user": "ei_dayu_y00321344_01",
      "current_namespace_publish_api_num": null,
      "deletable": true,
      "description": "",
      "enterprise_project_id": "0",
      "expire_time": null,
      "external_address": "100.85.122.140",
      "flavor": {
        "cpu": 8,
        "disk": 120,
        "id": "95d4e992-6e3c-11ea-8e90-fa163e35",
        "mem": 16,
        "name": "Small-scale dedicated for tests (x86)"
      },
      "gateway_version": "3.0.5",
      "id": "c830776ec23fdffe237a44845f871180",
      "instance_status": "RUNNING",
      "intranet_address": "192.168.0.157",
      "intranet_address_ipv6": "2407:c080:11f0:535:8b8f:1825:a0d8:669",
      "name": "dlm_HCS_20240205",
      "node_num": 1,
      "nodes": [
        {
          "action_progress": null,
          "create_time": "2024-02-20T03:59:25Z",
          "create_user": "ei_dayu_y00321344_01",
          "gateway_version": "3.0.5",
          "id": "49fdf486-af68-4967-8d96-2aca93dc2dbb",
          "name": "dlm_HCS_20240205-dayu_dlm-instance-1-1",
          "private_ip": "192.168.0.130",
          "status": "RUNNING"
        }
      ],
      "order_id": null,
      "order_type": "ON_DEMAND",
      "period_type": "ABSOLUTE",
      "private_zone_id": null,
      "private_zone_name": null,
      "public_zone_id": null,
      "public_zone_name": null,
      "security_group_id": "e7527b7f-03d2-49b8-9e78-f4fc3886e792",
      "subnet_id": "43de865d-e4ce-48c3-8c92-f4972026f4c4",
      "subscribtion_id": null,
      "vpc_id": "791a1ee9-aacf-477a-b00e-dfb18aa364eb"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
