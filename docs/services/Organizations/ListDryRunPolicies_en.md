# ListDryRunPolicies

This API is used to list all dry-run policies of an organization. If a resource ID (such as an OU ID or account ID) is specified, this API will return a list of policies attached to the resource. It can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/dry-run-policies`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language of the returned results.
  --attached_entity_id
    optional    string    query    Unique ID of the root, OU, or account.
  --limit
    optional    integer    query    Maximum number of results on a page.
  --marker
    optional    string    query    Pagination marker.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Organizations ListDryRunPolicies --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations ListDryRunPolicies --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "attached_entity_id": "value",
    "limit": 1,
    "marker": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Organizations ListDryRunPolicies --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  policies.[N].is_builtin
    boolean    A boolean value indicating whether the specified policy is a system policy. If the value is true, the policy is a system policy. You can attach the policy to roots, OUs, or accounts, but you cannot edit it.
  policies.[N].description
    string    Description of the policy.
  policies.[N].id
    string    Unique ID of the policy.
  policies.[N].urn
    string    Uniform resource name of the policy.
  policies.[N].name
    string    Name of the policy.
  policies.[N].type
    string    Policy type. It can be service_control_policy or tag_policy.
  page_info.next_marker
    string    Marker for the next set of results. If present, more output is available than is included in the current response. Use this value in the marker request parameter in a subsequent call to the operation to get the next part of the output. You should repeat this until the next_marker response element comes back as null.
  page_info.current_count
    integer    Number of items returned on the current page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 100,
    "next_marker": "ou-taowxgy4xbme6m4x3c2iijbxw7yj8fcw"
  },
  "policies": [
    {
      "description": "NFZ",
      "id": "p-M5lVaiMgFXD6Hmq6o4dvqbGk",
      "is_builtin": true,
      "name": "9`P41WII9Yn]",
      "type": "service_control_policy",
      "urn": "string"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
