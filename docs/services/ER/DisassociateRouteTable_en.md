# DisassociateRouteTable

This API is used to delete an association from the route table of an enterprise router for an attachment.

- Service: ER (ER)
- API Version: v3
- Request: `POST /v3/{{project_id}}/enterprise-router/{{er_id}}/route-tables/{{route_table_id}}/disassociate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --er_id
    required    string    path    Enterprise router ID
  --route_table_id
    required    string    path    Route table ID
  --attachment_id
    optional    string    body    Unique ID of the attachment
  --route_policy.export_policy_id
    optional    string    body    ID of the route policy that controls outbound traffic
```

## Examples

1. Run `hcloud ER DisassociateRouteTable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ER DisassociateRouteTable --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "attachment_id": "value",
    "route_policy": {
      "export_policy_id": "value"
    }
  },
  "path": {
    "er_id": "value",
    "project_id": "value",
    "route_table_id": "value"
  }
}
```

```bash
hcloud ER DisassociateRouteTable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
