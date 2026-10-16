# CreateResolverQueryLogConfig

This API is used to create a resolver access logging configuration.

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2/resolver/queryloggingconfig`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --lts_group_id
    required    string    body    Log group ID.
  --lts_topic_id
    required    string    body    Log stream ID.
  --vpc.vpc_id
    required    string    body    The ID of the associated VPC.
  --vpc.vpc_region
    optional    string    body    The region where the associated VPC is located.
```

## Examples

1. Run `hcloud DNS CreateResolverQueryLogConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS CreateResolverQueryLogConfig --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "lts_group_id": "value",
    "lts_topic_id": "value",
    "vpc": {
      "vpc_id": "value",
      "vpc_region": "value"
    }
  }
}
```

```bash
hcloud DNS CreateResolverQueryLogConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  resolver_query_log_config.id
    string    ID of the Resolver access log, which is a resource identifier in UUID format.
  resolver_query_log_config.lts_group_id
    string    Log group ID.
  resolver_query_log_config.lts_topic_id
    string    Log stream ID.
  resolver_query_log_config.vpc_ids.[N]
    array<string>    The IDs of the associated VPCs.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "resolver_query_log_config": {
    "id": "2f9bd47dbdab4d74a02e1484d68401ea",
    "lts_group_id": "7c89b584-8984-405f-862e-b3bc0d791405",
    "lts_topic_id": "8c8785f6-aad7-41c1-9c88-9c500d2ac435",
    "vpc_ids": [
      "ce84922c-5da5-4d09-89ac-d5f9de878a51"
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
