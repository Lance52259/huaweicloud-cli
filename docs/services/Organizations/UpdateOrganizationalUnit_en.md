# UpdateOrganizationalUnit

This API is used to rename the specified OU. After an OU is renamed, its ID does not change, its child OUs and accounts remain in place, and any attached policies of the OU remain unchanged. This API can be called only from the organization's management account.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `PATCH /v1/organizations/organizational-units/{{organizational_unit_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --organizational_unit_id
    required    string    path    Unique ID of an OU.
  --name
    required    string    body    Name to be assigned to the new OU.
```

## Examples

```bash
hcloud Organizations UpdateOrganizationalUnit --cli-profile=profileName --organizational_unit_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  organizational_unit.id
    string    Unique ID of an OU.
  organizational_unit.urn
    string    Uniform resource name of the OU.
  organizational_unit.name
    string    OU name.
  organizational_unit.created_at
    string    Time when the OU was created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "organizational_unit": {
    "created_at": "2022-09-23T07:27:28Z",
    "id": "ou-taowxgy4xbme6m4x3c2iijbxw7yj8fcw",
    "name": "autoOU0923152729270Pkgk",
    "urn": "organizations::0a6d25d23900d45c0faac010e0fb4de0:ou:o-fhkmi6mek7wlqdp6nideqhb47qwtjdsv/ou-fi0rv9jbjgc6nifokh65jjo8c24fnujv"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
