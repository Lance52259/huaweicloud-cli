# DeleteAuditAgentNew

Deleting a Database Agent

- Service: DBSS (DBSS)
- API Version: v1
- Request: `DELETE /v3/{{project_id}}/audit/{{instance_id}}/agents/{{agent_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agent_id
    required    string    path    **Definition**:
    Audit agent ID. The value can be obtained from the agent_id field in the API for obtaining the agent list.
    ** Restrictions**:
    N/A
    **Range**:
    The value is the same as the value of agent_id in the API for obtaining the agent list. The value is a string of 16 to 64 characters.
    ** Default value**:
    N/A
  --instance_id
    required    string    path    **Definition**:
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    ** Restrictions**:
    N/A
    **Range**:
    The value is subject to the value of the API for querying the instance list. The value contains 32 to 64 characters.
    ** Default value**:
    N/A
  --db_id
    required    string    query    **Definition**:
    Database ID, which can be obtained from the ID field of the API for querying the database list.
    ** Restrictions**:
    N/A
    **Range**:
    The value is subject to the value of the interface for querying the database list. The value contains 16 to 64 characters.
    ** Default value**:
    N/A
```

## Examples

```bash
hcloud DBSS DeleteAuditAgentNew --cli-profile=profileName --project_id=value --agent_id=value --instance_id=value --db_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  result
    string    Operation result.
    - **SUCCESS**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "SUCCESS"
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    {
      "error_code": "DBSS.00112233",
      "error_msg": "DBSS.00112233"
    }
  ],
  "encoded_authorization_message": "DBSS.00112233",
  "error_code": "DBSS.10020100",
  "error_msg": "DBSS.00112233"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
