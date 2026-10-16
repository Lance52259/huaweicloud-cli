# ShowAuditLog

Query audit logs for data assets

- Service: EDS (EDS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/eds/instances/{{instance_id}}/connectors/{{connector_id}}/audit-logs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --connector_id
    required    string    path    Connector id, specifies the id of the connector under the data exchange space
  --instance_id
    required    string    path    Instance id, which is the instance id of the enabled data exchange space.
  --action
    optional    string    query    Execution action filtering
  --connector_keywords
    optional    string    query    Connector name filtering keyword.
  --end_time
    optional    string    query    End Time
  --limit
    optional    integer    query    Number of items displayed on each page. The maximum number is 999. If the number exceeds 999, only 999<br> is returned. (Current HUAWEI CLOUD specifications prevent a single-page return from being too large.)
  --offset
    optional    integer    query    Indicates the offset from which the query starts. The value of offset is greater than or equal to 0.
  --start_time
    optional    string    query    Occurrence time
  --user_keywords
    optional    string    query    User name filtering keyword
```

## Examples

1. Run `hcloud EDS ShowAuditLog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EDS ShowAuditLog --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "connector_id": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "action": "value",
    "connector_keywords": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value",
    "user_keywords": "value"
  }
}
```

```bash
hcloud EDS ShowAuditLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of records.
  rows.[N].audit_log_id
    string    Log id
  rows.[N].resource_id
    string    Resource id
  rows.[N].resource_name
    string    Resource name
  rows.[N].customer_user_id
    string    User id of consumer connector
  rows.[N].customer_user_name
    string    User name of consumer connector
  rows.[N].customer_connector_id
    string    Consumer connector id
  rows.[N].customer_connector_name
    string    Consumer connector name
  rows.[N].happend_time
    string    Occurrence time
  rows.[N].action
    string    Restrict the operation.
  rows.[N].description.{*}
    string    Extended attribute
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rows": [
    {
      "action": "VIEW",
      "audit_log_id": "string",
      "customer_connector_id": "string",
      "customer_connector_name": "string",
      "customer_user_id": "string",
      "customer_user_name": "string",
      "description": {
        "{*}": "string"
      },
      "happend_time": "string",
      "resource_id": "string",
      "resource_name": "string"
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
