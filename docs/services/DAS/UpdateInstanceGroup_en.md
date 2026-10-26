# UpdateInstanceGroup

Modifying an Instance Group

- Service: DAS (DAS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/batch-inspection/instance-group`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    integer    body    Instance Group ID
  --description
    optional    string    body    Description
  --group_name
    optional    string    body    Instance Group Name
```

## Examples

```bash
hcloud DAS UpdateInstanceGroup --cli-profile=profileName --project_id=value --group_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Whether it was successful
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "check_result": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
