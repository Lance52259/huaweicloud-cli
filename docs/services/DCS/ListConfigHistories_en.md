# ListConfigHistories

Query the parameter modification record list of an instance, and support query by keyword

- Service: DCS (DCS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/instances/{{instance_id}}/config-histories`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --limit
    optional    integer    query    Number of records displayed on each page. The minimum value is **1**. The maximum value is **1000***. If this parameter is not specified, 10 records are displayed on each page by default.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
```

## Examples

```bash
hcloud DCS ListConfigHistories --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  history_num
    integer    Number of instance parameter modification records
  histories.[N].history_id
    string    history ID
  histories.[N].type
    string    type
  histories.[N].created_at
    string    create at
  histories.[N].status
    string    status
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "histories": [
    {
      "created_at": "2022-10-20T03:37:44.636Z",
      "history_id": "4ae8507f-7992-40e2-9928-41ccf1db4bdc",
      "status": "SUCCESS",
      "type": "config_param"
    }
  ],
  "history_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
