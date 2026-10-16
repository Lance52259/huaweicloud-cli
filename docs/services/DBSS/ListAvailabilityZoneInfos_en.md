# ListAvailabilityZoneInfos

Querying AZ Information

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v2/{{project_id}}/dbss/audit/availability-zone`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud DBSS ListAvailabilityZoneInfos --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  azs.[N].zone_name
    string    AZ name
  azs.[N].zone_number
    integer    AZ ID
  azs.[N].az_type
    string    AZ type
    - DEDICATED: public network
    - DEC: edge site
    - EDGE: dedicated
  azs.[N].alias
    string    Chinese alias of the AZ
  azs.[N].alias_us
    string    English alias of the AZ
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "azs": [
    {
      "alias": "AZ 2",
      "alias_us": "AZ2",
      "az_type": "normal",
      "zone_name": "cn-north-7b",
      "zone_number": 2
    },
    {
      "alias": "AZ 1",
      "alias_us": "AZ1",
      "az_type": "normal",
      "zone_name": "cn-north-7a",
      "zone_number": 1
    },
    {
      "alias": "AZ 3",
      "alias_us": "AZ3",
      "az_type": "normal",
      "zone_name": "cn-north-7c",
      "zone_number": 3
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
