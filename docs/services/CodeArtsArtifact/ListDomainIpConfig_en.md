# ListDomainIpConfig

Query the tenant IP address whitelist.

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /cloudartifact/v5/domain/ipconfig`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --page_no
    optional    integer    query    **Definition**:
    Number of pages in a pagination query.
    **Constraints**:
    N/A
    **Value range**:
    1–2,147,483,647
    **Default value**:
    1
  --page_size
    optional    integer    query    **Definition**:
    Number of records on each page during the pagination query.
    **Constraints**:
    N/A
    **Value range**:
    1–100
    **Default value**:
    **10**
```

## Examples

```bash
hcloud CodeArtsArtifact ListDomainIpConfig --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    **Definition**
    Request status.
    **Range**
    **success**: The request is successful.
    **error**: The request fails.
  trace_id
    string    **Definition**
    Request ID, which uniquely identifies the current request.
    **Range**
    A string of digits and hyphens (-).
  result.total_records
    integer    **Definition**
    Total number of records.
    **Range**
    N/A.
  result.total_pages
    integer    **Definition**
    Total number of pages.
    **Range**
    N/A.
  result.data.[N].id
    integer    **Definition**
    **id**.
    **Range**
    N/A.
  result.data.[N].domain_id
    string    **Definition**
    Tenant ID.
    **Range**
    N/A.
  result.data.[N].region
    string    **Definition**
    Area.
    **Range**
    N/A.
  result.data.[N].type
    string    **Definition**
    Type.
    **Range**
    N/A.
  result.data.[N].value
    string    **Definition**
    IP address.
    **Range**
    N/A.
  result.data.[N].created
    integer    **Definition**
    Creation time.
    **Range**
    N/A.
  result.data.[N].updated
    integer    **Definition**
    Update time.
    **Range**
    N/A.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "data": [
      {
        "created": 0,
        "domain_id": "string",
        "id": 0,
        "region": "string",
        "type": "string",
        "updated": 0,
        "value": "string"
      }
    ],
    "total_pages": 0,
    "total_records": 0
  },
  "status": "success",
  "trace_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
