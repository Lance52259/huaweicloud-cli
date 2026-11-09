# KeystoneUpdateGroup

This API is provided for the [administrator](https://support.huaweicloud.com/en-us/usermanual-iam/iam_01_0001.html) to update user group information.

 The API can be called using both the global endpoint and region-specific endpoints. For IAM endpoints, see [Regions and Endpoints](https://developer.huaweicloud.com/en-us/endpoint?IAM).

- Service: IAM (IAM)
- API Version: v3
- Request: `PATCH /v3/groups/{{group_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --group_id
    required    string    path    User group ID. For details about how to obtain a user group ID, see [Obtaining a User Group ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --group.description
    optional    string    body    User group description, which must be less than or equal to 255 bytes. Either name or description must be specified.
  --group.domain_id
    optional    string    body    Account ID. For details about how to obtain the account ID, see [Obtaining the Account ID](https://support.huaweicloud.com/en-us/api-iam/iam_17_0002.html).
  --group.name
    optional    string    body    User group name, which must be less than or equal to 64 bytes. Either name or description must be specified.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IAM KeystoneUpdateGroup/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IAM KeystoneUpdateGroup/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "group": {
      "description": "IAMDescription",
      "domain_id": "d78cbac186b744899480f25bd022f468",
      "name": "IAMGroup"
    }
  },
  "path": {
    "group_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IAM KeystoneUpdateGroup/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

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

### Successful response example (HTTP 200)

```json
{
  "group": {
    "create_time": 1578969360636,
    "description": "IAMDescription",
    "domain_id": "d78cbac186b744899480f25bd022f468",
    "id": "077a4da48a00251f3f9dc0032103400f",
    "links": {
      "self": "https://iam.myhuaweicloud.com/v3/groups/077a4da48a00251f3f9dc0032103400f"
    },
    "name": "IAMGroup"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
