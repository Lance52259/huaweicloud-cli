# ListAssociatedResourceRules

Querying the Rule List

- Service: TMS (TMS)
- API Version: v1
- Request: `GET /v2/tms/associated-resources/rules`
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
    optional    string    query    Rule region ID
  --setting_name
    optional    string    query    Rule setting name.
```

## Examples

1. Run `hcloud TMS ListAssociatedResourceRules --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud TMS ListAssociatedResourceRules --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "limit": 1,
    "marker": "value",
    "region_id": "value",
    "setting_name": "value"
  }
}
```

```bash
hcloud TMS ListAssociatedResourceRules --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  rules.[N].setting_name
    string    Rule setting name
  rules.[N].tag_keys.[N]
    array<string>    The rule specifies the scope of labels. If it is empty, it indicates that the rule applies to all labels.
  rules.[N].existing_resource_status
    string    Feature switch, indicating whether the rule takes effect for existing resources.
  rules.[N].auto_delete_status
    string    Feature switch, which determines whether to automatically delete the tags that are the same as the tag key of the primary resource from the sub-resource after the relationship between the primary resource and the sub-resource is deleted.
  rules.[N].status
    string    rule status
  rules.[N].region_id
    string    reule region ID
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
    "current_count": 2,
    "next_marker": "rule:AttachVolume-DetachVolume-TagServer:Ecs-Cloudservers:Evs-Volumes"
  },
  "rules": [
    {
      "auto_delete_status": "enabled",
      "existing_resource_status": "enabled",
      "region_id": "cn-north-7",
      "setting_name": "rule:AttachVolume-DetachVolume-TagServer:Ecs-Cloudservers:Evs-Volumes",
      "status": "enabled",
      "tag_keys": [
        "key1",
        "key2"
      ]
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
