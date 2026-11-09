# DescribeGroups

This API is used to query details about specified user groups in batches. This API can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: IdentityCenterStore (IdentityCenterStore)
- API Version: v1
- Request: `POST /v1/identity-stores/{{identity_store_id}}/groups/batch-query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    Security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
  --identity_store_id
    required    string    path    Globally unique ID of an identity source.
  --group_ids.[N]
    required    array<string>    body    List of unique user group IDs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IdentityCenterStore DescribeGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IdentityCenterStore DescribeGroups --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "group_ids": [
      {}
    ]
  },
  "path": {
    "identity_store_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IdentityCenterStore DescribeGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  groups.[N].description
    string    Group description.
  groups.[N].display_name
    string    Display name of a group.
  groups.[N].external_id
    string    Identifier assigned by an external identity source to a resource.
  groups.[N].external_ids.[N].id
    string    Resource ID issued by an external identity provider.
  groups.[N].external_ids.[N].issuer
    string    Issuer of an external ID.
  groups.[N].group_id
    string    Globally unique ID of an IAM Identity Center group in the identity source.
  groups.[N].identity_store_id
    string    Globally unique ID of an identity source.
  groups.[N].created_at
    integer    Creation timestamp.
  groups.[N].created_by
    string    Creator.
  groups.[N].updated_at
    integer    Update timestamp.
  groups.[N].updated_by
    string    Updater.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "created_at": 1753794050369,
    "created_by": "9ec6f4f5dd28485cbcdd9804c5428331",
    "description": "description",
    "display_name": "group test",
    "group_id": "749aa4a2-6774-4fbb-aefa-94c68cxxxx1",
    "identity_store_id": "d-a23adaxxxx",
    "updated_at": 1753794050369,
    "updated_by": "9ec6f4f5dd28485cbcdd9804c5428331"
  }
]
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
