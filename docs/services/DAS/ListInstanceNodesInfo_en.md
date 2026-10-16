# ListInstanceNodesInfo

Obtaining the Node Information of a Single Instance

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instance/nodes-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --datastore_type
    required    string    query    Database type
  --instance_id
    required    string    query    Instance ID
```

## Examples

```bash
hcloud DAS ListInstanceNodesInfo --cli-profile=profileName --project_id=value --datastore_type=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  instance_id
    string    instance id
  instance_name
    string    instance name
  instance_nodes.[N].id
    string    node id
  instance_nodes.[N].name
    string    node name
  instance_nodes.[N].role
    string    node role
  instance_nodes.[N].status
    string    node status
  instance_nodes.[N].type
    string    node type
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instance_id": "5c59fa7d6f09456b947f32922f9aeda1in01",
  "instance_name": "DAS-MYSQL-AT",
  "instance_nodes": [
    {
      "id": "09ab88b8a12340569ac056af284011d9no01",
      "name": "DAS-MYSQL-AT_node0",
      "role": "master",
      "status": "normal",
      "type": "master"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
