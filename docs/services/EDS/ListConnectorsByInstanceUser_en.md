# ListConnectorsByInstanceUser

Querying the connector List by  user

- Service: EDS (EDS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/eds/instances/{{instance_id}}/connectors/user-connectors`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance id, which is the instance id of the enabled data exchange space.
  --limit
    optional    integer    query    Number of items displayed on each page. The maximum number is 999. If the number exceeds 999, only 999<br> is returned. (Current HUAWEI CLOUD specifications prevent a single-page return from being too large.)
  --offset
    optional    integer    query    Indicates the offset from which the query starts. The value of offset is greater than or equal to 0.
```

## Examples

```bash
hcloud EDS ListConnectorsByInstanceUser --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total
  entities.[N].connector_id
    string    Connector id
  entities.[N].connector_name
    string    Connector name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "entities": [
    {
      "connector_id": "string",
      "connector_name": "string"
    }
  ],
  "total": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
