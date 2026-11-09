# CreateChannel

This API is used to create a custom event channel.

- Service: EG (EG)
- API Version: v1
- Request: `POST /v1/{{project_id}}/channels`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    ID of an enterprise project used for creating a channel.
  --name
    required    string    body    Name of the event channel. The value must be unique under a tenant. Only letters, digits, periods (.), underscores (_), and hyphens (-) are allowed. It must start with a letter or digit and cannot be default.
  --cross_account
    optional    boolean    body    Indicates whether cross-account feature is enabled.
  --description
    optional    string    body    Description of the event channel.
  --enterprise_project_id
    optional    string    body    Enterprise project ID.
  --policy.{*}.Action
    optional    string    body    Fixed value: eg:channels:putEvents.
  --policy.{*}.Effect
    optional    string    body    Fixed value: Allow.
  --policy.{*}.Principal.{*}.IAM.[N]
    optional    array<string>    body    -
  --policy.{*}.Resource
    optional    string    body    Fixed format: urn:eg:cn-east-2:{project_id}:channel:{channel_name}.
  --policy.{*}.Sid
    optional    string    body    Fixed value: allow_account_to_put_events.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EG CreateChannel --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EG CreateChannel --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cross_account": true,
    "description": "first channel",
    "enterprise_project_id": "string",
    "name": "channel",
    "policy": {
      "{*}": {
        "Action": "string",
        "Effect": "string",
        "Principal": {
          "{*}": {
            "IAM": [
              {}
            ]
          }
        },
        "Resource": "string",
        "Sid": "string"
      }
    }
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EG CreateChannel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID of the event channel.
  name
    string    Name of the event channel.
  description
    string    Description of the event channel.
  provider_type
    string    Event channel provider type, which can be OFFICIAL (official event channel), CUSTOM (custom event channel), or PARTNER (partner event channel).
  created_time
    string    UTC time when the event channel is created.
  updated_time
    string    UTC time when the event channel is updated.
  enterprise_project_id
    string    Enterprise project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_time": "2021-12-09 09:00:00",
  "description": "first channel",
  "enterprise_project_id": "string",
  "id": "bd14144e-8f3c-43d6-bdfd-bf09b52c2b96",
  "name": "channel",
  "provider_type": "CUSTOM",
  "updated_time": "2021-12-09 09:00:00"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
