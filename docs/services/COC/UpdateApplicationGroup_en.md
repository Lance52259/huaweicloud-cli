# UpdateApplicationGroup

Update Group.

- Service: COC (COC)
- API Version: v1
- Request: `PUT /v1/groups/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --id
    required    string    path    Group ID.
  --name
    required    string    body    Group name.
  --sync_mode
    required    string    body    Resource association method, MANUAL indicates manual, and AUTO indicates intelligent.
  --relation_configurations.[N].parameters.{*}
    optional    string    body    Configuration Parameters
  --relation_configurations.[N].type
    optional    string    body    Configuration type, the application-component-environment corresponding to this configuration group in the APM service, which can be used to obtain performance information related to the APM service during fault diagnosis
  --sync_rules.[N].ep_id
    optional    string    body    Enterprise project ID.
  --sync_rules.[N].rule_tags
    optional    string    body    Associated tags.
```

## Examples

1. Run `hcloud COC UpdateApplicationGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC UpdateApplicationGroup --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "name": "value",
    "relation_configurations": [
      {
        "parameters": {
          "{*}": "value"
        },
        "type": "value"
      }
    ],
    "sync_mode": "value",
    "sync_rules": [
      {
        "ep_id": "value",
        "rule_tags": "value"
      }
    ]
  },
  "path": {
    "id": "value"
  }
}
```

```bash
hcloud COC UpdateApplicationGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    Group ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "68511cc08ddf0b61cf6f5b36"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
