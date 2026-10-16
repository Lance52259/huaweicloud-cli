# ShowDomainAllResourceCount

This API is used to obtain the resources via SecMaster connector.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v1/resource-manager/domains/{{domain_id}}/all-resources/{{region_id}}/{{resource_type}}/count`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    **Definition**
    Account ID. Obtain the value by calling the IAM API for querying IAM user details.
    **Constraints**
    N/A
    **Range**
    The value is subject to the IAM API for querying IAM user details.
    **Default value**
    N/A
  --region_id
    required    string    path    **Definition**
    Use the current region ID.
    **Constraints**
    N/A
    **Range**
    Use the current region ID.
    **Default value**
    Use the current region ID.
  --resource_type
    required    string    path    **Definition**
    Resource type.
    **Constraints**
    N/A
    **Range**
     - cloudservers: audit
     - dbEncrypt: encryption
     - dbOm: O&M
    **Default value**
    N/A
```

## Examples

```bash
hcloud DBSS ShowDomainAllResourceCount --cli-profile=profileName --domain_id=value --region_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 10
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
