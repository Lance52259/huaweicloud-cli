# ListInspectionHistories

This interface is used to query the major version upgrade check history of an instance.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/major-version/inspection-histories`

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
  --is_available
    optional    boolean    query    |- Valid or Not. true, the value is valid. false, the value is invalid
  --limit
    optional    integer    query    Number of records to be queried. The default value is 10 and cannot be a negative number. The minimum value is 1 and the maximum value is 100.
  --offset
    optional    integer    query    Index position and offset. The query starts from the offset of the first data record. The default value is 0. (The offset is 0 data records, indicating that the query starts from the first data record.) The value must be a number and cannot be a negative number.
  --order
    optional    string    query    |- Sorting mode. DESC, Descending. ASC, Ascending. The default is descending.
  --sort_field
    optional    string    query    |- Sorting field. check_time, Check time. expiration_time, Expiration time. Default check time.
  --target_version
    optional    string    query    Target version.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListInspectionHistories --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListInspectionHistories --skeleton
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
    "is_available": true,
    "limit": 1,
    "offset": 1,
    "order": "value",
    "sort_field": "value",
    "target_version": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListInspectionHistories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
"{\n\t\"total_count\": 1,\n\t\"inspection_reports\": [\n\t\t{\n\t\t\t\"id\": \"289903e1-3006-19e9-e054-5fb7fe376552\",\n\t\t\t\"check_time\": \"2023-03-06T02:33:49+0800\",\n\t\t\t\"expiration_time\": \"2023-03-07T02:33:49+0800\",\n\t\t\t\"target_version\": \"14.4\",\t\n\t\t\t\"result \": \"success\",\n\t\t\t\"detail\": \"2023-03-06 18:33:26 --- pg_upgrade check task \t\t\t\t begin\\n2023-03-06 18:34:40 --- pg_upgrade check on master: \t\t\t [user_check_report]User check success\"\n\t\t}\n\t]\n}"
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
