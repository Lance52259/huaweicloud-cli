# ListEvents

This API is used to obtain the event information recorded in the system. This API is used when you need to query the event records recorded in the system when monitoring the system status, locating faults, or auditing. Before using this API, ensure that you have the required permission and the event records exist in the system. After the query, the API returns the event list, including the event ID, type, time, and description. If you do not have the required permission, the event record does not exist, or the query parameter is incorrect, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    query    **Definition**: Name of the resource where the event is generated.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --resource
    required    string    query    **Definition**: Type of the resource where the event is generated. The value can be **pools**, indicating the resource pool.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --continue
    optional    string    query    **Definition**: Marker of the previous page in pagination query. The value is a UUID string. This parameter is left blank when the first page is queried.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --limit
    optional    integer    query    **Definition**: Maximum number of records on each page. If this parameter is left blank or set to **0**, 500 records are returned by default. A maximum of 500 records are allowed on each page.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --since
    optional    integer    query    **Definition**: Timestamp of the event start time.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --type
    optional    string    query    **Definition**: Event type.
    **Constraints**: N/A
    **Range**
    - **Normal**
    - **Warning**
    **Default Value**: N/A
  --until
    optional    integer    query    **Definition**: Timestamp of the event end time.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListEvents --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListEvents --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "continue": "value",
    "limit": 1,
    "name": "value",
    "resource": "value",
    "since": 1,
    "type": "value",
    "until": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListEvents --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**: API version.
    **Range**:
    - **v1**
  kind
    string    **Definition**: Resource type.
    **Range**:
    - **EventList**: event list
  metadata.continue
    string    **Definition**: Pagination marker.
    **Range**: N/A
  metadata.remainingItemCount
    integer    **Definition**: Number of remaining records on the current page.
    **Range**: N/A
  items.[N].apiVersion
    string    **Definition**: API version.
    **Range**:
    - **v1**
  items.[N].kind
    string    **Definition**: Resource type.
    **Range**:
    - **Event**: event
  items.[N].type
    string    **Definition**: Event type.
    **Range**:
    - **Normal**: normal event
    - **Warning**: abnormal event
  items.[N].firstTimestamp
    string    **Definition**: Time when an event occurs for the first time.
    **Range**: N/A
  items.[N].lastTimestamp
    string    **Definition**: Time when an event occurs for the last time.
    **Range**: N/A
  items.[N].count
    integer    **Definition**: Number of consecutive occurrences of an event.
    **Range**: N/A
  items.[N].reason
    string    **Definition**: Cause of an event.
    **Range**: N/A
  items.[N].message
    string    **Definition**: Event details.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v1",
  "items": [
    {
      "apiVersion": "v1",
      "count": 1,
      "firstTimestamp": "2022-12-30T02:16:19Z",
      "kind": "Event",
      "lastTimestamp": "2022-12-30T02:16:19Z",
      "message": "Pool resources status changed, available/abnormal/creating/deleting count from 1/0/0/0 to 0/1/0/0, timestamp: 1672366579.",
      "reason": "PoolResourcesStatusChange",
      "type": "Warning"
    },
    {
      "apiVersion": "v1",
      "count": 1,
      "firstTimestamp": "2023-01-02T09:02:45Z",
      "kind": "Event",
      "lastTimestamp": "2023-01-02T09:02:45Z",
      "message": "Pool resources status changed, available/abnormal/creating/deleting count from 0/1/0/0 to 1/0/0/0, timestamp: 1672650165.",
      "reason": "PoolResourcesStatusChange",
      "type": "Normal"
    },
    {
      "apiVersion": "v1",
      "count": 1,
      "firstTimestamp": "2023-01-16T06:55:35Z",
      "kind": "Event",
      "lastTimestamp": "2023-01-16T06:55:35Z",
      "message": "Pool status changed, from Running to Abnormal, details: .",
      "reason": "PoolStatusChange",
      "type": "Warning"
    },
    {
      "apiVersion": "v1",
      "count": 1,
      "firstTimestamp": "2023-01-16T06:57:51Z",
      "kind": "Event",
      "lastTimestamp": "2023-01-16T06:57:51Z",
      "message": "Pool resources status changed, available/abnormal/creating/deleting count from 1/0/0/0 to 0/1/0/0, timestamp: 1673852271.",
      "reason": "PoolResourcesStatusChange",
      "type": "Warning"
    },
    {
      "apiVersion": "v1",
      "count": 1,
      "firstTimestamp": "2023-01-29T02:29:04Z",
      "kind": "Event",
      "lastTimestamp": "2023-01-29T02:29:04Z",
      "message": "Pool status changed, from Abnormal to Running.",
      "reason": "PoolStatusChange",
      "type": "Normal"
    }
  ],
  "kind": "EventList",
  "metadata": {
    "continue": "52eddc13-cfad-42d3-aee4-92fea5813e7f"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ModelArts.50015001",
  "error_msg": "Pool {name} not found."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
