# RestoreCluster

This API is used to restore clusters using the snapshot.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/snapshots/{{snapshot_id}}/actions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --snapshot_id
    required    string    path    ID of the snapshot to be restored
  --restore.name
    required    string    body    Cluster name,which must be unique. The cluster name must contain 4 to 64 characters,which must start with a letter.Only letters,digits, hyphens(-), and underscores (_) are allowed.
  --restore.availability_zone
    optional    string    body    AZ of a cluster.The default value is the same as that of the original cluster.
  --restore.enterprise_project_id
    optional    string    body    Enterprise project. The default enterprise project ID is 0.
  --restore.ipv6_enable
    optional    boolean    body    Specifies the network protocol type, indicating whether IPv6 is supported. By default, IPv6 is not used.
  --restore.number_of_cn
    optional    integer    body    **Parameter Explanation**:
    CN deployment quantity. The value ranges from 3 to the number of cluster nodes, with a maximum of 20 and a default value of 3.
    **Value Range**:
    Not applicable.
  --restore.port
    optional    integer    body    Service port of a cluster. The value ranges from 8000 to 30000.
  --restore.public_ip.band_width
    optional    integer    body    **Parameter Explanation**:
    The bandwidth of the elastic public IP.
    **Constraints**:
    Not applicable.
    **Value Range**:
    Not applicable.
    **Default Value**:
    null
  --restore.public_ip.eip_address
    optional    string    body    **Parameter Explanation**:
    The address of the elastic public IP.
    **Constraints**:
    Not applicable.
    **Value Range**:
    Not applicable.
    **Default Value**:
    null
  --restore.public_ip.eip_id
    optional    string    body    EIP ID
  --restore.public_ip.error_message
    optional    string    body    **Parameter Explanation**:
    Error code of the elastic public IP.
    **Constraints**:
    Not applicable.
    **Value Range**:
    Not applicable.
    **Default Value**:
    null
  --restore.public_ip.ip_type
    optional    string    body    **Parameter Explanation**:
    Type of the elastic public IP.
    **Constraints**:
    Not applicable.
    **Value Range**:
    Not applicable.
    **Default Value**:
    null
  --restore.public_ip.public_bind_type
    optional    string    body    Binding type of an EIP. The value can be one of the following:
    
    - auto_assign
    - not_use
    - bind_existing
  --restore.public_ip.status
    optional    string    body    **Parameter Explanation**:
    The status of the elastic public IP.
    **Constraints**:
    Not applicable.
    **Value Range**:
    Not applicable.
    **Default Value**:
    null
  --restore.security_group_id
    optional    string    body    Security group ID, which is used for configuring cluster network.The default value is the same as that of the original cluster.
  --restore.subnet_id
    optional    string    body    Subnet ID, which is used for configuring cluster network.The default value is the same as that of the original cluster.
  --restore.vpc_id
    optional    string    body    VPC ID, which is used for configuring cluster network.The default value is the same as that of the original cluster.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS RestoreCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS RestoreCluster --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "restore": {
      "availability_zone": "ap-southeast-1",
      "enterprise_project_id": "aca4e50a-266f-4786-827c-f8d6cc3fbada",
      "ipv6_enable": true,
      "name": "dws-1",
      "number_of_cn": 0,
      "port": 8000,
      "public_ip": {
        "band_width": 0,
        "eip_address": "string",
        "eip_id": "string",
        "error_message": "string",
        "ip_type": "string",
        "public_bind_type": "auto_assign",
        "status": "string"
      },
      "security_group_id": "dc3ec145-9029-4b39-b5a3-ace5a01f772b",
      "subnet_id": "374eca02-cfc4-4de7-8ab5-dbebf7d9a720",
      "vpc_id": "85b20d7e-9eb7-4b2a-98f3-3c8843ea3574"
    }
  },
  "path": {
    "project_id": "value",
    "snapshot_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS RestoreCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  cluster.id
    string    Cluster ID
  job_id
    string    **Parameter Description**:
    Asynchronous task ID.
    **Value Range**:
    Not applicable.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster": {
    "id": "7d85f602-a948-4a30-afd4-e84f47471c15"
  },
  "job_id": "2c9080458942e9c001894430d8ed0abc"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
