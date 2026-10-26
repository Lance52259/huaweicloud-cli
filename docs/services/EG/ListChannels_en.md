# ListChannels

This API is used to obtain the list of event channels, including system and custom channels.

- Service: EG (EG)
- API Version: v1
- Request: `GET /v1/{{project_id}}/channels`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    Enterprise project ID for exact match.
  --fuzzy_name
    optional    string    query    Name of the event channel. It is used for fuzzy match.
  --limit
    optional    integer    query    Number of records displayed on each page. The value must be within the range [1, 1000].
  --name
    optional    string    query    Name of the event channel. It is used for exact match.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --provider_type
    optional    string    query    Type of the provider.
  --sort
    optional    string    query    Sorting mode of the query results.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EG ListChannels --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG ListChannels --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "fuzzy_name": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "provider_type": "value",
    "sort": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EG ListChannels --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Total number of records.
  size
    integer    Number of records displayed on the current page.
  items.[N].id
    string    ID of the event channel.
  items.[N].name
    string    Name of the event channel.
  items.[N].description
    string    Description of the event channel.
  items.[N].provider_type
    string    Event channel provider type, which can be OFFICIAL (official event channel), CUSTOM (custom event channel), or PARTNER (partner event channel).
  items.[N].created_time
    string    UTC time when the event channel is created.
  items.[N].updated_time
    string    UTC time when the event channel is updated.
  items.[N].enterprise_project_id
    string    Enterprise project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "created_time": "2021-12-09 09:00:00",
      "description": "first channel",
      "enterprise_project_id": "string",
      "id": "bd14144e-8f3c-43d6-bdfd-bf09b52c2b96",
      "name": "channel",
      "provider_type": "CUSTOM",
      "updated_time": "2021-12-09 09:00:00"
    }
  ],
  "size": 1,
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
