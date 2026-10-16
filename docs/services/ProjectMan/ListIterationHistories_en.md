# ListIterationHistories

Viewing Historical Iteration Records

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/iterations/{{iteration_id}}/histories`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --iteration_id
    required    integer    path    Identifies a sprint.
  --limit
    optional    integer    query    Number of records on each page. The maximum value is 100.
  --offset
    optional    integer    query    Offset
```

## Examples

```bash
hcloud ProjectMan ListIterationHistories --cli-profile=profileName --iteration_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total
  histories.[N].iteration_id
    string    Iteration ID
  histories.[N].project_id
    string    Project ID
  histories.[N].operator.user_id
    string    Indicates the user UUID.
  histories.[N].operator.user_name
    string    User Name
  histories.[N].operator.nick_name
    string    Nickname
  histories.[N].operator.domain_id
    string    Indicates the tenant UUID.
  histories.[N].operator.domain_name
    string    Tenant Name
  histories.[N].operate
    string    Operation Type (Added, Modified, and Deleted)
  histories.[N].operate_time
    string    Operated
  histories.[N].details.[N].operate_field_name
    string    Changed Field
  histories.[N].details.[N].new_value
    string    Value After Operation
  histories.[N].details.[N].old_value
    string    Value Before Operation
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "histories": [
    {
      "details": [
        {
          "new_value": "2022-03-29",
          "old_value": "2022-02-29",
          "operate_field_name": "range"
        }
      ],
      "iteration_id": 123454,
      "operate": "Adding entities or relationships",
      "operate_time": "Pingzi",
      "operator": {
        "domain_id": "9b33eb1d219140fea54d3b5ac689b073",
        "domain_name": "devcloud_test",
        "nick_name": "Red Sea",
        "user_id": "0a938608ac00f2271f2ec01cccb94c19",
        "user_name": "Banna"
      },
      "project_id": "19274e1adffb4cc0b866ef6dd3ad0100"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
