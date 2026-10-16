# ListAuditSensitiveMasks

Querying a Privacy Data Masking Rule

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/{{instance_id}}/dbss/audit/sensitive/masks`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    ** Parameter description**:
    Instance ID. The value can be obtained from the ID field of the API for querying the instance list.
    ** Restrictions**:
    N/A
    ** Value range**:
    The value is subject to the value of the API for querying the instance list. The value contains 32 to 64 characters.
    ** Default value**:
    N/A
  --limit
    optional    string    query    **Definition**:
    Number of records queried on each page.
    ** Restrictions**:
    Only integers greater than 0 are supported.
    **Range**:
    Greater than 0 and less than or equal to 10000
    ** Default value**:
    The default value is 100.
  --offset
    optional    string    query    **Definition**:
    Pagination offset. The query starts from the next piece of data indexed by this parameter.
    ** Restrictions**:
    Only integers greater than or equal to 0 are supported.
    **Range**:
    Greater than or equal to 0
    ** Default value**:
    The default value is 0.
```

## Examples

```bash
hcloud DBSS ListAuditSensitiveMasks --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  rules.[N].id
    string    Rule ID.
  rules.[N].name
    string    Rule name.
  rules.[N].type
    string    Rule type.
    - BUILD_IN
    - USER_DEFINE
  rules.[N].regex
    string    Rule regular expression.
  rules.[N].mask_value
    string    Substitution value.
  rules.[N].status
    string    Rule status.
    - ON: enabled
    - OFF: disabled
  rules.[N].operate_time
    string    Operation time.
  total
    integer    Total number.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "rules": [
    {
      "id": "n34W2ngBo47GiyUSKOVl",
      "mask_value": "###",
      "name": "Passport NO.",
      "operate_time": "2030-01-01 00:00:06",
      "regex": "-",
      "status": "ON",
      "type": "BUILD_IN"
    },
    {
      "id": "nn4W2ngBo47GiyUSKOVP",
      "mask_value": "###",
      "name": "Military officer card NO.",
      "operate_time": "2030-01-01 00:00:05",
      "regex": "-",
      "status": "ON",
      "type": "BUILD_IN"
    },
    {
      "id": "nX4W2ngBo47GiyUSKOU9",
      "mask_value": "###",
      "name": "Ethnicity",
      "operate_time": "2030-01-01 00:00:04",
      "regex": "-",
      "status": "ON",
      "type": "BUILD_IN"
    },
    {
      "id": "mn4W2ngBo47GiyUSKOUO",
      "mask_value": "###",
      "name": "GPS Information",
      "operate_time": "2030-01-01 00:00:01",
      "regex": "-",
      "status": "ON",
      "type": "BUILD_IN"
    }
  ],
  "total": 6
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
