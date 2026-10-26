# ListAuditlogs

This API is used to obtain an audit log list.

- Service: RDS (RDS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/auditlog`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --instance_id
    required    string    path    Instance ID
  --end_time
    required    string    query    End time in the "yyyy-mm-ddThh:mm:ssZ" format. It must be later than the start time. The time span cannot be longer than 30 days.
     
     **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
  --limit
    required    integer    query    Number of records to be queried. The value range is from 1 to 50.
  --offset
    required    integer    query    Index offset
     
     If **offset** is set to *N*, the resource query starts from the *N*+1 piece of data. The value is **0** by default, indicating that the query starts from the first piece of data. The value cannot be a negative number.
  --start_time
    required    string    query    Start time in the "yyyy-mm-ddThh:mm:ssZ" format.
     
     **T** is the separator between the calendar and the hourly notation of time. **Z** indicates the time zone offset. For example, in the Beijing time zone, the time zone offset is shown as **+0800**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RDS ListAuditlogs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RDS ListAuditlogs --skeleton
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
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RDS ListAuditlogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "auditlogs": [
    {
      "begin_time": "2019-11-06T09:03:34+0800",
      "end_time": "2019-11-06T10:39:15+0800",
      "id": "fa163ea0e2bet11e9d832166a2cf894c5br01",
      "name": "317156_20190916032844_eb8fe5d181ec44a2850302691541f760in01_Audit_166a2cf8-d832-11e9-94c5-fa163ea0e2be",
      "size": 20481.835938
    },
    {
      "begin_time": "2019-11-07T09:04:35+0800",
      "end_time": "2019-11-07T10:38:16+0800",
      "id": "fa163ea0e2bet11e9d832136a668094c5br01",
      "name": "317162_20190916032838_eb8fe5d181ec44a2850302691541f760in01_Audit_136a6680-d832-11e9-94c5-fa163ea0e2be",
      "size": 20481.835938
    }
  ],
  "total_record": 2
}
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
