# ShowAutoScalingHistory

This API is used to query historical records of auto scaling.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/auto-scaling/history`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --limit
    optional    string    query    Number of records to be queried. The default value is **20**.
  --offset
    optional    string    query    Index offset. If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. The value is **0** by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB ShowAutoScalingHistory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB ShowAutoScalingHistory --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB ShowAutoScalingHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of records.
  records.[N].id
    string    Record ID.
  records.[N].instance_id
    string    Instance ID.
  records.[N].instance_name
    string    Instance name.
  records.[N].scaling_type
    string    Scaling type.
  records.[N].original_value
    string    Original value.
  records.[N].target_value
    string    Target value.
  records.[N].result
    string    Scaling results.
  records.[N].create_at
    string    Scaling time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "records": [
    {
      "create_at": "2023-04-30 16:47:40.877",
      "id": "2f5f3eeb-16c7-4b0c-bd44-4b2968275abe",
      "instance_id": "94bb6ce031424d02a1c61019d1d2298bin07",
      "instance_name": "gaussdbformysql-ins01",
      "original_value": "gaussdb.mysql.medium.x86.4",
      "result": "SUCCESSFUL",
      "scaling_type": "ENLARGE_FLAVOR",
      "target_value": "gaussdb.mysql.large.x86.4"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
