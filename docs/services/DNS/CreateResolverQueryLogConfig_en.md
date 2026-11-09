# CreateResolverQueryLogConfig

This API is used to create a resolver access logging configuration.

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2/resolver/queryloggingconfig`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS CreateResolverQueryLogConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS CreateResolverQueryLogConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "lts_group_id": "string",
    "lts_topic_id": "string",
    "vpc": {
      "vpc_id": "string",
      "vpc_region": "string"
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS CreateResolverQueryLogConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
