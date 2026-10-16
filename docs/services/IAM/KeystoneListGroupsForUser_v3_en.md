# KeystoneListGroupsForUser

This API can be used by the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to query the groups of a specified IAM user or used by an IAM user to query their own groups.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `GET /v3/users/{{user_id}}/groups`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --user_id
    required    string    path    IAM user ID. For details about how to obtain a user ID, see [Obtaining a Project Name and ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
```

## Examples

```bash
hcloud IAM KeystoneListGroupsForUser/v3 --cli-profile=profileName --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "groups": [
    {
      "create_time": 1578107542861,
      "description": "",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "id": "07609e7eb200250a3f7dc003cb7a4e2d",
      "links": {
        "next": null,
        "previous": null,
        "self": "https://iam.huaweicloud.com/v3/groups/07609e7eb200250a3f7dc003cb7a4e2d"
      },
      "name": "IAMGroup"
    }
  ],
  "links": {
    "next": null,
    "previous": null,
    "self": "https://iam.huaweicloud.com/v3/users/076837351e80251c1f0fc003afe43c7e/groups"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
