# ListResolverQueryLogConfigs

This API is used to query the list of resolver access logging configurations.

- Service: DNS (DNS)
- API Version: v2
- Request: `GET /v2/resolver/queryloggingconfig`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --limit
    optional    integer    query    **Definition**
    The number of records returned on each page during pagination query.
    **Constraints**
    N/A
    **Range**
    **0** to **500**
    **Default Value**
    500
  --marker
    optional    string    query    **Definition**
    The resource ID from which the next page of data should begin in pagination query.
    - When querying the first page, leave this parameter empty.
    - When querying the next page, set this parameter to the ID of the last resource on the previous page.
    
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --vpc_id
    optional    string    query    VPC ID.
```

## Examples

```bash
hcloud DNS ListResolverQueryLogConfigs --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  resolver_query_log_configs.[N].id
    string    ID of the Resolver access log, which is a resource identifier in UUID format.
  resolver_query_log_configs.[N].lts_group_id
    string    Log group ID.
  resolver_query_log_configs.[N].lts_topic_id
    string    Log stream ID.
  resolver_query_log_configs.[N].vpc_ids.[N]
    array<string>    The IDs of the associated VPCs.
  page_info.next_marker
    string    **Definition**
    Marker of the next page
    **Range**
    N/A
  page_info.previous_marker
    string    **Definition**
    Marker of the previous page
    **Range**
    N/A
  page_info.current_count
    integer    **Definition**
    Page size
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": "2f9bd47dbdab4d74a02e1484d68401ea",
    "previous_marker": null
  },
  "resolver_query_log_configs": [
    {
      "id": "2f9bd47dbdab4d74a02e1484d68401ea",
      "lts_group_id": "7c89b584-8984-405f-862e-b3bc0d791405",
      "lts_topic_id": "8c8785f6-aad7-41c1-9c88-9c500d2ac435",
      "vpc_ids": [
        "ce84922c-5da5-4d09-89ac-d5f9de878a51"
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
