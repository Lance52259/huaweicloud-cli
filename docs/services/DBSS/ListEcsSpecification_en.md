# ListEcsSpecification

This API is used to query ECS specifications.

- Service: DBSS (DBSS)
- API Version: v1
- Request: `GET /v1/{{project_id}}/dbss/audit/specification`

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
hcloud DBSS ListEcsSpecification --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  specification.[N].azs.[N]
    array<string>    AZ set to which the ECS specification belongs
  specification.[N].id
    string    Flavor ID
  specification.[N].level
    string    Specification level. The supported level depends on the site configuration.
    - entry: entry level
    - low: basic edition
    - medium: professional edition
    - high: advanced edition
  specification.[N].name
    string    Specifies the name of specifications.
  specification.[N].proxy
    integer    Number of databases that can be added to the specification
  specification.[N].ram
    integer    Memory
  specification.[N].vcpus
    integer    CPU
  specification.[N].az_type
    string    AZ type. The options are as follows:
    - DEDICATED: public network
    - DEC: edge site
    - EDGE: dedicated
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "specification": [
    {
      "azs": [
        "cn-cmcc1a-01"
      ],
      "id": "s2.xlarge.4",
      "level": "low",
      "name": "s2.xlarge.4",
      "proxy": 3,
      "ram": 16384,
      "vcpus": 4
    },
    {
      "azs": [
        "cn-cmcc1a-01"
      ],
      "id": "s2.2xlarge.4",
      "level": "medium",
      "name": "s2.2xlarge.4",
      "proxy": 6,
      "ram": 32768,
      "vcpus": 8
    },
    {
      "azs": [
        "cn-cmcc1a-01",
        "cn-cmcc1b-01"
      ],
      "id": "s3.4xlarge.4",
      "level": "high",
      "name": "s3.4xlarge.4",
      "proxy": 30,
      "ram": 65536,
      "vcpus": 16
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
