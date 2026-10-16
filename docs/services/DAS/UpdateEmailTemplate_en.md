# UpdateEmailTemplate

Modifying an Email Template

- Service: DAS (DAS)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/batch-inspection/email-template`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud DAS UpdateEmailTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS UpdateEmailTemplate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "email": "value",
    "group_id": [
      {}
    ],
    "health_rank": [
      {}
    ],
    "inspection_time": "value",
    "obs_bucket_name": "value",
    "send_time": "value",
    "service_uri": "value",
    "template_id": 1,
    "template_name": "value",
    "time_zone": "value",
    "topic": "value",
    "topic_urn": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DAS UpdateEmailTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
