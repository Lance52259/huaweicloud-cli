# ListReportHistory

This API is used to query the sending history of a security report.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/report/history/{{report_profile_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --report_profile_id
    required    string    path    **Definition**
    Security report template ID, which can be obtained by calling the API for [querying the security report template list]. The value is obtained from **data.records.profile_id** in the return value.
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --fw_instance_id
    required    string    query    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --limit
    required    integer    query    **Definition**
    Maximum number of records that can be returned.
    **Constraints**
    N/A
    **Range**
    1-1024
    **Default Value**
    N/A
  --offset
    required    integer    query    **Definition**
    Offset. The records after this offset will be queried.
    **Constraints**
    N/A
    **Range**
    0 - 1024
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListReportHistory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListReportHistory --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "report_profile_id": "value"
  },
  "query": {
    "fw_instance_id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListReportHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.limit
    integer    **Definition**
    Quantity limit.
    **Range**
    N/A
  data.offset
    integer    **Definition**
    Offset.
    **Range**
    N/A
  data.records.[N].report_id
    string    **Definition**
    Report ID.
    **Range**
    N/A
  data.records.[N].send_time
    integer    **Definition**
    Sending time.
    **Range**
    N/A
  data.records.[N].statistic_period.end_time
    integer    **Definition**
    End time.
    **Constraints**
    N/A
    **Range**
    Milliseconds-level timestamp.
    **Default Value**
    N/A
  data.records.[N].statistic_period.start_time
    integer    **Definition**
    End time.
    **Constraints**
    N/A
    **Range**
    Milliseconds-level timestamp.
    **Default Value**
    N/A
  data.total
    integer    **Definition**
    Total number.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "limit": 0,
    "offset": 0,
    "records": [
      {
        "report_id": "b5e342d5-6232-41a1-bed4-162965d43bb8",
        "send_time": 1751963401402,
        "statistic_period": {
          "end_time": 1751903999999,
          "start_time": 1751817600000
        }
      }
    ],
    "total": 27
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
