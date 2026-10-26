# ListEventTarget

This API is used to obtain the predefined target catalog of an event.

- Service: EG (EG)
- API Version: v1
- Request: `GET /v1/{{project_id}}/target-catalogs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fuzzy_label
    optional    string    query    Label of the event target. It is used for fuzzy match.
  --limit
    optional    integer    query    Number of records displayed on each page. The value must be within the range [1, 1000].
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to 0.
  --sort
    optional    string    query    Sorting mode of the query results.
  --support_types
    optional    array<string>    query    Supported type of the event target, which can be SUBSCRIPTION (event subscription) or FLOW (event flow).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EG ListEventTarget --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG ListEventTarget --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "fuzzy_label": "value",
    "limit": 1,
    "offset": 1,
    "sort": "value",
    "support_types": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EG ListEventTarget --cli-profile=profileName --cli-jsonInput=request.json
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
    string    ID of the event target catalog.
  items.[N].name
    string    Name of the event target catalog.
  items.[N].label
    string    Label of the event target catalog.
  items.[N].description
    string    Description of the event target catalog.
  items.[N].provider_type
    string    Provider type, which can be OFFICIAL (official cloud service event target) and CUSTOM (third-party event target).
  items.[N].parameters.[N].name
    string    Name of the target parameter.
  items.[N].parameters.[N].label
    string    Label of the target parameter.
  items.[N].parameters.[N].metadata
    object    Metadata of the target parameter, for example, whether the parameter is mandatory and which text box type is used.
  items.[N].created_time
    string    UTC time when the catalog is created.
  items.[N].updated_time
    string    UTC time when the catalog is updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "created_time": "2021-12-09 09:00:00",
      "description": "FunctionGraph.",
      "id": "3a0ee4f3-78a4-4123-80a3-7455e37f64e3",
      "label": "FunctionGraph.",
      "name": "hc.functionGraph",
      "parameters": [
        {
          "label": "Function URN.",
          "metadata": {},
          "name": "urn"
        }
      ],
      "provider_type": "OFFICIAL",
      "updated_time": "2021-12-09 09:00:00"
    }
  ],
  "size": 1,
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
