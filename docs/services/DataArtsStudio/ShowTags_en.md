# ShowTags

Search query label pagination display

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `POST /v3/{{project_id}}/datamap/tags/search`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance
    required    string    header    Instance id
  --create_user
    optional    string    body    create user
  --end
    optional    string    body    endTime
  --limit
    optional    integer    body    limit
  --name
    optional    string    body    name
  --offset
    optional    integer    body    offset
  --sort_by
    optional    string    body    sort by
  --sort_order
    optional    string    body    sort order
  --start
    optional    string    body    startTime
  --tag_ids.[N]
    optional    array<string>    body    tag id
  --type
    optional    string    body    type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ShowTags --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ShowTags --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "create_user": "string",
    "end": 1681788869816,
    "limit": 10,
    "name": "test11",
    "offset": 1,
    "sort_by": "createTime",
    "sort_order": "desc",
    "start": 1681788869816,
    "tag_ids": [
      {}
    ],
    "type": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ShowTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  limit
    integer    limit
  offset
    integer    offset
  count
    integer    count
  quota
    integer    quota
  tags.[N].name
    string    -
  tags.[N].description
    string    -
  tags.[N].tag_id
    string    -
  tags.[N].create_time
    integer    -
  tags.[N].update_time
    integer    -
  tags.[N].create_user
    string    -
  tags.[N].domain_id
    string    -
  tags.[N].instance_id
    string    -
  tags.[N].project_id
    string    -
  tags.[N].create_user_id
    string    -
  total
    integer    total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "limit": 10,
  "offset": 1,
  "quota": 100,
  "tags": [
    {
      "create_time": 1686383176612,
      "create_user": "ei_dayu_y00321344_01",
      "create_user_id": "0833a573fe80d5401f6dc010a775569a",
      "description": "",
      "domain_id": "0833a5736980d53b0f22c0102ffcbfc0",
      "instance_id": "dd97167b873d4a79b2aad54d4370a3bc",
      "name": "test1123",
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "tag_id": "8a94819c88a43c190188a4452ba40006",
      "update_time": 1686383176612
    }
  ],
  "total": 11
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
