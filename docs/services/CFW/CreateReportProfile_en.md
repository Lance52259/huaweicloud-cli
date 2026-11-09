# CreateReportProfile

This API is used to create a report template.

- Service: CFW (CFW)
- API Version: v1
- Request: `POST /v1/{{project_id}}/report-profile`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --category
    required    string    body    **Definition**
    Report type.
    **Constraints**
    N/A
    **Range**
    **daily**: daily report
    **weekly**: weekly report
    **custom**: custom report
    **Default Value**
    N/A
  --name
    required    string    body    **Definition**
    Template name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition**
    Description.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --send_period
    optional    integer    body    **Definition**
    Sending time. This parameter is mandatory for daily and weekly reports.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --send_week_day
    optional    integer    body    **Definition**
    Days in a week when data is sent. This parameter is mandatory for weekly reports.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --statistic_period.end_time
    optional    integer    body    **Definition**
    End time.
    **Constraints**
    N/A
    **Range**
    Milliseconds-level timestamp.
    **Default Value**
    N/A
  --statistic_period.start_time
    optional    integer    body    **Definition**
    End time.
    **Constraints**
    N/A
    **Range**
    Milliseconds-level timestamp.
    **Default Value**
    N/A
  --status
    optional    integer    body    **Definition**
    Enabling status.
    **Constraints**
    N/A
    **Range**
    **0**: disabled
    **1**: enabled
    **Default Value**
    N/A
  --subscription_type
    optional    integer    body    **Definition**
    Notification method.
    **Constraints**
    N/A
    **Range**
    **0**: SMN notification
    **1**: no notification
    **Default Value**
    N/A
  --topic_urn
    optional    string    body    **Definition**
    Notification group.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW CreateReportProfile --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW CreateReportProfile --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "category": "daily",
    "description": "string",
    "name": "string",
    "send_period": 0,
    "send_week_day": 0,
    "statistic_period": {
      "end_time": 0,
      "start_time": 0
    },
    "status": 0,
    "subscription_type": 0,
    "topic_urn": "string"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "fw_instance_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW CreateReportProfile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    **Definition**
    Template ID.
    **Range**
    N/A
  data.name
    string    **Definition**
    Template name.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "id": "f9116386-4ef9-40b5-bc2e-bdd7c17b3650",
    "name": "fgsd"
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
