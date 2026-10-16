# ListAssociatedResourceSettings

Querying the setting list of the current rule

- Service: TMS (TMS)
- API Version: v1
- Request: `GET /v2/tms/associated-resources/settings`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    Number of query records
  --marker
    optional    string    query    Pagination location identifier
  --region_id
    optional    string    query    rule region ID
```

## Examples

```bash
hcloud TMS ListAssociatedResourceSettings --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  settings.[N].setting_name
    string    Rule setting name
  settings.[N].master_service
    string    master service
  settings.[N].master_resource_type
    string    master resource type
  settings.[N].associated_service
    string    associated service
  settings.[N].associated_resource_type
    string    associated resource type
  settings.[N].support_existing_resource
    boolean    Whether the rules apply to existing resources
  settings.[N].support_auto_delete
    boolean    Whether to automatically delete tags after the relationship is deleted
  settings.[N].region_ids.[N]
    array<string>    ID of the region supported by the rule setting
  total_count
    integer    recording number
  page_info.next_marker
    string    Pagination location identifier
  page_info.current_count
    integer    The number of pages on the current page
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "rule:AttachVolume-DetachVolume-TagServer:Ecs-Cloudservers:Evs-Volumes"
  },
  "settings": [
    {
      "associated_resource_type": "volumes",
      "associated_service": "evs",
      "master_resource_type": "cloudservers",
      "master_service": "ecs",
      "region_ids": [
        "cn-north-7"
      ],
      "setting_name": "rule:AttachVolume-DetachVolume-TagServer:Ecs-Cloudservers:Evs-Volumes",
      "support_auto_delete": true,
      "support_existing_resource": true
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
