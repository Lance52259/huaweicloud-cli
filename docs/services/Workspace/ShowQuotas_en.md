# ShowQuotas

Console Framework and WKSDesktopManager call this API to query tenant quotas.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/quotas`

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
hcloud Workspace ShowQuotas --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N]
    array<string>    Quota resources, excluding the maximum and minimum limits.
  site_quotas.[N]
    array<string>    Quota of a single site.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "quota": 10,
        "type": "general_instances",
        "used": 3
      },
      {
        "quota": 500,
        "type": "volumes",
        "used": 33
      },
      {
        "quota": 21500,
        "type": "volume_gigabytes",
        "unit": "GB",
        "used": 2090
      },
      {
        "quota": 80,
        "type": "cores",
        "used": 10
      },
      {
        "quota": 100,
        "type": "Memory",
        "unit": "GB",
        "used": 19
      },
      {
        "quota": 10,
        "type": "gpu_instances",
        "used": 0
      },
      {
        "quota": 3000,
        "type": "users",
        "used": 29
      },
      {
        "quota": 10,
        "type": "policy_groups",
        "used": 0
      },
      {
        "quota": 80,
        "type": "Cores",
        "used": 0
      }
    ]
  },
  "site_quotas": [
    {
      "resources": [
        {
          "quota": 50,
          "type": "gpu_instances",
          "used": 0
        },
        {
          "quota": 500,
          "type": "ies_instances",
          "used": 0
        }
      ],
      "site_id": 147258369
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
