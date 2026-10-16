# CreateOrganizationalUnit

This API is used to create an OU in a root or a parent OU. An OU is a container of accounts. It enables you to group your accounts to apply policies based on your business requirements. This API can be called only from the organization's management account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `POST /v1/organizations/organizational-units`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --name
    required    string    body    Name to be assigned to the new OU.
  --parent_id
    required    string    body    Unique ID of the root or OU in which you want to create a new OU.
  --tags.[N].key
    optional    string    body    Identifier or name of the tag key.
  --tags.[N].value
    optional    string    body    String value associated with the tag key. You can set the tag value to an empty string, but cannot set it to NULL.
```

## Examples

1. Run `hcloud Organizations CreateOrganizationalUnit --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations CreateOrganizationalUnit --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "name": "value",
    "parent_id": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  }
}
```

```bash
hcloud Organizations CreateOrganizationalUnit --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "organizational_unit": {
    "created_at": "2022-09-23T07:27:28Z",
    "id": "ou-fi0rv9jbjgc6nifokh65jjo8c24fnujv",
    "name": "autoOU0923152728692gqQc",
    "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:ou:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/ou-fi0rv9jbjgc6nifokh65jjo8c24fnujv"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
