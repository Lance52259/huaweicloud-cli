# ListAz2Migrate

This API is used to query the AZs to which instances can be migrated.

- Service: DDS (DDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/migrate/az`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
```

## Examples

```bash
hcloud DDS ListAz2Migrate --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  az_list.[N].code
    string    Specifies the AZ ID.
  az_list.[N].description
    string    AZ description.
  az_list.[N].status
    string    Status of the current AZ.
    - ENABLED: indicates that the AZ (group) is available.
    - DISABLED: indicates that the AZ (group) is unavailable.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "az_list": [
    {
      "code": "az3xahz",
      "description": "AZ 3",
      "status": "DISABLED"
    },
    {
      "code": "az1xahz,az2xahz,az3xahz",
      "description": "AZ 1, AZ 2, AZ 3",
      "status": "ENABLED"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
