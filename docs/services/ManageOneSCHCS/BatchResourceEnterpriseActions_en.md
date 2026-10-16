# BatchResourceEnterpriseActions

Changing Enterprise Project in Batches.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/v1.0/batch/enterprise/action`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --actionRequest.[N].action
    optional    string    body    action.
  --actionRequest.[N].cloud_infra_id
    optional    string    body    resource cloudInfraID
  --actionRequest.[N].enterprise_project_id
    optional    string    body    enterprise_project_id.
  --actionRequest.[N].enterprise_project_name
    optional    string    body    enterprise_project_name.
  --actionRequest.[N].project_id
    optional    string    body    project_id.
  --actionRequest.[N].region_id
    optional    string    body    regionID
  --actionRequest.[N].resource_id
    optional    string    body    resource_id.
  --actionRequest.[N].resource_name
    optional    string    body    resource_name.
  --actionRequest.[N].resource_type
    optional    string    body    resource_type.
```

## Examples

1. Run `hcloud ManageOneSCHCS BatchResourceEnterpriseActions --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS BatchResourceEnterpriseActions --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "actionRequest": [
      {
        "action": "value",
        "cloud_infra_id": "value",
        "enterprise_project_id": "value",
        "enterprise_project_name": "value",
        "project_id": "value",
        "region_id": "value",
        "resource_id": "value",
        "resource_name": "value",
        "resource_type": "value"
      }
    ]
  }
}
```

```bash
hcloud ManageOneSCHCS BatchResourceEnterpriseActions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

No built-in error code data for this service.
