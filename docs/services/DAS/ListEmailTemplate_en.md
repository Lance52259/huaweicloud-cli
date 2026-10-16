# ListEmailTemplate

Querying Email Template List

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/batch-inspection/email-template`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --datastore_type
    required    string    query    Datastore type. MySQL, TaurusDB, GaussDB, and MariaDB are supported.
  --limit
    optional    integer    query    limit
  --offset
    optional    integer    query    offset
```

## Examples

```bash
hcloud DAS ListEmailTemplate --cli-profile=profileName --project_id=value --datastore_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    total
  email_template_list.[N].template_id
    integer    Email Template ID
  email_template_list.[N].template_name
    string    Email Template Name
  email_template_list.[N].datastore_type
    string    Datastore Type
  email_template_list.[N].group_id.[N]
    array<integer>    Instance Group ID List
  email_template_list.[N].health_rank.[N]
    array<string>    Health Rank List
  email_template_list.[N].email
    string    Email
  email_template_list.[N].topic
    string    Topic Name
  email_template_list.[N].topic_urn
    string    Topic Uniform Resource Name(URN)
  email_template_list.[N].obs_bucket_name
    string    OBS Bucket Name
  email_template_list.[N].inspection_time
    string    Diagnosis time, 12:00-12:00 (default) or 00:00-00:00
  email_template_list.[N].send_time
    string    Send time
  email_template_list.[N].time_zone
    string    Time Zone
  email_template_list.[N].update_at
    integer    Update time
  email_template_list.[N].user_id
    string    Last Modified By
  email_template_list.[N].status
    integer    Email Template Status (0 - Disabled, 1 - Enabled, 2 - Deleted)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "email_template_list": [
    {
      "datastore_type": "MySQL",
      "email": "test@example.com",
      "group_id": [
        10
      ],
      "health_rank": [
        "dangerous"
      ],
      "inspection_time": "12:00",
      "obs_bucket_name": "obs-bucket-test",
      "send_time": "04:00",
      "status": 0,
      "template_id": 10,
      "template_name": "test_template_name",
      "time_zone": "Asia/Shanghai",
      "topic": "test_topic",
      "topic_urn": "urn:smn:regionId:8bad8a40e0f7462f8c1676e3f93a8183:test_topic",
      "update_at": 0,
      "user_id": "string"
    }
  ],
  "total": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
