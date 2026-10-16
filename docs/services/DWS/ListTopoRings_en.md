# ListTopoRings

Query the cluster topology ring node information.

- Service: DWS (DWS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/clusters/{{cluster_id}}/topo/rings`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    **Parameter Description**:
    Cluster ID. For details, see [Obtaining a Cluster ID](dws_02_00068.xml).
    **Constraints**:
    Must be a valid DWS cluster ID.
    **Value Range**:
    36-digit UUID.
    **Default Value**:
    N/A.
  --limit
    optional    integer    query    **Parameter Description**:
    Page size.
    **Constraints**:
    N/A.
    **Value Range**:
    Greater than 0.
    **Default Value**:
    10
  --offset
    optional    integer    query    **Parameter Description**:
    Pagination offset, starting from 0, page number minus 1.
    **Constraints**:
    N/A.
    **Value Range**:
    Greater than or equal to 0.
    **Default Value**:
    0
```

## Examples

```bash
hcloud DWS ListTopoRings --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  cluster_rings.[N].instance_info_lists.[N].id
    string    **Parameter Description**:
    Instance ID.
    **Value Range**:
    N/A.
  cluster_rings.[N].instance_info_lists.[N].name
    string    **Parameter Description**:
    Instance name.
    **Value Range**:
    N/A.
  cluster_rings.[N].instance_info_lists.[N].manage_ip
    string    **Parameter Description**:
    Instance management IP.
    **Value Range**:
    N/A.
  cluster_rings.[N].instance_info_lists.[N].traffic_ip
    string    **Parameter Description**:
    Service IP.
    **Value Range**:
    N/A.
  cluster_rings.[N].instance_info_lists.[N].internal_ip
    string    **Parameter Description**:
    Internal communication IP.
    **Value Range**:
    N/A.
  cluster_rings.[N].instance_info_lists.[N].internal_mgnt_ip
    string    **Parameter Description**:
    Internal management IP.
    **Value Range**:
    N/A.
  cluster_rings.[N].instance_info_lists.[N].eip
    string    **Parameter Description**:
    Public IP information.
    **Value Range**:
    N/A.
  cluster_rings.[N].instance_info_lists.[N].elb
    string    **Parameter Description**:
    ELB address.
    **Value Range**:
    N/A.
  cluster_rings.[N].instance_info_lists.[N].status
    string    **Parameter Description**:
    Node status.
    **Value Range**:
    - 100: Creating
    - 200: Available
    - 300: Unavailable
    - 400: Deleted
    - 303: Creation failed
  cluster_rings.[N].instance_info_lists.[N].az_code
    string    **Parameter Description**:
    AZ code.
    **Value Range**:
    N/A.
  count
    integer    **Parameter Description**:
    Cluster ring count.
    **Value Range**:
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster_rings": [
    {
      "instance_info_lists": [
        {
          "az_code": "cn-north-4c",
          "eip": null,
          "elb": null,
          "id": "a57e49db-c04b-45c7-9863-f7b6f3eed1b8",
          "internal_ip": "172.16.66.153",
          "internal_mgnt_ip": null,
          "manage_ip": "172.16.26.233",
          "name": "ty-default--BGy6PUIN-K-dws-cn-cn-1-1",
          "status": "200",
          "traffic_ip": "192.168.0.217"
        },
        {
          "az_code": "cn-north-4c",
          "eip": null,
          "elb": null,
          "id": "3a37f794-be37-42d1-a299-a3eb94888ccb",
          "internal_ip": "172.16.65.89",
          "internal_mgnt_ip": null,
          "manage_ip": "172.16.34.21",
          "name": "ty-default--BGy6PUIN-K-dws-cn-cn-2-1",
          "status": "200",
          "traffic_ip": "192.168.0.80"
        },
        {
          "az_code": "cn-north-4c",
          "eip": null,
          "elb": null,
          "id": "8763cbf1-5851-44a5-9e71-cbae35201f27",
          "internal_ip": "172.16.67.64",
          "internal_mgnt_ip": null,
          "manage_ip": "172.16.9.16",
          "name": "ty-default--BGy6PUIN-K-dws-dn-1-1",
          "status": "200",
          "traffic_ip": "192.168.0.88"
        }
      ]
    }
  ],
  "count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
