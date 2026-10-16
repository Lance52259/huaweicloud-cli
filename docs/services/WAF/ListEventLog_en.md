# ListEventLog

This API is used to query the URL for downloading event logs.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/waf/event/dump`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --page
    optional    integer    query    **Definition**
    Page number of the data to be returned in a query.
    **Constraints**
    N/A
    **Range**
    The valid range of **page** depends on the total data volume and the value of **pagesize**. The value cannot be greater than the total number of pages.
    **Default Value**
    1
  --pagesize
    optional    integer    query    **Definition**
    Number of results per page in a query.
    **Constraints**
    N/A
    **Range**
    [0, Total data volume]
    **Default Value**
    10
```

## Examples

```bash
hcloud WAF ListEventLog --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of downloaded files for protection events.
  items.[N].source
    string    File source.
  items.[N].state
    string    File status.
  items.[N].description
    string    Event description.
  items.[N].id
    string    File ID.
  items.[N].filename
    string    File name.
  items.[N].obsname
    string    OBS file name.
  items.[N].tenantid
    string    Tenant ID.
  items.[N].start
    integer    Statistics collection start time.
  items.[N].end
    integer    Statistics collection end time
  items.[N].total
    integer    Total number of events.
  items.[N].url
    string    Link.
  items.[N].urltimestamp
    integer    URL update timestamp.
  items.[N].timestamp
    integer    File generation timestamp.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "description": "This API is used to export protection events.",
      "end": 1694131199000,
      "filename": "security-events-202309.csv",
      "id": "event-export-1001",
      "obsname": "event-logs-bucket/202309",
      "source": "security-center",
      "start": 1693526400000,
      "state": "completed",
      "tenantid": "tenant-8f7e6d5c",
      "timestamp": 1694214000000,
      "total": 1560,
      "url": "https://obs-example.com/event-logs-bucket/202309/security-events-202309.csv?token=xxx",
      "urltimestamp": 1694217600000
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
