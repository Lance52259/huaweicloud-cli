# ListEntities

This API is used to list all the entities (roots, OUs, and accounts) in an organization. It can be called only from the organization's management account or from a member account that is a delegated administrator for a cloud service. You can filter entities you want to view by specifying the parent OU ID and child OU ID.

- Service: Organizations (Organizations)
- API Version: v1
- Request: `GET /v1/organizations/entities`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --child_id
    optional    string    query    Unique ID of the child node (OU).
  --limit
    optional    integer    query    Maximum number of results on a page.
  --marker
    optional    string    query    Pagination marker.
  --parent_id
    optional    string    query    Unique ID of the parent node (root OU or another OU).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Organizations ListEntities --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Organizations ListEntities --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "child_id": "value",
    "limit": 1,
    "marker": "value",
    "parent_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Organizations ListEntities --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  entities.[N].name
    string    Name of the entity.
  entities.[N].id
    string    Unique ID of the entity.
  entities.[N].type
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
  "entities": [
    {
      "id": "r-1ipjropk1htpbwsd9v06faef6ls48o",
      "name": "\u003eXm0g]]sW9KS2]kJ\u003cbToX\u003e1wu?S-?63MH]Of^D8CwZn\\L2qak7nd\u003ch5IkFlp^Nc5",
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
