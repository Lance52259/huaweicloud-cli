# ShowDiskUsage

This API is used to query instance disk information.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/disk-usage`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
```

## Examples

```bash
hcloud DDS ShowDiskUsage --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  volumes.[N].entity_id
    string    Instance ID, group ID, or node ID.
  volumes.[N].entity_name
    string    Instance name, group name, or node name.
  volumes.[N].group_type
    string    Group type. The value can be:
    - mongos: the mongos node type.
    - shard: the shard node type.
    - config: the config node type.
    - replica: the replica set type.
    - single: the single node type.
    - readonly: the read replica type.
  volumes.[N].used
    string    Used capacity. The value contains two decimal places. The unit is GB.
  volumes.[N].size
    string    Total size, in GB.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "volumes": [
    {
      "entity_id": "f04553d9ad2942e7a44facc518dc5699gr02",
      "entity_name": "single01",
      "group_type": "single",
      "size": "60",
      "used": "3.18"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
