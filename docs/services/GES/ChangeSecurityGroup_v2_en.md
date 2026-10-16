# ChangeSecurityGroup

This API is used to change the security group of a graph after the graph is created.

- Service: GES (GES)
- API Version: v2
- Request: `POST /v2/{{project_id}}/graphs/{{graph_id}}/sg/change`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --graph_id
    required    string    path    Graph ID
  --security_group_id
    required    string    body    ID of the target security group.
```

## Examples

```bash
hcloud GES ChangeSecurityGroup/v2 --cli-profile=profileName --project_id=value --graph_id=value --security_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  {*}
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.7000",
  "error_msg": "The graph does not exist or has been deleted."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
