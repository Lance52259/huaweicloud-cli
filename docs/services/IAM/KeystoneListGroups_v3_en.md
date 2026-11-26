# KeystoneListGroups

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to list all user groups.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/groups`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    optional    string    query    Account ID. For details about how to obtain the account ID, see [Obtaining the Account ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --name
    optional    string    query    User group name, which must be less than or equal to 64 bytes. For details about how to obtain a user group name, see [Obtaining a User Group Name](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
```

## Examples

```bash
hcloud IAM KeystoneListGroups/v3 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  groups.[N].description
    string    User group description.
  groups.[N].id
    string    User group ID.
  groups.[N].domain_id
    string    ID of the account to which the user group belongs.
  groups.[N].name
    string    User group name.
  groups.[N].links.self
    string    Resource link.
  groups.[N].links.previous
    string    Previous resource link.
  groups.[N].links.next
    string    Next resource link.
  groups.[N].create_time
    integer    Time when the user group was created.
  links.self
    string    Resource link.
  links.previous
    string    Previous resource link.
  links.next
    string    Next resource link.
  total_number
    integer    Total number of user groups that meet the query conditions.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "groups": [
    {
      "create_time": 1536293929624,
      "description": "IAMDescription",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "id": "5b050baea9db472c88cbae67e8d69726",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/groups/5b050baea9db472c88cbae67e8d69726"
      },
      "name": "IAMGroupA"
    },
    {
      "create_time": 1578107542861,
      "description": "IAMDescription",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "id": "07609e7eb200250a3f7dc003cb7a4e2d",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/groups/07609e7eb200250a3f7dc003cb7a4e2d"
      },
      "name": "IAMGroupB"
    }
  ],
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.huaweicloud.com/v3/groups"
  },
  "total_number": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
