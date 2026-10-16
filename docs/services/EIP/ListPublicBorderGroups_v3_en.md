# ListPublicBorderGroups

Query the public pool group list, including the name and location information

- Service: EIP (EIP)
- API Version: v3
- Request: `GET /v3/{{project_id}}/eip/public-border-groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fields
    optional    string    query    Display in the form "fields=id&fields=name&..."
     Supported fields：publicip_pools/public_border_group
```

## Examples

```bash
hcloud EIP ListPublicBorderGroups/v3 --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  public_border_groups.[N].publicip_pools.[N]
    array<string>    public pool name
  public_border_groups.[N].public_border_group
    string    Grouping: Center or Edge
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "public_border_groups": [
    {
      "public_border_group": "center",
      "publicip_pools": [
        "5_bgp",
        "5_sbgp"
      ]
    },
    {
      "public_border_group": "az345",
      "publicip_pools": [
        "5_az345bgp"
      ]
    }
  ],
  "request_id": "4a06c169-cc67-4d94-a786-2d70ef09b100"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
