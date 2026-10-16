# ListWhitelists

Querying whitelists

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/audit/{{instance_id}}/whitelists`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    **Definition**:
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    **Constraints**
    N/A
    **Range**:
    The value is subject to the value of the API for querying the instance list. The value contains 32 to 64 characters.
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records queried on each page.
    **Constraints**
    Only integers greater than  or equal 10 are supported.
    **Range**:
    Greater than  or equal 10 and less than or equal to 100
    **Default Value**:
    The default value is 100.
  --offset
    optional    integer    query    **Definition**:
    Pagination offset. The query starts after the offset of the first data record.
    **Constraints**
    Only integers greater than or equal to 0 are supported.
    **Range**:
    Greater than or equal to 0
    **Default Value**:
    The default value is 0.
```

## Examples

```bash
hcloud DBSS ListWhitelists --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total records.
  whitelists.[N].create_timestamp_ms
    integer    Creation time.
  whitelists.[N].db_ids.[N]
    array<string>    Database IDs.
  whitelists.[N].desc
    string    Description
  whitelists.[N].enabled
    boolean    Status. The options are as follows:
    - **true**: enabled
    - **false**: disabled
  whitelists.[N].id
    string    Record ID.
  whitelists.[N].sql
    string    SQL statement.
  whitelists.[N].update_timestamp_ms
    integer    Update time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 1,
  "whitelists": [
    {
      "create_timestamp_ms": 1755740468029,
      "db_ids": [],
      "desc": "",
      "enabled": true,
      "id": "JM1JypgBOOXTipG9cwk_",
      "sql": "select",
      "update_timestamp_ms": 1755740468029
    }
  ]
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
### Error response example (HTTP 401)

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
