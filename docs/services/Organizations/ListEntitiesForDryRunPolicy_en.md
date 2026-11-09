# ListEntitiesForDryRunPolicy

This API is used to list all the entities (roots, OUs, and accounts) that the specified dry-run policy is attached to. It can be called only from the organization's management account or from a delegated administrator account of a cloud service.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/dry-run-policies/{{policy_id}}/attached-entities`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --policy_id
    required    string    path    Unique ID of the policy.
  --limit
    optional    integer    query    Maximum number of results on a page.
  --marker
    optional    string    query    Pagination marker.
```

## Examples

```bash
hcloud Organizations ListEntitiesForDryRunPolicy --cli-profile=profileName --policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  attached_entities.[N].name
    string    Name of the entity.
  attached_entities.[N].id
    string    Unique ID of the entity.
  attached_entities.[N].type
    string    Entity type. It can be account, organizational_unit, or root.
  page_info.next_marker
    string    Marker for the next set of results. If present, more output is available than is included in the current response. Use this value in the marker request parameter in a subsequent call to the operation to get the next part of the output. You should repeat this until the next_marker response element comes back as null.
  page_info.current_count
    integer    Number of items returned on the current page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "attached_entities": [
    {
      "id": "05261f923e80d3890f33c0056e9b3f80",
      "name": "paas_iam_573331",
      "type": "account"
    }
  ],
  "page_info": {
    "current_count": 100,
    "next_marker": "ou-taowxgy4xbme6m4x3c2iijbxw7yj8fcw"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
