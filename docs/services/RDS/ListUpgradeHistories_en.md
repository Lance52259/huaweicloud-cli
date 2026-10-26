# ListUpgradeHistories

This interface is used to query historical upgrade information about a major version of a DB instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/major-version/upgrade-histories`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language. The default value is en-us.
  --instance_id
    required    string    path    Instance ID
  --limit
    optional    integer    query    Number of records to be queried. The default value is 10 and cannot be a negative number. The minimum value is 1 and the maximum value is 100.
  --offset
    optional    integer    query    Index position and offset. The query starts from the offset of the first data record. The default value is 0. (The offset is 0 data records, indicating that the query starts from the first data record.) The value must be a number and cannot be a negative number.
  --order
    optional    string    query    |- Sorting mode. DESC, Descending. ASC, Ascending. The default is descending.
  --sort_field
    optional    string    query    |- Sorting field. start_time, Start time. end_time, End time. Default start time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListUpgradeHistories --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListUpgradeHistories --skeleton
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
    "limit": 1,
    "offset": 1,
    "order": "value",
    "sort_field": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListUpgradeHistories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
"{\n\t\"total_count\": 1,\n\t\" upgrade_reports\": [\n\t\t{\n\t\t\t\"id\": \"1a8fda5a-17a6-ebc4-bf1f-97ae837f432b\",\n\t\t\t\"start_time\": \"2023-03-06T02:45:49+0800\",\n\t\t\t\"end_time\": \"2023-03-06T02:50:49+0800\",\n\t\t\t\"src_instance_id\": \"dccacebb7b884ee18bc5c02c918ef2b0in03\",\n\t\t\t\"src_database_version\": \"13.9\",\n\t\t\t\"dst_instance_id\": \"6b5750504be1403191c4f00e4ffaee5ein03\",\n\t\t\t\"dst_database_version\": \"14.6\",\n\t\t\t\"result\": \"success\",\n\t\t\t\"is_private_ip_changed\": true,\n\t\t\t\"private_ip_change_time\": \"2023-03-06T03:10:49+0800\",\n\t\t\t\"statistics_collection_mode\": \"before_change_private_ip\",\n\t\t\t\"detail\": \"2023-03-06 18:33:26 --- pg_upgrade upgrade task \t\t \t begin\"\n\t\t}\n\t]\n}"
```
### Error response example (HTTP default)

```json
{
  "error_code": "DBS.200022",
  "error_msg": "The DB instance name already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
