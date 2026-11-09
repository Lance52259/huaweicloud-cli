# CreateHostCluster

Create a host cluster in the project.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `POST /v1/resources/host-groups`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --is_proxy_mode
    required    integer    body    Indicates whether the host cluster is in agent access mode. 1: yes; 0: no
  --name
    required    string    body    Host cluster name
  --os
    required    string    body    Operating system: windows|linux
  --project_id
    required    string    body    Project ID
  --ansible_type
    optional    integer    body    Whether to support switching to the new system，1：yes; 0：no
  --description
    optional    string    body    Description of host cluster
  --slave_cluster_id
    optional    string    body    Specifies the slave cluster ID. If the default value is null, the default slave cluster is used. If the value is user-defined, the slave cluster ID is used.
  --slave_resource_type
    optional    string    body    Resource pool type. self-hosted: self-managed resource pool. exclusive: dedicated resource pool.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy CreateHostCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy CreateHostCluster --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ansible_type": 0,
    "description": "string",
    "is_proxy_mode": 1,
    "name": "string",
    "os": "windows",
    "project_id": "string",
    "slave_cluster_id": "string",
    "slave_resource_type": "self-hosted"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy CreateHostCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Host cluster ID
  status
    string    Request success or failure status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "f3938bd63e354d2bb9d9cf7b5dc3bf95",
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
