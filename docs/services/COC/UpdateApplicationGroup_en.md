# UpdateApplicationGroup

Update Group.

- Service: COC (COC)
- API Version: v1
- Request: `PUT /v1/groups/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --id
    required    string    path    Group ID.
  --name
    required    string    body    Group name.
  --sync_mode
    required    string    body    Resource association method, MANUAL indicates manual, and AUTO indicates intelligent.
  --relation_configurations.[N].parameters.{*}
    optional    string    body    Configuration Parameters
  --relation_configurations.[N].type
    optional    string    body    Configuration type, the application-component-environment corresponding to this configuration group in the APM service, which can be used to obtain performance information related to the APM service during fault diagnosis
  --sync_rules.[N].ep_id
    optional    string    body    Enterprise project ID.
  --sync_rules.[N].rule_tags
    optional    string    body    Associated tags.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC UpdateApplicationGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC UpdateApplicationGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "name": "name",
    "relation_configurations": [
      {
        "parameters": {
          "{*}": "value"
        },
        "type": "string"
      }
    ],
    "sync_mode": "string",
    "sync_rules": [
      {
        "ep_id": "string",
        "rule_tags": "string"
      }
    ]
  },
  "path": {
    "id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC UpdateApplicationGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data
    string    Group ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": "68511cc08ddf0b61cf6f5b36"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
