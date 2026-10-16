# UpdateLogicalClusterPlan

This API is used to edit a logical cluster adding or deleting plan.

- Service: DWS (DWS)
- API Version: v2
- Request: `PUT /v1/{{project_id}}/clusters/{{cluster_id}}/logical-cluster-plans/{{plan_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID.
  --plan_id
    required    string    path    Logical Cluster Add/Delete Plan ID.
  --actions.[N].id
    optional    string    body    Update the ID of the add/delete action of the logical cluster.
  --actions.[N].strategy
    optional    string    body    Cron policy expression for updating the adding or deleting plan behavior of a logical cluster.
  --actions.[N].type
    optional    string    body    Indicates the action type of the logical cluster adding or deletion plan. The value can be create or delete.
```

## Examples

1. Run `hcloud DWS UpdateLogicalClusterPlan --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DWS UpdateLogicalClusterPlan --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "actions": [
      {
        "id": "value",
        "strategy": "value",
        "type": "value"
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "plan_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWS UpdateLogicalClusterPlan --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    Error Code
  error_msg
    string    Error information
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_code": "DWS.0000",
  "error_msg": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
