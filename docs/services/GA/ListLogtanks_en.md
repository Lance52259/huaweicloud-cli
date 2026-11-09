# ListLogtanks

This API is used to query logs.

- Service: GA (GA)
- API Version: v1
- Request: `GET /v1/logtanks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --id
    optional    string    query    Specifies the resource ID.
  --limit
    optional    integer    query    Specifies the number of resources on each page. If this parameter is not specified, the default value is **500**.
  --marker
    optional    string    query    Specifies the ID of the resource from which pagination query starts, that is, the ID of the last resource on the previous page. If the parameter is not specified, only resources on the first page are queried.
    This parameter must be used together with **limit**.
  --resource_ids
    optional    array    query    Specifies the resource IDs.
  --resource_type
    optional    string    query    The type of the resource interconnected with LTS.
    Range:
    **LISTENER**: Listeners
  --status
    optional    string    query    Specifies the resource status. The value can be one of the following:
    - **ACTIVE**: The resource is running.
    - **PENDING**: The status is to be determined.
    - **ERROR**: Failed to create the resource.
    - **DELETING**: The resource is being deleted.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GA ListLogtanks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GA ListLogtanks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "id": "value",
    "limit": 1,
    "marker": "value",
    "resource_ids": [
      "value1"
    ],
    "resource_type": "value",
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GA ListLogtanks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  logtanks.[N].id
    string    Specifies the log ID.
  logtanks.[N].domain_id
    string    Specifies the tenant ID.
  logtanks.[N].project_id
    string    Specifies the project ID.
  logtanks.[N].resource_type
    string    The type of the resource interconnected with LTS.
    Range:
    **LISTENER**: Listeners
  logtanks.[N].resource_id
    string    Specifies the ID of the resource for which LTS is enabled.
  logtanks.[N].log_group_id
    string    Specifies the log group ID.
  logtanks.[N].log_stream_id
    string    Specifies the log stream ID.
  logtanks.[N].status
    string    Specifies the provisioning status. The value can be one of the following:
    - **ACTIVE**: The resource is running.
    - **PENDING**: The status is to be determined.
    - **ERROR**: Failed to create the resource.
    - **DELETING**: The resource is being deleted.
  logtanks.[N].created_at
    string    Specifies the time when the log was created.
  logtanks.[N].updated_at
    string    Specifies the time when the log was updated.
  page_info.next_marker
    string    Specifies the marker of the next page. If this parameter is left empty, the resource is on the last page.
  page_info.current_count
    integer    Specifies the number of resources on the current list.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "logtanks": [
    {
      "created_at": "2019-01-08T01:21:37Z",
      "domain_id": "99a3fff0d03c428eac3678da6a7d0f24",
      "id": "ac1bf54f-6a23-4074-af77-800648d25bc8",
      "log_group_id": "0b43cca4-a11a-4444-8ac5-2feee53a48ab",
      "log_stream_id": "43afe287-2a2d-4bf2-a67d-8a027b9ed80c",
      "project_id": "644056c6947343d498427218e271b545",
      "resource_id": "78d425da-4d5f-422f-b13b-40aa3f49bc55",
      "resource_type": "LISTENER",
      "status": "ACTIVE",
      "updated_at": "2019-01-08T01:21:37Z"
    }
  ],
  "page_info": {
    "current_count": 10,
    "next_marker": "09e86f09-03fc-440e-8132-03f3e149e979"
  },
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
