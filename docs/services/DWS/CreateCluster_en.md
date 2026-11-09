# CreateCluster

This API is used to create clusters.
The cluster must run in a VPC. Before creating a cluster, you need to create a VPC and obtain the VPC and subnet IDs.
This API is an asynchronous API. It takes 10 to 15 minutes to create a cluster.

- Service: DWS (DWS)
- API Version: v2
- Request: `POST /v1.0/{{project_id}}/clusters`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster.name
    required    string    body    Cluster name, which must be unique. The cluster name must contain 4 to 64 characters, which must start with a letter. Only letters,digits, hyphens (-), and underscores (_) are allowed.
  --cluster.node_type
    required    string    body    Node type
  --cluster.number_of_node
    required    integer    body    Number of cluster nodes. For a cluster, the value ranges from 3 to 256. For a hybrid data warehouse (standalone), the value is 1.
  --cluster.security_group_id
    required    string    body    ID of a security group, which is used for configuring cluster network.
  --cluster.subnet_id
    required    string    body    Subnet ID, which is used for configuring cluster network.
  --cluster.user_name
    required    string    body    Administrator username for logging in to a DWS cluster. The administrator username must:
    
    - Consist of lowercase letters, digits, or underscores.
    - Start with a lowercase letter or an underscore.
    - Contain 1 to 63 characters.
    - Cannot be a keyword of the DWS database.
  --cluster.user_pwd
    required    string    body    Administrator password for logging in to a DWS cluster
  --cluster.vpc_id
    required    string    body    VPC ID, which is used for configuring cluster network.
  --cluster.availability_zone
    optional    string    body    AZ of a cluster
  --cluster.enterprise_project_id
    optional    string    body    Enterprise project. The default enterprise project ID is 0.
  --cluster.number_of_cn
    optional    integer    body    Number of deployed CNs.The value ranges from 2 to the number of cluster nodes. The maximum value is 20 and the default value is 3.
  --cluster.port
    optional    integer    body    Service port of a cluster. The value ranges from 8000 to 30000. The default value is 8000.
  --cluster.public_ip.band_width
    optional    integer    body    **Parameter Explanation**:
    The bandwidth of the elastic public IP.
    **Constraints**:
    Not applicable.
    **Value Range**:
    Not applicable.
    **Default Value**:
    null
  --cluster.public_ip.eip_address
    optional    string    body    **Parameter Explanation**:
    The address of the elastic public IP.
    **Constraints**:
    Not applicable.
    **Value Range**:
    Not applicable.
    **Default Value**:
    null
  --cluster.public_ip.eip_id
    optional    string    body    EIP ID
  --cluster.public_ip.error_message
    optional    string    body    **Parameter Explanation**:
    Error code of the elastic public IP.
    **Constraints**:
    Not applicable.
    **Value Range**:
    Not applicable.
    **Default Value**:
    null
  --cluster.public_ip.ip_type
    optional    string    body    **Parameter Explanation**:
    Type of the elastic public IP.
    **Constraints**:
    Not applicable.
    **Value Range**:
    Not applicable.
    **Default Value**:
    null
  --cluster.public_ip.public_bind_type
    optional    string    body    Binding type of an EIP. The value can be one of the following:
    
    - auto_assign
    - not_use
    - bind_existing
  --cluster.public_ip.status
    optional    string    body    **Parameter Explanation**:
    The status of the elastic public IP.
    **Constraints**:
    Not applicable.
    **Value Range**:
    Not applicable.
    **Default Value**:
    null
  --cluster.tags.key
    optional    string    body    Key. A key can contain a maximum of 128 Unicode characters, which cannot be null.The first and last characters cannot be spaces.
    It cannot contain the following characters: =*<>\,|/
    Only letters, digits, hyphens (-), and underscores (_) are allowed.
  --cluster.tags.value
    optional    string    body    Value. A value can contain a maximum of 256 Unicode characters, which can be null.The first and last characters cannot be spaces.
    It cannot contain the following characters: =*<>\,|/
    Only letters, digits, hyphens (-), and underscores (_) are allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DWS CreateCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS CreateCluster --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cluster": {
      "availability_zone": "string",
      "enterprise_project_id": "string",
      "name": "string",
      "node_type": "string",
      "number_of_cn": 3,
      "number_of_node": 0,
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
      "security_group_id": "string",
      "subnet_id": "string",
      "tags": {
        "key": "Flower",
        "value": "rose"
      },
      "user_name": "dbadmin",
      "user_pwd": "string",
      "vpc_id": "string"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DWS CreateCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  cluster.id
    string    Cluster ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cluster": {
    "id": "7d85f602-a948-4a30-afd4-e84f47471c15"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
