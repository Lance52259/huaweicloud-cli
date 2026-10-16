# ShowDomainQuota

This API is used to query the quotas of a specified account.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3.0/OS-QUOTA/domains/{{domain_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID. For details about how to obtain the account ID, see [Obtaining Account, IAM User, Group, Project, and Agency Information](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --type
    optional    string    query    Type of the quota you want to query. The options include: user, group, idp, agency, policy, assigment_group_mp, assigment_agency_mp, assigment_group_ep, assigment_user_ep and mapping.
```

## Examples

```bash
hcloud IAM ShowDomainQuota/v3 --cli-profile=profileName --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  quotas.resources.[N].max
    integer    Maximum quota.
  quotas.resources.[N].min
    integer    Minimum quota.
  quotas.resources.[N].quota
    integer    Current quota.
  quotas.resources.[N].type
    string    Quota type.
  quotas.resources.[N].used
    integer    Used quota.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "quotas": {
    "resources": [
      {
        "max": 1000,
        "min": 50,
        "quota": 50,
        "type": "user",
        "used": 10
      },
      {
        "max": 300,
        "min": 10,
        "quota": 20,
        "type": "group",
        "used": 8
      },
      {
        "max": 20,
        "min": 10,
        "quota": 10,
        "type": "idp",
        "used": 9
      },
      {
        "max": 300,
        "min": 10,
        "quota": 50,
        "type": "agency",
        "used": 12
      },
      {
        "max": 300,
        "min": 128,
        "quota": 200,
        "type": "policy",
        "used": 8
      },
      {
        "max": 500,
        "min": 50,
        "quota": 200,
        "type": "assigment_group_mp",
        "used": 8
      },
      {
        "max": 500,
        "min": 50,
        "quota": 200,
        "type": "assigment_agency_mp",
        "used": 8
      },
      {
        "max": 5000,
        "min": 50,
        "quota": 500,
        "type": "assigment_group_ep",
        "used": 8
      },
      {
        "max": 5000,
        "min": 50,
        "quota": 500,
        "type": "assigment_user_ep",
        "used": 8
      }
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "IAM.0007",
  "error_msg": "Request parameter %(key)s is invalid."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "IAM.0002",
  "error_msg": "You are not authorized to perform the requested action."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "IAM.0004",
  "error_msg": "Could not find %(target)s: %(target_id)s."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "IAM.0006",
  "error_msg": "An unexpected error prevented the server from fulfilling your request."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
