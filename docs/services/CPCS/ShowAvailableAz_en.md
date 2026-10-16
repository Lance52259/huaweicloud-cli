# ShowAvailableAz

This API is used to query the list of AZs where cryptographic service clusters can be created.

- Service: CPCS (CPCS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dew/cpcs/az`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud CPCS ShowAvailableAz --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  availability_zone.[N].id
    string    AZ ID.
  availability_zone.[N].display_name
    string    Display name.
  availability_zone.[N].locales.en-us
    string    English
  availability_zone.[N].locales.zh-cn
    string    Chinese
  availability_zone.[N].type
    string    Type
  availability_zone.[N].region_id
    string    Region ID.
  availability_zone.[N].status
    string    Status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "availability_zone": [
    {
      "display_name": "test-az",
      "id": "test-az",
      "locales": {
        "en-us": "test-az",
        "zh-cn": "test-az"
      },
      "region_id": "test-region",
      "status": "Running",
      "type": "Dedicated"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
