# ListSimplifiedInstances

Obtaining Details About a Specified Instance

- Service: RDS (RDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/simplified-instances`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_ids.[N]
    required    array<string>    body    Instance ID set
```

## Examples

1. Run `hcloud RDS ListSimplifiedInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListSimplifiedInstances --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "instance_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud RDS ListSimplifiedInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "availability_zone_ids": [
        "cn-southwest-244a",
        "cn-southwest-244a"
      ],
      "current_actions": [
        "SHUTDOWN_SERVER"
      ],
      "engine_name": "postgresql",
      "engine_version": "14.6.0",
      "enterprise_project_id": "0",
      "frozen": false,
      "id": "5f2eb282c0e14346acfde50f91e6cc96in03",
      "instance_status": "shutdown",
      "name": "rds-41b5",
      "pay_model": "0",
      "read_only_instances": [],
      "spec_code": "rds.pg.n1.large.2.ha",
      "type": "Ha",
      "volume_size": 80,
      "volume_type": "CLOUDSSD"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
