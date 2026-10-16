# ListDedicatedHostTypes

This API is used to query available DeH types in an AZ.

- Service: DeH (DeH)
- API Version: v1
- Request: `GET /v1.0/{{project_id}}/availability-zone/{{availability_zone}}/dedicated-host-types`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    required    string    path    AZ。
  --limit
    optional    string    query    The query returns the number of DeH Types lists on the current page.
  --marker
    optional    string    query    The host_type of the last host on a page is used as the pagination mark.
```

## Examples

```bash
hcloud DeH ListDedicatedHostTypes --cli-profile=profileName --project_id=value --availability_zone=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  dedicated_host_types.[N].host_type
    string    -
  dedicated_host_types.[N].host_type_name
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "dedicated_host_types": [
    {
      "host_type": "General",
      "host_type_name": "General Computing"
    },
    {
      "host_type": "m1",
      "host_type_name": "Memory-optimized"
    },
    {
      "host_type": "h2",
      "host_type_name": "High performance"
    },
    {
      "host_type": "d1",
      "host_type_name": "Disk intensive"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
