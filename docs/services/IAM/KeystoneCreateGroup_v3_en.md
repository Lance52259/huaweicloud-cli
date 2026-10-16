# KeystoneCreateGroup

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to create a user group.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `POST /v3/groups`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --group.name
    required    string    body    User group name, which must be less than or equal to 64 bytes.
  --group.description
    optional    string    body    User group description, which must be less than or equal to 255 bytes.
  --group.domain_id
    optional    string    body    Account ID. For details about how to obtain the account ID, see [Obtaining the Account ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
```

## Examples

```bash
hcloud IAM KeystoneCreateGroup/v3 --cli-profile=profileName --group.name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

```text
  group.description
    string    User group description.
  group.id
    string    User group ID.
  group.domain_id
    string    ID of the account to which the user group belongs.
  group.name
    string    User group name.
  group.links.self
    string    Resource link.
  group.create_time
    integer    Time when the user group was created.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "group": {
    "create_time": 1578969208707,
    "description": "IAMDescription",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "id": "077a4c7bcd8010d53fb7c003e9d966c2",
    "links": {
      "self": "https://iam.myhuaweicloud.com/v3/groups/077a4c7bcd8010d53fb7c003e9d966c2"
    },
    "name": "IAMGroup"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
