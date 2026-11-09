# ListAttachedAgencyPoliciesV5

This API is used to query all identity policies attached to a specified agency or trust agency.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/agencies/{{agency_id}}/attached-policies`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --agency_id
    required    string    path    Agency or trust agency ID. The value contains 1 to 64 characters, including only letters, digits, and hyphens (-).
  --limit
    optional    integer    query    Number of records displayed on each page. The value ranges from 1 to 200. The default value is 100.
  --marker
    optional    string    query    Pagination marker. The value contains 4 to 400 characters, including only letters, digits, and the following special characters: +/=-_
```

## Examples

```bash
hcloud IAM ListAttachedAgencyPoliciesV5/v5 --cli-profile=profileName --agency_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  attached_policies.[N].policy_name
    string    Identity policy name. The value contains 1 to 128 characters, including only letters, digits, and the following special characters: _+=.@-
  attached_policies.[N].policy_id
    string    Identity policy ID. The value contains 1 to 64 characters, including only letters, digits, and hyphens (-).
  attached_policies.[N].urn
    string    Uniform resource name.
  attached_policies.[N].attached_at
    string    Time when an identity policy is attached.
  page_info.next_marker
    string    If this parameter exists, there are subsequent items that are not displayed in the current response body. The value can be used as the pagination marker parameter for the next request to obtain information about the next page. This API can be repeatedly called until this field does not exist.
  page_info.current_count
    integer    Number of items returned on this page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "attached_policies": [
    {
      "attached_at": "2023-09-25T09:31:44.935Z",
      "policy_id": "string",
      "policy_name": "name",
      "urn": "iam::accountid:policy:name"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "marker"
  }
}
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
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
