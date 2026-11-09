# UpdateEmailTemplate

Modifying an Email Template

- Service: DAS (DAS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/batch-inspection/email-template`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --template_id
    required    integer    body    Email Template ID
  --email
    optional    string    body    Email
  --group_id.[N]
    optional    array<integer>    body    Instance Group ID List
  --health_rank.[N]
    optional    array<string>    body    Health Rank List
  --inspection_time
    optional    string    body    Diagnosis time, 12:00-12:00 (default) or 00:00-00:00
  --obs_bucket_name
    optional    string    body    OBS Bucket Name
  --send_time
    optional    string    body    Send time
  --service_uri
    optional    string    body    Service uri
  --template_name
    optional    string    body    Email Template Name
  --time_zone
    optional    string    body    Time Zone
  --topic
    optional    string    body    Topic Name
  --topic_urn
    optional    string    body    Topic Uniform Resource Name(URN)
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS UpdateEmailTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS UpdateEmailTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "email": "test@example.com",
    "group_id": [
      {}
    ],
    "health_rank": [
      {}
    ],
    "inspection_time": "12:00",
    "obs_bucket_name": "obs-bucket-test",
    "send_time": "04:00",
    "service_uri": "https://console.ulanqab.huawei.com/das?locale=zh-cn\u0026region=cn-north-7",
    "template_id": 10,
    "template_name": "test_template_name",
    "time_zone": "Asia/Shanghai",
    "topic": "test_topic",
    "topic_urn": "urn:smn:regionId:8bad8a40e0f7462f8c1676e3f93a8183:test_topic"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS UpdateEmailTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  success
    boolean    Whether it was successful
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "check_result": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
