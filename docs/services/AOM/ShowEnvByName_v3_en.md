# ShowEnvByName

This API is used to query the details of an environment.

- Service: AOM (AOM)
- API Version: v3
- Request: `GET /v1/environments/name/{{environment_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --environment_name
    required    string    path    Environment name.
  --component_id
    required    string    query    Component ID.
  --region
    required    string    query    Region associated with the environment.
```

## Examples

```bash
hcloud AOM ShowEnvByName/v3 --cli-profile=profileName --environment_name=value --component_id=value --region=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  aom_id
    string    aomId
  component_id
    string    Component ID.
  create_time
    string    Creation time.
  creator
    string    Creator.
  description
    string    Description.
  env_id
    string    Environment ID.
  env_name
    string    Environment name.
  env_tags.[N].tag_id
    string    Tag ID.
  env_tags.[N].tag_name
    string    Tag name.
  env_type
    string    Environment type.
  eps_id
    string    Enterprise project ID.
  modified_time
    string    Modification time.
  modifier
    string    User who makes the modification.
  os_type
    string    OS type.
  region
    string    Region.
  register_type
    string    Registration method.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "aom_id": null,
  "component_id": "28c600be47374b9697404b0f58263d1c",
  "create_time": "2023-02-03 11:17:19",
  "creator": "xxx",
  "description": "Environment description.",
  "env_id": "530312e8bd7c4674b0af6d4beb2e23c6",
  "env_name": "environment1",
  "env_tags": null,
  "env_type": "DEV",
  "eps_id": null,
  "modified_time": "2023-02-03 11:17:19",
  "modifier": "xxx",
  "os_type": "LINUX",
  "region": "xxx",
  "register_type": "API"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
