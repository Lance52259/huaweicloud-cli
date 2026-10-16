# ListMavenUser

Query the user list of self-hosted repos.

- Service: CodeArtsArtifact (CodeArtsArtifact)
- API Version: v2
- Request: `GET /cloudartifact/v5/repositories/users`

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
  --user_name
    optional    string    query    **Definition**:
    Username.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

```bash
hcloud CodeArtsArtifact ListMavenUser --cli-profile=profileName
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
  result.data.[N]
    array<string>    **Definition**
    User list.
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
        "created_time": "string",
        "created_user_id": "string",
        "created_user_name": "string",
        "domain_id": "string",
        "enabled": "string",
        "inner_repo_user_name": "string",
        "modified_time": "string",
        "modified_user_id": "string",
        "modified_user_name": "string",
        "region": "string",
        "repo_number": 0,
        "repo_user_name": "string",
        "status": "string",
        "user_id": "string",
        "user_name": "string",
        "user_type": "string"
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
