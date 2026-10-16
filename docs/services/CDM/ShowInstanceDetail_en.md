# ShowInstanceDetail

This API is used to query instance information of cluster

- Service: CDM (CDM)
- API Version: v1
- Request: `GET /v1.1/{{project_id}}/instances/{{instance_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
```

## Examples

```bash
hcloud CDM ShowInstanceDetail --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance.configurationStatus
    string    Node configuration status:
    - In-Sync: The configuration has been synchronized.
    - Applying: The configuration is in progress.
    - Sync-Failure: The cluster configuration failed.
  instance.paramsGroupId
    string    Parameters group ID
  instance.type
    string    Node type. Currently, only **cdm** is available.
  instance.role
    string    Instance role. Currently, only **Standalone** is available.
  instance.subnetid
    string    Subnet ID
  instance.securegroup
    string    Security group ID
  instance.vpc
    string    VPC ID
  instance.azcode
    string    Availability zone code
  instance.region
    string    Region name
  instance.created
    string    Cluster creation time in ISO 8601 format: YYYY-MM-DDThh:mm:ssZ
  instance.updated
    string    Cluster update time in ISO 8601 format: YYYY-MM-DDThh:mm:ssZ
  instance.name
    string    Instance name
  instance.id
    string    Instance ID
  instance.flavor.id
    string    VM flavor ID
  instance.flavor.links.[N].rel
    string    Relationship
  instance.flavor.links.[N].href
    string    Link address
  instance.datastore.type
    string    Type. Generally, the value is **cdm**.
  instance.datastore.version
    string    Cluster version
  instance.dbuser
    string    Database user. Currently, only **cdm** is available.
  instance.payModel
    integer    Pay Mode
    - 0: pay-per-use
    - 1: yearly/monthly
  instance.publicIp
    string    Public IP address
  instance.trafficIp
    string    Traffic IP address
  instance.trafficIpv6
    string    IPv6 address
  instance.cluster_id
    string    Cluster ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance": {
    "azcode": "xxx-xxx-xxxa",
    "cluster_id": "2d9ac57e-3ebf-4557-86d5-89ae750ff61c",
    "configurationStatus": "In-Sync",
    "created": "2018-09-05T08:38:25",
    "datastore": {
      "type": "cdm",
      "version": "2.9.3.300"
    },
    "dbuser": "cdm",
    "flavor": {
      "id": "a79fd5ae-1833-448a-88e8-3ea2b913e1f6",
      "links": []
    },
    "id": "2c529048-ed06-4bcb-a48e-bf1800e1f496",
    "name": "test-cdm-dn-1-1",
    "paramsGroupId": "26084bb9-e74b-47d5-8be6-c0fbee9449d5",
    "payModel": 0,
    "publicIp": "49.xx.xx.10",
    "region": "xxx-xxx-xxx",
    "securegroup": "560a3642-ddb1-4e93-a4bb-e484ae975127",
    "subnetid": "9e4049b5-19a6-48fe-b5a2-2857c842fe56",
    "trafficIp": "192.168.0.128",
    "trafficIpv6": null,
    "type": "cdm",
    "updated": "2018-09-05T08:38:25",
    "vpc": "f35aee01-c4a3-47c1-8d92-9df430537de4"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
