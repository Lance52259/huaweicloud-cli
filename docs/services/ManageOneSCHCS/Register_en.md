# Register

create a instance of resource.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcvpc/register`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --regions.[N].region_id
    optional    string    body    -
  --regions.[N].services.[N]
    optional    array<string>    body    -
```

## Examples

1. Run `hcloud ManageOneSCHCS Register --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS Register --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "regions": [
      {
        "region_id": "value",
        "services": [
          {}
        ]
      }
    ]
  }
}
```

```bash
hcloud ManageOneSCHCS Register --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
