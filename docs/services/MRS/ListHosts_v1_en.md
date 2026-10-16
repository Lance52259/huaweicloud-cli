# ListHosts

This API is used to query a host list of a specified cluster.

- Service: MRS (MRS)
- API Version: v1
- Request: `GET /v1.1/{{project_id}}/clusters/{{cluster_id}}/hosts`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details on how to obtain the cluster ID, see [Obtaining the Cluster ID](https://support.huaweicloud.com/en-us/api-mrs/mrs_02_0091.html).
  --currentPage
    optional    string    query    Current page number. The default value is **1**.
  --pageSize
    optional    string    query    Maximum number of clusters displayed on a page.
    Value range: 1 to 2147483646
    The default value is **10**.
```

## Examples

```bash
hcloud MRS ListHosts/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  hosts.[N].id
    string    VM ID.
  hosts.[N].name
    string    VM name.
  hosts.[N].ip
    string    VM IP address.
  hosts.[N].availability_zone_id
    string    Availability Zone ID
  hosts.[N].tags.[N].key
    string    Key. A tag key cannot contain special characters (=*<>\,|/) or start or end with spaces.
  hosts.[N].tags.[N].value
    string    Value. A tag value cannot contain special characters (=*<>\,|/) or start or end with spaces.
  hosts.[N].status
    string    Current VM state.
  hosts.[N].resource_id
    string    Host resource ID
  hosts.[N].flavor
    string    VM flavor ID.
  hosts.[N].type
    string    VM type. The value can be **MasterNode**, **CoreNode**, or **TaskNode**.
  hosts.[N].mem
    string    Memory.
  hosts.[N].cpu
    string    Number of CPU cores.
  hosts.[N].root_volume_size
    string    OS disk capacity.
  hosts.[N].data_volume_type
    string    Data disk type.
  hosts.[N].data_volume_size
    integer    Data disk capacity.
  hosts.[N].data_volume_count
    integer    Count of data disk.
  hosts.[N].node_group_name
    string    Node group name.
  total
    integer    Total number of hosts in a list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "hosts": [
    {
      "availability_zone_id": null,
      "cpu": "8",
      "data_volume_count": "1",
      "data_volume_size": "600",
      "data_volume_type": "SATA",
      "flavor": "c2.2xlarge.linux.mrs",
      "id": "063d1d47-ae91-4a48-840c-b3cfe4efbcf0",
      "ip": "192.168.0.169",
      "mem": "16384",
      "name": "a78e161c-d14f-4b68-8c2d-0219920ce844_node_core_IQhiC",
      "node_group_name": "node_group_1",
      "resource_id": "95c1eabc-ed1d-4037-97d1-62f0587790c7",
      "root_volume_size": "480",
      "status": "ACTIVE",
      "tags": null,
      "type": "Core"
    },
    {
      "availability_zone_id": null,
      "cpu": "16",
      "data_volume_count": "1",
      "data_volume_size": "600",
      "data_volume_type": "SATA",
      "flavor": "c2.4xlarge.linux.mrs",
      "id": "dc5c6208-faa2-4727-a65a-2b1ce235d350",
      "ip": "192.168.0.156",
      "mem": "32768",
      "name": "a78e161c-d14f-4b68-8c2d-0219920ce844_node_master1_ASzkl",
      "node_group_name": "master_node_default_group",
      "resource_id": "95c1eabc-ed1d-4037-97d1-62f0587790c7",
      "root_volume_size": "480",
      "status": "ACTIVE",
      "tags": null,
      "type": "Master"
    },
    {
      "availability_zone_id": null,
      "cpu": "8",
      "data_volume_count": "1",
      "data_volume_size": "600",
      "data_volume_type": "SATA",
      "flavor": "c2.2xlarge.linux.mrs",
      "id": "c0ce793d-848b-448a-835b-ea0cac534b09",
      "ip": "192.168.0.243",
      "mem": "16384",
      "name": "a78e161c-d14f-4b68-8c2d-0219920ce844_node_core_ANnRN",
      "node_group_name": "node_group_1",
      "resource_id": "95c1eabc-ed1d-4037-97d1-62f0587790c7",
      "root_volume_size": "480",
      "status": "ACTIVE",
      "tags": null,
      "type": "Core"
    },
    {
      "availability_zone_id": null,
      "cpu": "8",
      "data_volume_count": "1",
      "data_volume_size": "600",
      "data_volume_type": "SATA",
      "flavor": "c2.2xlarge.linux.mrs",
      "id": "95c23e43-ef6e-4732-b6ed-a5f1c7779fae",
      "ip": "192.168.0.126",
      "mem": "16384",
      "name": "a78e161c-d14f-4b68-8c2d-0219920ce844_node_core_uRRiA",
      "node_group_name": "node_group_1",
      "resource_id": "95c1eabc-ed1d-4037-97d1-62f0587790c7",
      "root_volume_size": "480",
      "status": "ACTIVE",
      "tags": null,
      "type": "Core"
    },
    {
      "availability_zone_id": null,
      "cpu": "16",
      "data_volume_count": "1",
      "data_volume_size": "600",
      "data_volume_type": "SATA",
      "flavor": "c2.4xlarge.linux.mrs",
      "id": "63bdbf75-1133-4a94-8c27-1fa12c8b9e70",
      "ip": "192.168.0.22",
      "mem": "32768",
      "name": "a78e161c-d14f-4b68-8c2d-0219920ce844_node_master2_StqFu",
      "node_group_name": "master_node_default_group",
      "resource_id": "95c1eabc-ed1d-4037-97d1-62f0587790c7",
      "root_volume_size": "480",
      "status": "ACTIVE",
      "tags": null,
      "type": "Master"
    }
  ],
  "total": "5"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
