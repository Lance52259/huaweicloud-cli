# UpdateHostCluster

This API is used to edit a host cluster.

- Service: CodeArtsDeploy (CodeArtsDeploy)
- API Version: v2
- Request: `PUT /v1/resources/host-groups/{{group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    string    path    Host cluster ID
  --name
    required    string    body    Host cluster name
  --ansible_type
    optional    integer    body    Whether to support switching to the new system，1：yes; 0：no
  --description
    optional    string    body    Host cluster description
  --slave_cluster_id
    optional    string    body    Slave cluster ID. If the value is null, the CloudOctopus slave cluster is used. If slave is user-defined, the slave cluster ID is used.
  --slave_resource_type
    optional    string    body    Resource pool type. self-hosted: self-managed resource pool. exclusive: dedicated resource pool.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsDeploy UpdateHostCluster --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsDeploy UpdateHostCluster --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "ansible_type": 0,
    "description": "description",
    "name": "name",
    "slave_cluster_id": "1ae4af51177d4687b8812fa82c74cc09",
    "slave_resource_type": "self-hosted"
  },
  "path": {
    "group_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsDeploy UpdateHostCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Request success or failure status
  id
    string    Host cluster ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "f8421b5e91684258afc1d92ec46f67a2",
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
